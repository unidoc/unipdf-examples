/*
 * Replacing the creator's default fonts.
 *
 * Creator.SetDefaultFont replaces the Helvetica and Helvetica-Bold fonts the
 * creator gives to components that have no font of their own. The regular
 * font is used by NewTextStyle and everything built on it: styled
 * paragraphs, table cell text, list items and markers, chapter headings and
 * table of contents lines. The bold font is used for the table of contents
 * heading and the invoice title and headings. A font set explicitly on a
 * style or chunk still takes precedence.
 *
 * Call SetDefaultFont right after creator.New. The built-in table of contents
 * is refreshed by the call, but components created before it keep the font
 * they were created with.
 *
 * Run as: go run pdf_creator_default_font.go
 */

package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
	"github.com/unidoc/unipdf/v5/model"
)

func init() {
	// Make sure to load your metered License API key prior to using the library.
	// If you need a key, you can sign up and create a free one at https://cloud.unidoc.io
	err := license.SetMeteredKey(os.Getenv(`UNIDOC_LICENSE_API_KEY`))
	if err != nil {
		panic(err)
	}
}

func main() {
	c := creator.New()
	c.SetPageMargins(50, 50, 50, 50)
	c.AddTOC = true

	if err := setDefaultFonts(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	ch := c.NewChapter("Default fonts")

	if err := addParagraphs(c, ch); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := addTable(c, ch); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := addList(c, ch); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.Draw(ch); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("creator_default_font.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// setDefaultFonts loads Roboto Regular and Bold as composite fonts and makes
// them the creator defaults. Composite fonts cover every glyph in the font
// file, including Cyrillic, which the standard 14 fonts cannot show.
func setDefaultFonts(c *creator.Creator) error {
	regular, err := model.NewCompositePdfFontFile("Roboto-Regular.ttf")
	if err != nil {
		return err
	}

	bold, err := model.NewCompositePdfFontFile("Roboto-Bold.ttf")
	if err != nil {
		return err
	}

	// Embed only the glyphs the document uses.
	c.EnableFontSubsetting(regular)
	c.EnableFontSubsetting(bold)

	c.SetDefaultFont(regular, bold)
	return nil
}

// addParagraphs adds styled paragraphs that set no font. The last one also
// has a chunk with an explicit font, which overrides the default.
func addParagraphs(c *creator.Creator, ch *creator.Chapter) error {
	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 10, 10)
	p.Append("This paragraph sets no font, so it uses the regular default font. ")
	big := p.Append("Changing the size or color of a chunk keeps the default font.")
	big.Style.FontSize = 14
	big.Style.Color = creator.ColorRGBFrom8bit(0x2B, 0x6C, 0xB0)
	if err := ch.Add(p); err != nil {
		return err
	}

	p = c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 10)
	p.SetText("Кириллица: съешь же ещё этих мягких французских булок.")
	if err := ch.Add(p); err != nil {
		return err
	}

	courier, err := model.NewStandard14Font(model.CourierName)
	if err != nil {
		return err
	}

	p = c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 10)
	p.Append("An explicit font always wins: ")
	code := p.Append("chunk.Style.Font = courier")
	code.Style.Font = courier
	return ch.Add(p)
}

// addTable adds a table whose cells hold styled paragraphs with no font set.
func addTable(c *creator.Creator, ch *creator.Chapter) error {
	table := c.NewTable(3)
	table.SetMargins(0, 0, 10, 10)

	rows := [][]string{
		{"Component", "Font role", "Set font"},
		{"Styled paragraph", "Regular", "None"},
		{"Table cell text", "Regular", "None"},
		{"List item", "Regular", "None"},
		{"TOC heading", "Bold", "None"},
	}

	for i, row := range rows {
		for _, text := range row {
			p := c.NewStyledParagraph()
			p.SetText(text)

			cell := table.NewCell()
			cell.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 0.5)
			cell.SetIndent(5)
			if i == 0 {
				cell.SetBackgroundColor(creator.ColorRGBFrom8bit(0xE2, 0xE8, 0xF0))
			}
			if err := cell.SetContent(p); err != nil {
				return err
			}
		}
	}

	return ch.Add(table)
}

// addList adds a list whose markers and items use the regular default font.
func addList(c *creator.Creator, ch *creator.Chapter) error {
	list := c.NewList()

	items := []string{
		"List items and their markers use the regular default font.",
		"The chapter heading above uses the regular font at size 16.",
		"The table of contents heading uses the bold default font.",
	}
	for _, item := range items {
		if _, _, err := list.AddTextItem(item); err != nil {
			return err
		}
	}

	return ch.Add(list)
}
