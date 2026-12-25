/*
 * Function-based gradients.
 *
 * Creator.NewFunctionBasedGradient builds a gradient from a PostScript
 * calculator program instead of color stops. The program is run for each point
 * of the filled area: it starts with x and y on the stack, both from 0 to 1
 * across the shape's bounding box (y = 0 is the bottom edge), and leaves the
 * color components there. One value gives a gray, three give RGB and four give
 * CMYK. Because the color depends on both x and y, the gradient can vary in two
 * dimensions, which linear and radial gradients cannot.
 *
 * The result is a creator.Color, so it is assigned with SetFillColor like any
 * flat color.
 *
 * Run as: go run pdf_gradient_function_based.go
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

	if err := rgbRectangle(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := grayEllipse(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := cmykPolygon(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := c.WriteToFile("unipdf-gradient-function-based.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

// rgbRectangle fills a rectangle with RGB(x, y, 0.6): red grows to the right
// and green grows upwards.
func rgbRectangle(c *creator.Creator) error {
	if err := drawLabel(c, 50, 50, "RGB program { 0.6 } on a rectangle"); err != nil {
		return err
	}

	// x and y are already on the stack; pushing 0.6 makes three components.
	gradient := c.NewFunctionBasedGradient("{ 0.6 }")

	rect := c.NewRectangle(50, 75, 512, 180)
	rect.SetFillColor(gradient)
	rect.SetBorderColor(creator.ColorBlack)
	return c.Draw(rect)
}

// grayEllipse fills an ellipse with a grayscale interference pattern,
// (sin(1080x) + sin(1080y)) / 4 + 0.5, which repeats three times on each axis.
func grayEllipse(c *creator.Creator) error {
	if err := drawLabel(c, 50, 285, "Grayscale program on an ellipse"); err != nil {
		return err
	}

	// PostScript sin takes degrees. The single value left on the stack selects
	// DeviceGray.
	gradient := c.NewFunctionBasedGradient("{ 1080 mul sin exch 1080 mul sin add 4 div 0.5 add }")

	ellipse := c.NewEllipse(180, 410, 260, 200)
	ellipse.SetFillColor(gradient)
	ellipse.SetBorderColor(creator.ColorBlack)
	return c.Draw(ellipse)
}

// cmykPolygon fills a hexagon with a CMYK program driven by the distance d from
// the center of its bounding box: magenta in the middle turning cyan towards
// the corners.
func cmykPolygon(c *creator.Creator) error {
	if err := drawLabel(c, 330, 285, "CMYK program on a polygon"); err != nil {
		return err
	}

	// Leaves C = d, M = 1 - d, Y = 0, K = 0. Values outside 0-1 are clipped.
	program := "{ 0.5 sub dup mul exch 0.5 sub dup mul add sqrt 2 mul dup 1 exch sub 0 0 }"
	gradient := c.NewFunctionBasedGradient(program)

	polygon := c.NewPolygon([][]draw.Point{{
		{X: 390, Y: 315},
		{X: 500, Y: 315},
		{X: 555, Y: 410},
		{X: 500, Y: 505},
		{X: 390, Y: 505},
		{X: 335, Y: 410},
	}})
	polygon.SetFillColor(gradient)
	polygon.SetBorderColor(creator.ColorBlack)
	polygon.SetBorderWidth(1)
	return c.Draw(polygon)
}

// drawLabel writes a short caption at the given position.
func drawLabel(c *creator.Creator, x, y float64, text string) error {
	p := c.NewStyledParagraph()
	p.SetPos(x, y)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}
