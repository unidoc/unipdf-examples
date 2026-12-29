/*
 * Configuring a whole document from a creator template.
 *
 * The <document> tag sets the page size, orientation, margins, catalog
 * language and title, and carries default typography to everything inside it.
 * <toc/> turns on the table of contents and styles it. <header> and <footer>
 * hold content drawn on every page; they are executed again for each page, so
 * they can call the page helpers pageNum, totalPages and chapter.
 *
 * chapter returns the innermost chapter whose heading was laid out on or
 * before the page, including a heading further down the same page. Each
 * chapter and section starts with a <page-break>, so the running header names
 * the chapter the page is in.
 *
 * With these tags the Go side only loads data and draws the template: no
 * SetPageMargins, AddTOC, DrawHeader or DrawFooter calls are needed.
 *
 * Run as: go run pdf_document_header_footer.go
 */

package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/creator"
)

func init() {
	// Make sure to load your metered License API key prior to using the library.
	// If you need a key, you can sign up and create a free one at https://cloud.unidoc.io.
	err := license.SetMeteredKey(os.Getenv(`UNIDOC_LICENSE_API_KEY`))
	if err != nil {
		panic(err)
	}
}

func main() {
	report, err := readReport("report.json")
	if err != nil {
		log.Fatal(err)
	}

	tpl, err := os.Open("templates/main.tpl")
	if err != nil {
		log.Fatal(err)
	}
	defer tpl.Close()

	// Strict mode reports template problems as errors instead of logging them.
	c := creator.New()
	if err := c.DrawTemplate(tpl, report, &creator.TemplateOptions{Strict: true}); err != nil {
		log.Fatal(err)
	}

	if err := c.WriteToFile("unipdf-document-header-footer.pdf"); err != nil {
		log.Fatal(err)
	}
}

// readReport reads the report data from the specified JSON file.
func readReport(jsonFile string) (*Report, error) {
	file, err := os.Open(jsonFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	report := &Report{}
	if err := json.NewDecoder(file).Decode(report); err != nil {
		return nil, err
	}
	return report, nil
}

// Report holds the document title and its chapters.
type Report struct {
	Title    string     `json:"title"`
	Chapters []*Chapter `json:"chapters"`
}

// Chapter holds a chapter title, its paragraphs and its sections. Sections
// are rendered as subchapters.
type Chapter struct {
	Title      string     `json:"title"`
	Paragraphs []string   `json:"paragraphs"`
	Sections   []*Chapter `json:"sections"`
}
