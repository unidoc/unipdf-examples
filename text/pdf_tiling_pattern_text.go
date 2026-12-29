/*
 * Filling text with tiling patterns.
 *
 * A tiling pattern made with Creator.NewTilingPattern is a Color, so it can be
 * assigned to the style of a StyledParagraph chunk. The glyphs are then
 * filled with the repeated pattern cell instead of a flat color. PDF has no
 * built-in patterns, so the cell is a creator.Block that the caller draws;
 * draw it before the first use of the pattern.
 *
 * The pattern grid is anchored to the page, so it does not move with the text
 * position. A rotated paragraph rotates the grid with it, and the cell keeps
 * its orientation relative to the glyphs.
 *
 * Chunks of one paragraph can mix pattern and solid colors. An uncolored
 * pattern painted with WithColor can fill different chunks in different
 * colors.
 *
 * NOTE: use bold, large type. Thin glyphs at small sizes show too few cells
 * for the pattern to be recognized.
 *
 * Run as: go run pdf_tiling_pattern_text.go
 */

package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/contentstream/draw"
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

	font, err := model.NewStandard14Font(model.HelveticaBoldName)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := stripedHeading(c, font); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := mixedChunks(c, font); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := rotatedText(c, font); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("tiling_pattern_text.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// stripedHeading fills a heading with horizontal two-color stripes.
func stripedHeading(c *creator.Creator, font *model.PdfFont) error {
	if err := heading(c, "A heading filled with a colored stripe pattern"); err != nil {
		return err
	}

	cell, err := stripeCell(c)
	if err != nil {
		return err
	}
	pattern := c.NewTilingPattern(cell, 0, 0)

	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 30)

	chunk := p.Append("STRIPED HEADING")
	chunk.Style.Font = font
	chunk.Style.FontSize = 54
	chunk.Style.Color = pattern

	return c.Draw(p)
}

// mixedChunks mixes solid colors and an uncolored hatch pattern painted in
// two colors within a single paragraph.
func mixedChunks(c *creator.Creator, font *model.PdfFont) error {
	if err := heading(c, "Pattern and solid chunks in one paragraph"); err != nil {
		return err
	}

	// A 6x6 cell with a diagonal stripe. The corner triangles complete the
	// stripes of the neighboring cells.
	cell := creator.NewBlock(6, 6)
	stripe := c.NewPolygon([][]draw.Point{
		{
			draw.NewPoint(0, 6), draw.NewPoint(0, 4), draw.NewPoint(4, 0),
			draw.NewPoint(6, 0), draw.NewPoint(6, 2), draw.NewPoint(2, 6),
		},
		{draw.NewPoint(0, 0), draw.NewPoint(2, 0), draw.NewPoint(0, 2)},
		{draw.NewPoint(6, 6), draw.NewPoint(4, 6), draw.NewPoint(6, 4)},
	})
	stripe.SetFillColor(creator.ColorBlack)
	if err := cell.Draw(stripe); err != nil {
		return err
	}

	hatch := c.NewTilingPattern(cell, 0, 0)
	hatch.SetUncolored(true)

	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 30)

	chunks := []struct {
		text  string
		color creator.Color
	}{
		{"Solid ", creator.ColorBlack},
		{"HATCH ", hatch.WithColor(creator.ColorRGBFrom8bit(0xC0, 0x39, 0x2B))},
		{"solid ", creator.ColorRGBFrom8bit(0x1E, 0x84, 0x49)},
		{"HATCH", hatch.WithColor(creator.ColorRGBFrom8bit(0x2B, 0x6C, 0xB0))},
	}
	for _, ch := range chunks {
		chunk := p.Append(ch.text)
		chunk.Style.Font = font
		chunk.Style.FontSize = 30
		chunk.Style.Color = ch.color
	}

	return c.Draw(p)
}

// rotatedText fills a rotated paragraph with the stripe pattern. The grid
// rotates with the paragraph, so the stripes stay parallel to the baseline.
func rotatedText(c *creator.Creator, font *model.PdfFont) error {
	if err := heading(c, "A rotated paragraph: the stripes turn with the text"); err != nil {
		return err
	}

	cell, err := stripeCell(c)
	if err != nil {
		return err
	}
	pattern := c.NewTilingPattern(cell, 0, 0)

	p := c.NewStyledParagraph()
	p.SetAngle(20)
	p.SetPos(120, 480)

	chunk := p.Append("ROTATED")
	chunk.Style.Font = font
	chunk.Style.FontSize = 72
	chunk.Style.Color = pattern

	return c.Draw(p)
}

// stripeCell returns a 6x6 cell: a dark blue band over a light blue band.
func stripeCell(c *creator.Creator) (*creator.Block, error) {
	cell := creator.NewBlock(6, 6)

	bands := []struct {
		y     float64
		color creator.Color
	}{
		{0, creator.ColorRGBFrom8bit(0x1F, 0x3A, 0x93)},
		{3, creator.ColorRGBFrom8bit(0x7F, 0xB3, 0xE8)},
	}
	for _, band := range bands {
		rect := c.NewRectangle(0, band.y, 6, 3)
		rect.SetFillColor(band.color)
		rect.SetBorderWidth(0)
		if err := cell.Draw(rect); err != nil {
			return nil, err
		}
	}
	return cell, nil
}

// heading draws a small section title.
func heading(c *creator.Creator, text string) error {
	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 8)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}
