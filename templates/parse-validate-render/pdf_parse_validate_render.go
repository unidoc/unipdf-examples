/*
 * Parsing a creator template once and rendering it many times.
 *
 * creator.ParseTemplate reads and compiles a template up front and returns a
 * ParsedTemplate. The parsed template is not tied to a creator: it can be
 * validated and rendered any number of times, with different data, into a
 * Creator (Creator.RenderTemplate) or into a Block (Block.RenderTemplate).
 *
 * With TemplateOptions.Strict set, problems that the lenient default would
 * only log become errors located at file:line:column, including a key missing
 * from map data. ValidateTemplate runs the same checks as RenderTemplate
 * without drawing anything, so each record is checked before it is rendered.
 * Validate with the method that matches the render: the badges are rendered
 * with Block.RenderTemplate, so they are checked with Block.ValidateTemplate.
 * Creator.ValidateTemplate accepts tags such as <page-break> and <document>
 * that a block rejects.
 *
 * This example renders conference badges from a list of records. Records that
 * fail validation are reported and skipped; the rest are drawn on one page.
 *
 * Run as: go run pdf_parse_validate_render.go
 */

package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
	"github.com/unidoc/unipdf/v5/model"
)

func init() {
	// Make sure to load your metered License API key prior to using the library.
	// If you need a key, you can sign up and create a free one at https://cloud.unidoc.io.
	err := license.SetMeteredKey(os.Getenv(`UNIDOC_LICENSE_API_KEY`))
	if err != nil {
		panic(err)
	}
}

const (
	badgeWidth  = 250.0
	badgeHeight = 130.0
	badgeGap    = 20.0
)

func main() {
	c := creator.New()
	c.SetPageMargins(40, 40, 40, 40)

	badgeTpl, err := parseBadgeTemplate(c)
	if err != nil {
		log.Fatal(err)
	}

	records := []map[string]any{
		{"Name": "Ana Lima", "Company": "Northwind", "Role": "Speaker", "Pass": "speaker"},
		{"Name": "Kenji Sato", "Company": "Contoso", "Role": "Attendee", "Pass": "attendee"},
		// Missing "Role": a strict template fails on a missing map key.
		{"Name": "Priya Nair", "Company": "Fabrikam", "Pass": "attendee"},
		// "vip" is neither a ColorMap name nor a hex color.
		{"Name": "Omar Haddad", "Company": "Tailspin", "Role": "Sponsor", "Pass": "vip"},
		{"Name": "Lena Vogel", "Company": "Litware", "Role": "Staff", "Pass": "staff"},
		{"Name": "Diego Ruiz", "Company": "Adatum", "Role": "Speaker", "Pass": "speaker"},
	}

	valid, problems := validateRecords(c, badgeTpl, records)
	if err := drawBadges(c, badgeTpl, valid); err != nil {
		log.Fatal(err)
	}

	problems = append(problems, checkDraftTemplate(c)...)
	if err := drawProblems(c, problems, 40+float64((len(valid)+1)/2)*(badgeHeight+badgeGap)); err != nil {
		log.Fatal(err)
	}

	if err := c.WriteToFile("unipdf-parse-validate-render.pdf"); err != nil {
		log.Fatal(err)
	}
}

// parseBadgeTemplate reads and compiles the badge template once, in strict
// mode. FileName names the template in error locations.
func parseBadgeTemplate(c *creator.Creator) (*creator.ParsedTemplate, error) {
	f, err := os.Open("templates/badge.tpl")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return creator.ParseTemplate(f, &creator.TemplateOptions{
		Strict:   true,
		FileName: "badge.tpl",
		ColorMap: map[string]creator.Color{
			"speaker":  creator.ColorRGBFromHex("#c0392b"),
			"attendee": creator.ColorRGBFromHex("#2471a3"),
			"staff":    creator.ColorRGBFromHex("#1e8449"),
		},
	})
}

// validateRecords validates the template against each record and returns the
// records that passed and an error line for each that did not. Validation
// draws nothing into the block or the creator.
func validateRecords(c *creator.Creator, pt *creator.ParsedTemplate, records []map[string]any) ([]map[string]any, []string) {
	var valid []map[string]any
	var problems []string
	for _, rec := range records {
		block := creator.NewBlock(badgeWidth, badgeHeight)
		if err := block.ValidateTemplate(c, pt, rec); err != nil {
			problems = append(problems, fmt.Sprintf("skipped %s: %v", rec["Name"], err))
			continue
		}
		fmt.Printf("ok: %s\n", rec["Name"])
		valid = append(valid, rec)
	}
	return valid, problems
}

// drawBadges renders the parsed template into one block per record and lays
// the blocks out in two columns.
func drawBadges(c *creator.Creator, pt *creator.ParsedTemplate, records []map[string]any) error {
	for i, rec := range records {
		block := creator.NewBlock(badgeWidth, badgeHeight)
		if err := block.RenderTemplate(c, pt, rec); err != nil {
			return err
		}

		col, row := i%2, i/2
		block.SetPos(40+float64(col)*(badgeWidth+badgeGap), 40+float64(row)*(badgeHeight+badgeGap))
		if err := c.Draw(block); err != nil {
			return err
		}
	}
	return nil
}

// checkDraftTemplate validates an edited version of the badge with a typo in a
// tag name. The error points at the line and column of the bad tag.
func checkDraftTemplate(c *creator.Creator) []string {
	const draft = `<division>
    <paragraph>{{.Name}}</paragraph>
    <paragrph>{{.Company}}</paragrph>
</division>`

	pt, err := creator.ParseTemplate(strings.NewReader(draft), &creator.TemplateOptions{
		Strict:   true,
		FileName: "badge-draft.tpl",
	})
	if err != nil {
		return []string{fmt.Sprintf("draft does not parse: %v", err)}
	}

	data := map[string]any{"Name": "Ana Lima", "Company": "Northwind"}
	block := creator.NewBlock(badgeWidth, badgeHeight)
	if err := block.ValidateTemplate(c, pt, data); err != nil {
		return []string{fmt.Sprintf("draft rejected: %v", err)}
	}
	return nil
}

// drawProblems prints the validation errors and writes them below the badges.
func drawProblems(c *creator.Creator, problems []string, y float64) error {
	p := c.NewStyledParagraph()
	p.SetPos(40, y)
	p.SetWidth(520)

	heading := p.Append("Validation errors\n")
	heading.Style.Font, _ = model.NewStandard14Font(model.HelveticaBoldName)
	heading.Style.FontSize = 12

	for _, line := range problems {
		fmt.Println(line)
		chunk := p.Append(line + "\n")
		chunk.Style.FontSize = 9
		chunk.Style.Color = creator.ColorRGBFromHex("#555555")
	}
	return c.Draw(p)
}
