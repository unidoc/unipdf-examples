/*
 * Positioning the grid of a tiling pattern.
 *
 * A tiling pattern repeats its cell on a grid that starts at the bottom left
 * corner of the page. Shapes filled with the pattern show the part of the
 * grid they cover, so the same pattern starts at a different point of the
 * cell in shapes at different positions. PDF has no built-in patterns; the
 * cell is a creator.Block drawn by the caller.
 *
 * TilingPattern.SetMatrix(a, b, c, d, e, f) maps the pattern grid to the
 * page: a and d scale it, e and f offset it. Set the matrix before the first
 * use of the pattern; create one pattern per matrix, since they can share the
 * same cell.
 *
 * Content drawn into a Block keeps its pattern grid relative to the block.
 * When the block is positioned, scaled or rotated, the grid moves with it, so
 * a block drawn at two positions shows the same pattern in both.
 *
 * Run as: go run pdf_tiling_pattern_matrix.go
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
	c.NewPage()

	cell, err := checkerCell(c)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := scaledGrid(c, cell); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := offsetGrid(c, cell); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := movedBlock(c, cell); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if err := c.WriteToFile("unipdf-tiling-pattern-matrix.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

// checkerCell returns a 20x20 checkerboard cell with a dark square at the top
// left and bottom right.
func checkerCell(c *creator.Creator) (*creator.Block, error) {
	cell := creator.NewBlock(20, 20)

	light := c.NewRectangle(0, 0, 20, 20)
	light.SetFillColor(creator.ColorRGBFrom8bit(0xF2, 0xE8, 0xCF))
	light.SetBorderWidth(0)
	if err := cell.Draw(light); err != nil {
		return nil, err
	}
	for _, pos := range [][2]float64{{0, 0}, {10, 10}} {
		dark := c.NewRectangle(pos[0], pos[1], 10, 10)
		dark.SetFillColor(creator.ColorRGBFrom8bit(0x38, 0x4B, 0x5E))
		dark.SetBorderWidth(0)
		if err := cell.Draw(dark); err != nil {
			return nil, err
		}
	}
	return cell, nil
}

// scaledGrid fills three rectangles with the same cell at different scales.
func scaledGrid(c *creator.Creator, cell *creator.Block) error {
	if err := label(c, "SetMatrix scales the grid: one cell at three scales", 50, 40, 14); err != nil {
		return err
	}

	scales := []float64{0.5, 1, 2}
	for i, s := range scales {
		pattern := c.NewTilingPattern(cell, 0, 0)
		pattern.SetMatrix(s, 0, 0, s, 0, 0)

		x := 50 + float64(i)*175
		rect := c.NewRectangle(x, 70, 160, 120)
		rect.SetFillColor(pattern)
		if err := c.Draw(rect); err != nil {
			return err
		}
		if err := label(c, fmt.Sprintf("SetMatrix(%g, 0, 0, %g, 0, 0)", s, s), x, 195, 10); err != nil {
			return err
		}
	}
	return nil
}

// offsetGrid fills two touching rectangles, the lower one with the grid
// offset by half a cell, so its squares sit under the opposite color.
func offsetGrid(c *creator.Creator, cell *creator.Block) error {
	if err := label(c, "SetMatrix offsets the grid: the lower half is moved by 10 units", 50, 240, 14); err != nil {
		return err
	}

	plain := c.NewTilingPattern(cell, 0, 0)
	shifted := c.NewTilingPattern(cell, 0, 0)
	shifted.SetMatrix(1, 0, 0, 1, 10, 0)

	top := c.NewRectangle(50, 270, 510, 60)
	top.SetFillColor(plain)
	top.SetBorderWidth(0)
	if err := c.Draw(top); err != nil {
		return err
	}

	bottom := c.NewRectangle(50, 330, 510, 60)
	bottom.SetFillColor(shifted)
	bottom.SetBorderWidth(0)
	return c.Draw(bottom)
}

// movedBlock compares rectangles drawn on the page with rectangles drawn in a
// block that is then positioned. On the page the two rectangles cut the grid
// at different points, so their edges cut through squares. The block is 10x5
// cells and carries its grid along, so both copies show whole squares.
func movedBlock(c *creator.Creator, cell *creator.Block) error {
	pattern := c.NewTilingPattern(cell, 0, 0)
	positions := [][2]float64{{50, 470}, {317, 485}}

	if err := label(c, "Drawn on the page: the grid stays put", 50, 440, 14); err != nil {
		return err
	}
	for _, pos := range positions {
		rect := c.NewRectangle(pos[0], pos[1], 200, 100)
		rect.SetFillColor(pattern)
		if err := c.Draw(rect); err != nil {
			return err
		}
	}

	if err := label(c, "Drawn in a moved Block: the grid follows the block", 50, 610, 14); err != nil {
		return err
	}
	block := creator.NewBlock(200, 100)
	rect := c.NewRectangle(0, 0, 200, 100)
	rect.SetFillColor(pattern)
	if err := block.Draw(rect); err != nil {
		return err
	}
	for _, pos := range positions {
		block.SetPos(pos[0], pos[1]+170)
		if err := c.Draw(block); err != nil {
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
