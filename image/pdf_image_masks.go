/*
 * Masking creator images with soft, stencil and color key masks.
 *
 * A mask decides which parts of an image are painted. The creator Image type
 * supports the three kinds PDF defines:
 *
 *   - SetSoftMask attaches an 8-bit grayscale mask (/SMask). White areas of
 *     the mask are opaque, black areas are transparent and grays in between
 *     are partly transparent.
 *   - SetStencilMask attaches a 1-bit mask (/Mask with /ImageMask true).
 *     Each pixel is either painted or not. A grayscale mask is binarized at
 *     the given threshold.
 *   - SetColorKeyMask removes every pixel whose color components all fall
 *     inside the given [min max] ranges, compared on raw sample values.
 *
 * OptimizeAlphaMask is for images that already carry an alpha channel with
 * only fully opaque and fully transparent pixels. It stores that alpha as a
 * 1-bit stencil instead of an 8-bit soft mask.
 *
 * Each panel on the page draws a checkerboard behind the image so the
 * transparent areas are visible.
 *
 * Run as: go run pdf_image_masks.go
 */

package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/core"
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

// Size in pixels of every generated image and mask. At the default 72 DPI
// one pixel is one point on the page.
const imageSize = 200

func main() {
	outputPath := "image_masks.pdf"
	if err := buildPage(outputPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Complete, see output file: %s\n", outputPath)
}

// buildPage draws the four mask panels on one page and writes the PDF.
func buildPage(outputPath string) error {
	c := creator.New()
	c.NewPage()

	title := c.NewStyledParagraph()
	title.Append("Image masks").Style.FontSize = 20
	title.SetPos(50, 40)
	if err := c.Draw(title); err != nil {
		return err
	}

	if err := softMask(c, 70, 100); err != nil {
		return err
	}
	if err := stencilMask(c, 340, 100); err != nil {
		return err
	}
	if err := colorKeyMask(c, 70, 420); err != nil {
		return err
	}
	if err := optimizedAlphaMask(c, 340, 420); err != nil {
		return err
	}

	return c.WriteToFile(outputPath)
}

// softMask fades the image out towards its edges with a radial gradient mask.
func softMask(c *creator.Creator, x, y float64) error {
	img, err := c.NewImageFromGoImage(colorfulImage())
	if err != nil {
		return err
	}

	mask, err := model.ImageHandling.NewImageFromGoImage(radialMask())
	if err != nil {
		return err
	}
	if err := img.SetSoftMask(mask); err != nil {
		return err
	}

	return drawPanel(c, img, x, y, "SetSoftMask: radial gradient")
}

// stencilMask uses the same radial gradient as softMask, binarized at 128.
// The soft fade becomes a hard-edged disc.
func stencilMask(c *creator.Creator, x, y float64) error {
	img, err := c.NewImageFromGoImage(colorfulImage())
	if err != nil {
		return err
	}

	mask, err := model.ImageHandling.NewImageFromGoImage(radialMask())
	if err != nil {
		return err
	}
	// Mask pixels with luminance 128 or more are painted, the rest are not.
	if err := img.SetStencilMask(mask, 128); err != nil {
		return err
	}

	return drawPanel(c, img, x, y, "SetStencilMask: same gradient, threshold 128")
}

// colorKeyMask removes the pure green background of an RGB image.
func colorKeyMask(c *creator.Creator, x, y float64) error {
	src := image.NewRGBA(image.Rect(0, 0, imageSize, imageSize))
	for py := 0; py < imageSize; py++ {
		for px := 0; px < imageSize; px++ {
			src.Set(px, py, color.RGBA{0, 255, 0, 255})
			// Three overlapping discs on the green background.
			if inCircle(px, py, 70, 75, 55) {
				src.Set(px, py, color.RGBA{220, 40, 40, 255})
			}
			if inCircle(px, py, 130, 75, 55) {
				src.Set(px, py, color.RGBA{40, 80, 220, 255})
			}
			if inCircle(px, py, 100, 130, 55) {
				src.Set(px, py, color.RGBA{240, 180, 20, 255})
			}
		}
	}

	img, err := c.NewImageFromGoImage(src)
	if err != nil {
		return err
	}
	// One [min max] pair per component, in raw 8-bit sample values: R, G, B.
	// Color keying is unreliable on JPEG sources, because lossy compression
	// shifts the sample values around the key color.
	if err := img.SetColorKeyMask([]int{0, 10, 245, 255, 0, 10}); err != nil {
		return err
	}

	return drawPanel(c, img, x, y, "SetColorKeyMask: green removed")
}

// optimizedAlphaMask draws an image whose alpha channel is either 0 or 255
// and stores that alpha as a 1-bit stencil.
func optimizedAlphaMask(c *creator.Creator, x, y float64) error {
	src := image.NewNRGBA(image.Rect(0, 0, imageSize, imageSize))
	base := colorfulImage()
	for py := 0; py < imageSize; py++ {
		for px := 0; px < imageSize; px++ {
			r, g, b, _ := base.At(px, py).RGBA()
			a := uint8(0)
			// A ring with a grid of square holes.
			if inCircle(px, py, 100, 100, 95) && !inCircle(px, py, 100, 100, 40) &&
				!(px%25 < 12 && py%25 < 12) {
				a = 255
			}
			src.SetNRGBA(px, py, color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), a})
		}
	}

	modelImg, err := model.ImageHandling.NewImageFromGoImage(src)
	if err != nil {
		return err
	}
	img, err := c.NewImage(modelImg)
	if err != nil {
		return err
	}
	// Without an explicit encoder OptimizeAlphaMask stores the image with
	// Flate, which makes this image about 40 times larger than with DCT.
	img.SetEncoder(core.NewDCTEncoder())

	// OptimizeAlphaMask returns false and leaves the image unchanged when any
	// alpha value is between 0 and 255.
	if !img.OptimizeAlphaMask() {
		return fmt.Errorf("alpha channel is not binary")
	}
	fmt.Printf("Alpha channel, uncompressed: %d bytes as an 8-bit SMask, %d bytes as a 1-bit stencil\n",
		len(modelImg.AlphaData()), (modelImg.Width+7)/8*modelImg.Height)

	return drawPanel(c, img, x, y, "OptimizeAlphaMask: binary alpha as a stencil")
}

