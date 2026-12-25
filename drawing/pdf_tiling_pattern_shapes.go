/*
 * Filling shapes with tiling patterns.
 *
 * PDF has no built-in fill patterns such as hatching or checkerboards. A
 * tiling pattern repeats a pattern cell that the caller draws: the cell is a
 * creator.Block, drawn with the same shapes as a page, and
 * Creator.NewTilingPattern turns it into a Color that is repeated every xStep
 * units horizontally and yStep units vertically. A step of 0 uses the cell
 * width or height.
 *
 * The cell size and contents are read at the first use of the pattern, so
 * draw the cell before using the pattern as a fill color. The pattern is a
 * fill color: rectangles, ellipses, polygons and filled curves accept it
 * through SetFillColor. Used as a border or line color it strokes in black.
 *
 * The pattern grid is anchored to the page, not to the shape, so shapes that
 * use the same pattern line up with each other.
 *
 * Run as: go run pdf_tiling_pattern_shapes.go
 */

package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/contentstream/draw"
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
	c.NewPage()

	if err := checkerboardRectangle(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := dotEllipse(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := hatchPolygon(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := hatchFilledCurve(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("unipdf-tiling-pattern-shapes.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// checkerboardRectangle fills a rectangle with a checkerboard. The 20x20
// cell is a light square with two dark 10x10 squares on its diagonal.
func checkerboardRectangle(c *creator.Creator) error {
	if err := heading(c, "Rectangle filled with a checkerboard cell", 50); err != nil {
		return err
	}

	cell := creator.NewBlock(20, 20)
	light := c.NewRectangle(0, 0, 20, 20)
	light.SetFillColor(creator.ColorRGBFrom8bit(0xF2, 0xE8, 0xCF))
	light.SetBorderWidth(0)
	if err := cell.Draw(light); err != nil {
		return err
	}
	for _, pos := range [][2]float64{{0, 0}, {10, 10}} {
		dark := c.NewRectangle(pos[0], pos[1], 10, 10)
		dark.SetFillColor(creator.ColorRGBFrom8bit(0x38, 0x4B, 0x5E))
		dark.SetBorderWidth(0)
		if err := cell.Draw(dark); err != nil {
			return err
		}
	}

	pattern := c.NewTilingPattern(cell, 0, 0)

	rect := c.NewRectangle(50, 80, 500, 110)
	rect.SetFillColor(pattern)
	rect.SetBorderColor(creator.ColorBlack)
	rect.SetBorderWidth(1)
	return c.Draw(rect)
}

// dotEllipse fills an ellipse with dots. The 12x12 cell holds one ellipse,
// and the step of 14 leaves a 2 unit gap between the dots.
func dotEllipse(c *creator.Creator) error {
	if err := heading(c, "Ellipse filled with a dot cell", 230); err != nil {
		return err
	}

	cell := creator.NewBlock(12, 12)
	dot := c.NewEllipse(6, 6, 8, 8)
	dot.SetFillColor(creator.ColorRGBFrom8bit(0xC0, 0x39, 0x2B))
	dot.SetBorderWidth(0)
	if err := cell.Draw(dot); err != nil {
		return err
	}

	pattern := c.NewTilingPattern(cell, 14, 14)

	ellipse := c.NewEllipse(300, 320, 500, 120)
	ellipse.SetFillColor(pattern)
	ellipse.SetBorderColor(creator.ColorBlack)
	return c.Draw(ellipse)
}

// hatchPolygon fills a polygon with diagonal hatching.
func hatchPolygon(c *creator.Creator) error {
	if err := heading(c, "Polygon filled with a diagonal hatch cell", 410); err != nil {
		return err
	}

	cell, err := hatchCell(c, creator.ColorRGBFrom8bit(0x1E, 0x84, 0x49))
	if err != nil {
		return err
	}
	pattern := c.NewTilingPattern(cell, 0, 0)

	// A hexagon, in page coordinates with the origin at the top left.
	polygon := c.NewPolygon([][]draw.Point{{
		draw.NewPoint(390, 520),
		draw.NewPoint(345, 442),
		draw.NewPoint(255, 442),
		draw.NewPoint(210, 520),
		draw.NewPoint(255, 598),
		draw.NewPoint(345, 598),
	}})
	polygon.SetFillColor(pattern)
	polygon.SetBorderColor(creator.ColorBlack)
	polygon.SetBorderWidth(1)
	return c.Draw(polygon)
}

// hatchFilledCurve fills a closed Bezier path with the same hatch cell drawn
// in another color.
func hatchFilledCurve(c *creator.Creator) error {
	if err := heading(c, "Filled curve with the hatch cell in another color", 620); err != nil {
		return err
	}

	cell, err := hatchCell(c, creator.ColorRGBFrom8bit(0x8E, 0x44, 0xAD))
	if err != nil {
		return err
	}
	pattern := c.NewTilingPattern(cell, 0, 0)

	// FilledCurve takes coordinates with the origin at the bottom left of the
	// page. The two curves form a leaf from x=100 to x=500.
	fc := c.NewFilledCurve()
	fc.AppendCurve(draw.NewCubicBezierCurve(100, 90, 200, 170, 400, 170, 500, 90))
	fc.AppendCurve(draw.NewCubicBezierCurve(500, 90, 400, 10, 200, 10, 100, 90))
	fc.FillEnabled = true
	fc.SetFillColor(pattern)
	fc.BorderEnabled = true
	fc.BorderWidth = 1
	fc.SetBorderColor(creator.ColorBlack)
	return c.Draw(fc)
}

// hatchCell returns a 10x10 cell with a diagonal stripe in `col`. The stripe
// runs from the bottom left to the top right corner, and the two corner
// triangles complete the stripes of the neighboring cells, so the tiles join
// into continuous lines.
func hatchCell(c *creator.Creator, col creator.Color) (*creator.Block, error) {
	cell := creator.NewBlock(10, 10)
	stripe := c.NewPolygon([][]draw.Point{
		{
			draw.NewPoint(0, 10), draw.NewPoint(0, 8), draw.NewPoint(8, 0),
			draw.NewPoint(10, 0), draw.NewPoint(10, 2), draw.NewPoint(2, 10),
		},
		{draw.NewPoint(0, 0), draw.NewPoint(2, 0), draw.NewPoint(0, 2)},
		{draw.NewPoint(10, 10), draw.NewPoint(8, 10), draw.NewPoint(10, 8)},
	})
	stripe.SetFillColor(col)
	if err := cell.Draw(stripe); err != nil {
		return nil, err
	}
	return cell, nil
}

// heading draws a section title at `y` from the top of the page.
func heading(c *creator.Creator, text string, y float64) error {
	p := c.NewStyledParagraph()
	p.SetPos(50, y)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}
