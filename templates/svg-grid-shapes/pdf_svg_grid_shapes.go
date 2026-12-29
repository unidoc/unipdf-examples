/*
 * Drawing SVG, grids and shapes from a creator template, with fonts, images,
 * SVG files and subtemplates read from an embedded filesystem.
 *
 * TemplateOptions.FS makes every `path('...')` reference in the template (fonts,
 * images and SVG files) read from the given fs.FS instead of the OS
 * filesystem, and TemplateOptions.SubtemplatePatterns loads subtemplates from
 * it by glob. Here the FS is an embed.FS, so the binary carries its template
 * and resources and runs from any directory.
 *
 * The template uses:
 *   - <grid>, <grid-row> and <grid-cell> for the station table, with a header
 *     row and a cell spanning two columns.
 *   - <svg> with inline markup for the status dots and with a src file for the
 *     sensor icons.
 *   - <polygon>, <polyline>, <curve> and <bezier-curve> for the charts. These
 *     are positioned in page coordinates, from the top left corner.
 *
 * The template is rendered in lenient mode, where an image that cannot be
 * loaded is logged and drawn as a gray placeholder of the tag's size. The site
 * map image is not shipped, so a placeholder appears in its place.
 *
 * Run as: go run pdf_svg_grid_shapes.go
 */

package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strings"

	"github.com/unidoc/unipdf/v5/common"
	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
)

// The README screenshot in templates/res is left out of the binary.
//
//go:embed templates/main.tpl templates/parts templates/res/icons
//go:embed templates/res/Roboto-Regular.ttf templates/res/unidoc-logo.png
var templateFiles embed.FS

func init() {
	// Make sure to load your metered License API key prior to using the library.
	// If you need a key, you can sign up and create a free one at https://cloud.unidoc.io.
	err := license.SetMeteredKey(os.Getenv(`UNIDOC_LICENSE_API_KEY`))
	if err != nil {
		panic(err)
	}

	// Print the error logged for the missing site map image.
	common.SetLogger(common.NewConsoleLogger(common.LogLevelError))
}

// Station is one row of the station table.
type Station struct {
	Name        string
	Sensor      string
	Reading     string
	StatusColor string
}

func main() {
	// Resource paths in the template are relative to the templates folder.
	tplFS, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		log.Fatal(err)
	}

	mainTpl, err := tplFS.Open("main.tpl")
	if err != nil {
		log.Fatal(err)
	}
	defer mainTpl.Close()

	opts := &creator.TemplateOptions{
		FS:                  tplFS,
		SubtemplatePatterns: []string{"parts/*.tpl"},
		FileName:            "main.tpl",
	}

	c := creator.New()
	c.SetPageMargins(50, 50, 50, 50)
	if err := c.DrawTemplate(mainTpl, reportData(), opts); err != nil {
		log.Fatal(err)
	}

	if err := c.WriteToFile("unipdf-svg-grid-shapes.pdf"); err != nil {
		log.Fatal(err)
	}
}

// reportData returns the template data: the station rows and the rainfall
// chart points.
func reportData() map[string]any {
	stations := []Station{
		{"Harbor Point", "rain", "18.4 mm in the last 24 h", "#27ae60"},
		{"Ridge Top", "wind", "42 km/h gusting 61 km/h", "#f39c12"},
		{"Old Mill", "sun", "612 W/m2 at noon", "#27ae60"},
		{"North Quay", "rain", "No data since 06:40", "#c0392b"},
		{"Airfield", "wind", "17 km/h from the west", "#27ae60"},
	}

	rainfall := []float64{2.1, 0, 5.4, 12.8, 18.4, 7.3, 3.0}
	line, area, peakX, peakY, peakIdx := rainfallPoints(rainfall)

	return map[string]any{
		"Date":      "14 March 2027",
		"Stations":  stations,
		"RainLine":  line,
		"RainArea":  area,
		"PeakX":     peakX,
		"PeakY":     peakY,
		"PeakLabel": fmt.Sprintf("%.1f mm on day %d", rainfall[peakIdx], peakIdx+1),
	}
}

// rainfallPoints scales the daily values into the chart box spanning x 60 to
// 300 and y 480 to 600. It returns the polyline points, the polygon points of
// the area under the line, and the position and index of the highest value.
func rainfallPoints(values []float64) (string, string, float64, float64, int) {
	const (
		left, right = 60.0, 300.0
		top, bottom = 480.0, 600.0
		maxValue    = 20.0
	)

	var pts []string
	var peakX, peakY float64
	peakIdx := 0
	step := (right - left) / float64(len(values)-1)
	for i, v := range values {
		x := left + float64(i)*step
		y := bottom - v/maxValue*(bottom-top)
		pts = append(pts, fmt.Sprintf("%.1f %.1f", x, y))
		if v > values[peakIdx] || i == 0 {
			peakIdx, peakX, peakY = i, x, y
		}
	}

	line := strings.Join(pts, ", ")
	area := fmt.Sprintf("%.1f %.1f, %s, %.1f %.1f", left, bottom, line, right, bottom)
	return line, area, peakX, peakY, peakIdx
}
