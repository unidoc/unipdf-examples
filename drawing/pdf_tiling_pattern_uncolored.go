/*
 * Painting one uncolored tiling pattern in several colors.
 *
 * A tiling pattern is colored by default: the cell is painted with the colors
 * its contents set. TilingPattern.SetUncolored(true) makes the cell describe
 * only a shape. The color is chosen where the pattern is used, through
 * TilingPattern.WithColor, so one pattern can paint the same hatch in any
 * number of colors.
 *
 * The color operators inside the cell of an uncolored pattern are dropped:
 * whatever colors the cell contents were drawn with, every mark in the cell
 * is painted with the WithColor color. An uncolored cell may not paint images
 * other than image masks, or shadings. An uncolored pattern used directly as
 * a Color, without WithColor, paints black.
 *
 * This example draws one cell, a red stripe and a blue square, and uses it
 * for a colored pattern and an uncolored pattern side by side.
 *
 * Run as: go run pdf_tiling_pattern_uncolored.go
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

	cell, err := hatchCell(c)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := coloredPattern(c, cell); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := uncoloredPattern(c, cell); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("unipdf-tiling-pattern-uncolored.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// hatchCell returns a 12x12 cell with a red diagonal stripe and a blue
// square. The corner triangles complete the stripes of the neighboring
// cells, so the tiles join into continuous lines.
func hatchCell(c *creator.Creator) (*creator.Block, error) {
	cell := creator.NewBlock(12, 12)

	stripe := c.NewPolygon([][]draw.Point{
		{
			draw.NewPoint(0, 12), draw.NewPoint(0, 10), draw.NewPoint(10, 0),
			draw.NewPoint(12, 0), draw.NewPoint(12, 2), draw.NewPoint(2, 12),
		},
		{draw.NewPoint(0, 0), draw.NewPoint(2, 0), draw.NewPoint(0, 2)},
		{draw.NewPoint(12, 12), draw.NewPoint(10, 12), draw.NewPoint(12, 10)},
	})
	stripe.SetFillColor(creator.ColorRed)
	if err := cell.Draw(stripe); err != nil {
		return nil, err
	}

	square := c.NewRectangle(7, 7, 3, 3)
	square.SetFillColor(creator.ColorBlue)
	square.SetBorderWidth(0)
	if err := cell.Draw(square); err != nil {
		return nil, err
	}
	return cell, nil
}

// coloredPattern fills a rectangle with the cell as drawn, keeping the red
// stripe and the blue square.
func coloredPattern(c *creator.Creator, cell *creator.Block) error {
	if err := label(c, "Colored pattern: the cell keeps its own colors", 50, 50, 14); err != nil {
		return err
	}

	pattern := c.NewTilingPattern(cell, 0, 0)

	rect := c.NewRectangle(50, 80, 240, 160)
	rect.SetFillColor(pattern)
	return c.Draw(rect)
}

// uncoloredPattern fills rectangles with the same cell as an uncolored
// pattern. Each rectangle picks its color with WithColor; the cell colors are
// dropped, so the stripe and the square are painted in that one color.
func uncoloredPattern(c *creator.Creator, cell *creator.Block) error {
	if err := label(c, "Uncolored pattern: the same cell, painted with WithColor", 50, 290, 14); err != nil {
		return err
	}

	pattern := c.NewTilingPattern(cell, 0, 0)
	pattern.SetUncolored(true)

	fills := []struct {
		name  string
		color creator.Color
	}{
		{"WithColor(ColorRed)", pattern.WithColor(creator.ColorRed)},
		{"WithColor(green RGB)", pattern.WithColor(creator.ColorRGBFrom8bit(0x1E, 0x84, 0x49))},
		{"WithColor(cyan CMYK)", pattern.WithColor(creator.ColorCMYKFromArithmetic(1, 0, 0, 0))},
		{"WithColor(gray)", pattern.WithColor(creator.ColorGrayFromArithmetic(0.6))},
		{"WithColor(orange RGB)", pattern.WithColor(creator.ColorRGBFrom8bit(0xE6, 0x7E, 0x22))},
		{"pattern used directly", pattern},
	}
	for i, fill := range fills {
		x := 50 + float64(i%3)*170
		y := 320 + float64(i/3)*190

		rect := c.NewRectangle(x, y, 150, 150)
		rect.SetFillColor(fill.color)
		if err := c.Draw(rect); err != nil {
			return err
		}
		if err := label(c, fill.name, x, y+155, 10); err != nil {
			return err
		}
	}
	return nil
}

// label draws `text` with its top left corner at `x`, `y`.
func label(c *creator.Creator, text string, x, y, size float64) error {
	p := c.NewStyledParagraph()
	p.SetPos(x, y)
	chunk := p.Append(text)
	chunk.Style.FontSize = size
	return c.Draw(p)
}
