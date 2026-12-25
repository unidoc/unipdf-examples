/*
 * Gradients with transparent color stops.
 *
 * A color stop made with creator.NewColorPointWithAlpha, or added with
 * AddColorStopWithAlpha on a linear or radial gradient, carries an opacity
 * from 0 (transparent) to 1 (opaque). When any stop is below full opacity the
 * gradient is painted through a soft mask, so whatever was drawn underneath
 * shows through the transparent parts.
 *
 * The color of a fully transparent stop is ignored: the colors on either side
 * fade out towards it instead of blending into its color.
 *
 * Run as: go run pdf_gradient_transparent_stops.go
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

	if err := fadeOutText(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := radialVignette(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := transparentMiddleStop(c); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := c.WriteToFile("unipdf-gradient-transparent-stops.pdf"); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

// fadeOutText draws a paragraph and fades its lower half into the white page
// with a white gradient that goes from transparent to opaque.
func fadeOutText(c *creator.Creator) error {
	if err := drawLabel(c, 50, 50, "Fade to transparent over text"); err != nil {
		return err
	}

	p := c.NewStyledParagraph()
	p.SetPos(50, 75)
	p.SetWidth(512)
	p.SetLineHeight(1.3)
	chunk := p.Append("A gradient stop with an alpha below 1 lets the content under " +
		"the shape show through. This paragraph is drawn first, then a rectangle " +
		"filled with a white gradient is drawn over its lower half. At the top of " +
		"the rectangle the white is fully transparent, so the text is untouched. " +
		"Towards the bottom it becomes opaque, and the last lines disappear into " +
		"the page, the way a preview cuts off an article before a read more link. " +
		"The same effect works over images, charts or any other content.")
	chunk.Style.FontSize = 13
	if err := c.Draw(p); err != nil {
		return err
	}

	// Angle 270 runs the gradient from the top of the box (stop 0) to the
	// bottom (stop 1).
	fade := c.NewLinearGradientColor([]*creator.ColorPoint{
		creator.NewColorPointWithAlpha(creator.ColorWhite, 0.0, 0.0),
		creator.NewColorPointWithAlpha(creator.ColorWhite, 1.0, 1.0),
	})
	fade.SetAngle(270)

	rect := c.NewRectangle(45, 110, 522, 70)
	rect.SetFillColor(fade)
	rect.SetBorderWidth(0)
	return c.Draw(rect)
}

// radialVignette draws colored stripes and darkens their edges with a radial
// gradient that is transparent in the center and mostly opaque black at the rim.
func radialVignette(c *creator.Creator) error {
	if err := drawLabel(c, 50, 220, "Radial vignette over stripes"); err != nil {
		return err
	}

	colors := []creator.Color{
		creator.ColorRGBFromHex("#e53e3e"),
		creator.ColorRGBFromHex("#dd6b20"),
		creator.ColorRGBFromHex("#d69e2e"),
		creator.ColorRGBFromHex("#38a169"),
		creator.ColorRGBFromHex("#3182ce"),
		creator.ColorRGBFromHex("#805ad5"),
	}
	for i, color := range colors {
		stripe := c.NewRectangle(50+float64(i)*85, 245, 85, 200)
		stripe.SetFillColor(color)
		stripe.SetBorderWidth(0)
		if err := c.Draw(stripe); err != nil {
			return err
		}
	}

	// Offset 0, 0 from the default center anchor, inner radius 0 and an outer
	// radius of -1, which reaches the farthest corner of the filled area.
	vignette := c.NewRadialGradientColor(0, 0, 0, -1, nil)
	vignette.AddColorStopWithAlpha(creator.ColorBlack, 0.0, 0.0)
	vignette.AddColorStopWithAlpha(creator.ColorBlack, 0.4, 0.0)
	vignette.AddColorStopWithAlpha(creator.ColorBlack, 1.0, 0.85)

	rect := c.NewRectangle(50, 245, 510, 200)
	rect.SetFillColor(vignette)
	rect.SetBorderWidth(0)
	return c.Draw(rect)
}

// transparentMiddleStop compares a fully transparent middle stop, whose color
// is ignored, with a half transparent one, whose color is mixed in.
func transparentMiddleStop(c *creator.Creator) error {
	if err := drawLabel(c, 50, 480, "Middle stop at alpha 0 (top) and alpha 0.5 (bottom)"); err != nil {
		return err
	}

	// A checkerboard makes the transparent parts easy to see.
	for row := 0; row < 8; row++ {
		for col := 0; col < 51; col++ {
			if (row+col)%2 == 1 {
				continue
			}
			cell := c.NewRectangle(50+float64(col)*10, 505+float64(row)*10, 10, 10)
			cell.SetFillColor(creator.ColorRGBFromHex("#cbd5e0"))
			cell.SetBorderWidth(0)
			if err := c.Draw(cell); err != nil {
				return err
			}
		}
	}

	// The black middle stop is fully transparent, so red fades out to the
	// middle and blue fades in after it without any black in between.
	hidden := c.NewLinearGradientColor([]*creator.ColorPoint{
		creator.NewColorPoint(creator.ColorRGBFromHex("#e53e3e"), 0.0),
		creator.NewColorPointWithAlpha(creator.ColorBlack, 0.5, 0.0),
		creator.NewColorPoint(creator.ColorRGBFromHex("#3182ce"), 1.0),
	})
	top := c.NewRectangle(50, 505, 510, 35)
	top.SetFillColor(hidden)
	top.SetBorderWidth(0)
	if err := c.Draw(top); err != nil {
		return err
	}

	// At alpha 0.5 the black stop keeps its color, so the middle turns dark.
	mixed := c.NewLinearGradientColor([]*creator.ColorPoint{
		creator.NewColorPoint(creator.ColorRGBFromHex("#e53e3e"), 0.0),
		creator.NewColorPointWithAlpha(creator.ColorBlack, 0.5, 0.5),
		creator.NewColorPoint(creator.ColorRGBFromHex("#3182ce"), 1.0),
	})
	bottom := c.NewRectangle(50, 550, 510, 35)
	bottom.SetFillColor(mixed)
	bottom.SetBorderWidth(0)
	return c.Draw(bottom)
}

// drawLabel writes a short caption at the given position.
func drawLabel(c *creator.Creator, x, y float64, text string) error {
	p := c.NewStyledParagraph()
	p.SetPos(x, y)
	chunk := p.Append(text)
	chunk.Style.FontSize = 14
	return c.Draw(p)
}
