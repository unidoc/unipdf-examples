/*
 * Pattern fills in table cell backgrounds.
 *
 * Spreadsheet applications offer pattern fills for cells, such as dots,
 * stripes or a grid drawn in one color over a background color. PDF has no
 * built-in patterns, so each pattern cell is a creator.Block drawn by the
 * caller and turned into a tiling pattern with Creator.NewTilingPattern.
 *
 * TilingPattern.WithColors(fg, bg) returns a Color that fills the pattern
 * cell with the background color and paints the cell contents in the
 * foreground color. The color operators of the cell contents are dropped, so
 * the cell can be drawn in any color. The returned Color can be passed to
 * TableCell.SetBackgroundColor.
 *
 * The pattern grid is anchored to the page, not to the table cell, so
 * adjacent cells with the same pattern fill join without seams across the
 * cell borders, as one continuous area. Each WithColors call adds its own
 * pattern to the file; reuse the returned Color for cells that share a fill.
 *
 * Run as: go run pdf_tiling_pattern_cells.go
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

	fontBold, err := model.NewStandard14Font(model.HelveticaBoldName)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := highlightedRange(c, fontBold); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := fillStyles(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("unipdf-tiling-pattern-cells.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// highlightedRange highlights a 2x2 range of a table with one dotted fill.
// The four cells share the same Color, and the dots run on across the cell
// borders.
func highlightedRange(c *creator.Creator, fontBold *model.PdfFont) error {
	if err := heading(c, "Adjacent cells share one pattern fill"); err != nil {
		return err
	}

	dots, err := rectCell(c, 4, 4, [][4]float64{{0, 0, 1.5, 1.5}})
	if err != nil {
		return err
	}
	highlight := c.NewTilingPattern(dots, 0, 0).WithColors(
		creator.ColorRGBFrom8bit(0xE6, 0x7E, 0x22),
		creator.ColorRGBFrom8bit(0xFF, 0xF4, 0xE0),
	)

	rows := [][]string{
		{"Region", "Q1", "Q2", "Q3", "Q4"},
		{"North", "120", "135", "128", "142"},
		{"South", "98", "171", "165", "104"},
		{"East", "110", "182", "177", "119"},
		{"West", "87", "92", "95", "101"},
	}

	table := c.NewTable(5)
	table.SetMargins(0, 0, 0, 30)
	for i, row := range rows {
		for j, text := range row {
			p := c.NewStyledParagraph()
			chunk := p.Append(text)
			if i == 0 || j == 0 {
				chunk.Style.Font = fontBold
			}

			cell := table.NewCell()
			cell.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 0.5)
			cell.SetBorderColor(creator.ColorRGBFrom8bit(0x99, 0x99, 0x99))
			cell.SetHorizontalAlignment(creator.CellHorizontalAlignmentCenter)
			if (i == 2 || i == 3) && (j == 2 || j == 3) {
				cell.SetBackgroundColor(highlight)
			}
			if err := cell.SetContent(p); err != nil {
				return err
			}
		}
	}

	return c.Draw(table)
}

// fillStyles shows several spreadsheet-style fills. Each row names a fill
// and paints it in three adjacent cells, which join into one band.
func fillStyles(c *creator.Creator) error {
	if err := heading(c, "Spreadsheet-style pattern fills across three cells"); err != nil {
		return err
	}

	// Each cell is listed as its width, height and the rectangles it paints,
	// given as x, y, width and height from the top left of the cell.
	styles := []struct {
		name          string
		width, height float64
		marks         [][4]float64
		fg, bg        creator.Color
	}{
		{"Gray dots", 4, 4, [][4]float64{{0, 0, 1, 1}},
			creator.ColorRGBFrom8bit(0x55, 0x55, 0x55), creator.ColorWhite},
		{"Horizontal stripes", 6, 6, [][4]float64{{0, 0, 6, 2}},
			creator.ColorRGBFrom8bit(0x2B, 0x6C, 0xB0), creator.ColorRGBFrom8bit(0xE3, 0xEE, 0xF9)},
		{"Vertical stripes", 6, 6, [][4]float64{{0, 0, 2, 6}},
			creator.ColorRGBFrom8bit(0x1E, 0x84, 0x49), creator.ColorRGBFrom8bit(0xE6, 0xF4, 0xEA)},
		{"Grid", 8, 8, [][4]float64{{0, 0, 8, 1}, {0, 0, 1, 8}},
			creator.ColorRGBFrom8bit(0x8E, 0x44, 0xAD), creator.ColorRGBFrom8bit(0xF4, 0xEC, 0xF7)},
		{"Checker", 8, 8, [][4]float64{{0, 0, 4, 4}, {4, 4, 4, 4}},
			creator.ColorRGBFrom8bit(0xC0, 0x39, 0x2B), creator.ColorRGBFrom8bit(0xFD, 0xED, 0xEC)},
	}

	table := c.NewTable(4)
	if err := table.SetColumnWidths(0.31, 0.23, 0.23, 0.23); err != nil {
		return err
	}
	for _, style := range styles {
		cell, err := rectCell(c, style.width, style.height, style.marks)
		if err != nil {
			return err
		}
		fill := c.NewTilingPattern(cell, 0, 0).WithColors(style.fg, style.bg)

		p := c.NewStyledParagraph()
		p.Append(style.name)
		nameCell := table.NewCell()
		nameCell.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 0.5)
		nameCell.SetIndent(6)
		nameCell.SetVerticalAlignment(creator.CellVerticalAlignmentMiddle)
		if err := nameCell.SetContent(p); err != nil {
			return err
		}

		for i := 0; i < 3; i++ {
			p := c.NewStyledParagraph()
			p.SetMargins(0, 0, 12, 12)
			sample := table.NewCell()
			sample.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 0.5)
			sample.SetBackgroundColor(fill)
			if err := sample.SetContent(p); err != nil {
				return err
			}
		}
	}

	return c.Draw(table)
}

// rectCell returns a pattern cell of `width` by `height` that paints the
// rectangles in `marks`. The marks are drawn in black, which WithColors
// replaces with its foreground color.
func rectCell(c *creator.Creator, width, height float64, marks [][4]float64) (*creator.Block, error) {
	cell := creator.NewBlock(width, height)
	for _, m := range marks {
		rect := c.NewRectangle(m[0], m[1], m[2], m[3])
		rect.SetFillColor(creator.ColorBlack)
		rect.SetBorderWidth(0)
		if err := cell.Draw(rect); err != nil {
			return nil, err
		}
	}
	return cell, nil
}

// heading draws a section title.
func heading(c *creator.Creator, text string) error {
	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 0, 10)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}
