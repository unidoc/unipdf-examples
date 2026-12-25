/*
 * Setting grid cell borders one side at a time.
 *
 * GridCell.SetSideBorderStyle, SetSideBorderWidth and SetSideBorderColor each
 * take a side (CellBorderSideTop, Bottom, Left, Right or All) and set that
 * edge only, so a cell can have a different border on every side.
 *
 * A side is drawn when its width is greater than zero. The style only picks
 * between a single and a double line, so CellBorderStyleNone does not hide a
 * side that still has a width. To remove an edge, set its width to 0.
 * Neighbouring cells draw their own edges on the same line, so a shared edge
 * disappears only when both cells drop it.
 *
 * Run as: go run pdf_grid_cell_borders.go
 */

package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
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

	if err := ruledLedger(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := mixedSides(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := removedEdge(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("unipdf-grid-cell-borders.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// ruledLedger draws a grid with horizontal rules only: a heavy rule under the
// header row and a thin one under each body row.
func ruledLedger(c *creator.Creator) error {
	if err := drawHeading(c, "Horizontal rules only"); err != nil {
		return err
	}

	grid := c.NewGrid(3)
	if err := grid.SetColumnWidths(0.5, 0.25, 0.25); err != nil {
		return err
	}

	rows := [][]string{
		{"Item", "Qty", "Amount"},
		{"Paper, A4", "10", "45.00"},
		{"Toner cartridge", "2", "130.00"},
		{"Binder clips", "50", "7.50"},
	}
	for i, values := range rows {
		row := grid.NewRow()
		for _, text := range values {
			cell, err := row.NewCell()
			if err != nil {
				return err
			}
			if err := cell.SetContent(cellText(c, text)); err != nil {
				return err
			}

			// Only the bottom edge is set; the other three keep width 0.
			cell.SetSideBorderStyle(creator.CellBorderSideBottom, creator.CellBorderStyleSingle)
			if i == 0 {
				cell.SetSideBorderWidth(creator.CellBorderSideBottom, 2)
			} else {
				cell.SetSideBorderWidth(creator.CellBorderSideBottom, 0.5)
				cell.SetSideBorderColor(creator.CellBorderSideBottom, creator.ColorRGBFromHex("#999999"))
			}
		}
	}

	return c.Draw(grid)
}

// mixedSides gives each side of a single cell its own style, width and color.
func mixedSides(c *creator.Creator) error {
	if err := drawHeading(c, "A different border on each side"); err != nil {
		return err
	}

	grid := c.NewGrid(1)
	row := grid.NewRow()
	cell, err := row.NewCell()
	if err != nil {
		return err
	}
	if err := cell.SetContent(cellText(c, "Top: double, 1pt, blue. Bottom: single, 4pt, red. Left: single, 1pt, black. Right: double, 2pt, green.")); err != nil {
		return err
	}

	// Start with a thin single border on all four sides, then override.
	cell.SetSideBorderStyle(creator.CellBorderSideAll, creator.CellBorderStyleSingle)
	cell.SetSideBorderWidth(creator.CellBorderSideAll, 1)

	cell.SetSideBorderStyle(creator.CellBorderSideTop, creator.CellBorderStyleDouble)
	cell.SetSideBorderColor(creator.CellBorderSideTop, creator.ColorRGBFromHex("#1f4e9c"))

	cell.SetSideBorderWidth(creator.CellBorderSideBottom, 4)
	cell.SetSideBorderColor(creator.CellBorderSideBottom, creator.ColorRGBFromHex("#c0392b"))

	cell.SetSideBorderStyle(creator.CellBorderSideRight, creator.CellBorderStyleDouble)
	cell.SetSideBorderWidth(creator.CellBorderSideRight, 2)
	cell.SetSideBorderColor(creator.CellBorderSideRight, creator.ColorRGBFromHex("#2e7d32"))

	return c.Draw(grid)
}

// removedEdge boxes two cells and takes away the edge between them. Both cells
// draw that edge, so both set its width to 0.
func removedEdge(c *creator.Creator) error {
	if err := drawHeading(c, "A shared edge removed"); err != nil {
		return err
	}

	grid := c.NewGrid(2)
	row := grid.NewRow()

	left, err := row.NewCell()
	if err != nil {
		return err
	}
	if err := left.SetContent(cellText(c, "Left cell, right edge width 0")); err != nil {
		return err
	}
	left.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 1.5)
	left.SetSideBorderWidth(creator.CellBorderSideRight, 0)

	right, err := row.NewCell()
	if err != nil {
		return err
	}
	if err := right.SetContent(cellText(c, "Right cell, left edge width 0")); err != nil {
		return err
	}
	right.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 1.5)
	right.SetSideBorderWidth(creator.CellBorderSideLeft, 0)

	return c.Draw(grid)
}

// drawHeading draws a section title above each grid.
func drawHeading(c *creator.Creator, text string) error {
	p := c.NewStyledParagraph()
	p.SetMargins(0, 0, 25, 10)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}

// cellText returns a paragraph with padding for use as cell content.
func cellText(c *creator.Creator, text string) *creator.StyledParagraph {
	p := c.NewStyledParagraph()
	p.SetText(text)
	p.SetMargins(6, 6, 8, 8)
	return p
}