// drawPanel draws a checkerboard, the image on top of it and a caption below.
func drawPanel(c *creator.Creator, img *creator.Image, x, y float64, caption string) error {
	const cell = 20.0
	light := creator.ColorRGBFrom8bit(0xDD, 0xDD, 0xDD)
	dark := creator.ColorRGBFrom8bit(0x99, 0x99, 0x99)
	for row := 0; row < imageSize/cell; row++ {
		for col := 0; col < imageSize/cell; col++ {
			r := c.NewRectangle(x+float64(col)*cell, y+float64(row)*cell, cell, cell)
			r.SetBorderWidth(0)
			if (row+col)%2 == 0 {
				r.SetFillColor(light)
			} else {
				r.SetFillColor(dark)
			}
			if err := c.Draw(r); err != nil {
				return err
			}
		}
	}

	img.SetPos(x, y)
	if err := c.Draw(img); err != nil {
		return err
	}

	p := c.NewStyledParagraph()
	p.Append(caption).Style.FontSize = 10
	p.SetPos(x, y+imageSize+8)
	return c.Draw(p)
}

// colorfulImage returns an opaque image with a hue gradient.
func colorfulImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, imageSize, imageSize))
	for py := 0; py < imageSize; py++ {
		for px := 0; px < imageSize; px++ {
			img.Set(px, py, color.RGBA{
				R: uint8(255 * px / imageSize),
				G: uint8(255 * py / imageSize),
				B: uint8(255 - 255*px/imageSize),
				A: 255,
			})
		}
	}
	return img
}

// radialMask returns a grayscale mask, white at the center and black at the
// corners.
func radialMask() image.Image {
	mask := image.NewGray(image.Rect(0, 0, imageSize, imageSize))
	center := float64(imageSize) / 2
	maxDist := math.Hypot(center, center)
	for py := 0; py < imageSize; py++ {
		for px := 0; px < imageSize; px++ {
			d := math.Hypot(float64(px)-center, float64(py)-center) / maxDist
			mask.SetGray(px, py, color.Gray{Y: uint8(255 * (1 - d))})
		}
	}
	return mask
}

// inCircle reports whether pixel (px, py) lies inside the circle at (cx, cy).
func inCircle(px, py, cx, cy, radius int) bool {
	dx, dy := px-cx, py-cy
	return dx*dx+dy*dy <= radius*radius
}
