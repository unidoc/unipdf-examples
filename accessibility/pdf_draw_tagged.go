// This example builds a tagged PDF from a structure tree the program owns and
// lets the creator do the marked-content bookkeeping with Creator.DrawTagged.
//
// Each component is drawn under an element of the program's tree. The creator
// numbers the marked content on the pages the component lands on and fills in
// /Pg, the MCID references and the ParentTree when the document is written, so
// a paragraph or a table that runs onto the next page, or content pushed back
// by the table of contents, stays correctly tagged. No SetMarkedContentID,
// SetStructPageNumber or GenerateKDict calls are needed.
//
// DrawTagged returns the structure element written for the component, so
// attributes such as Lang, ID or Alt are set on it directly.
//
// After writing, the example reads the file back and runs model/tagcheck,
// which reports duplicate or unresolved MCIDs, nested content items and
// content that is neither tagged nor an artifact.
//
// Compare with pdf_tag_table.go and pdf_tag_list.go, which tag the same kind
// of content by hand.
//
// Run as: go run pdf_draw_tagged.go

package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/core"
	"github.com/unidoc/unipdf/v5/creator"
	"github.com/unidoc/unipdf/v5/model"
	"github.com/unidoc/unipdf/v5/model/tagcheck"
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
	outputPath := "pdf_draw_tagged.pdf"

	c := creator.New()
	c.SetPageMargins(50, 50, 50, 50)
	c.SetLanguage("en-US")
	c.AddTOC = true

	// The program owns the structure tree: Document > [TOC, Sect, Sect].
	structTreeRoot := model.NewStructTreeRoot()
	doc := newElement(model.StructureTypeDocument)
	structTreeRoot.AddKDict(doc)
	c.SetStructTreeRoot(structTreeRoot)

	// A chapter with a long paragraph that wraps onto the next page. The
	// chapter writes its own Sect, and the TOC goes under the parent of the
	// first tagged component, so both land directly under Document.
	ch := c.NewChapter("Overview")
	p := c.NewStyledParagraph()
	p.SetText(strings.Repeat("Sales grew in every region this quarter, led by the new product line. ", 120))
	if err := ch.Add(p); err != nil {
		log.Fatalf("Error adding paragraph: %v", err)
	}
	if _, err := c.DrawTagged(ch, doc); err != nil {
		log.Fatalf("Error drawing chapter: %v", err)
	}

	products := newElement(model.StructureTypeSection)
	doc.AddKChild(products)

	// A table that runs over two pages. Its element is returned, so the
	// language is set on the Table element the creator writes.
	table, err := productTable(c)
	if err != nil {
		log.Fatalf("Error creating table: %v", err)
	}
	tableElem, err := c.DrawTagged(table, products)
	if err != nil {
		log.Fatalf("Error drawing table: %v", err)
	}
	tableElem.Lang = core.MakeString("en-GB")
	tableElem.ID = core.MakeString("product-table")

	// A list, drawn under the same section.
	list := c.NewList()
	for _, item := range []string{"Free shipping on orders over $50", "Extended warranty", "Volume discounts"} {
		if _, _, err := list.AddTextItem(item); err != nil {
			log.Fatalf("Error adding list item: %v", err)
		}
	}
	if _, err := c.DrawTagged(list, products); err != nil {
		log.Fatalf("Error drawing list: %v", err)
	}

	if err := c.WriteToFile(outputPath); err != nil {
		log.Fatalf("Error writing PDF: %v", err)
	}

	if err := checkTagging(outputPath); err != nil {
		log.Fatalf("Tagging check failed: %v", err)
	}
	fmt.Printf("Wrote %s; every MCID resolves through the ParentTree.\n", outputPath)
}

// newElement returns a structure element of the given type.
func newElement(structureType model.StructureType) *model.KDict {
	k := model.NewKDictionary()
	k.S = core.MakeName(string(structureType))
	return k
}

// productTable returns a table with a header row and enough rows to run onto
// a second page.
func productTable(c *creator.Creator) (*creator.Table, error) {
	table := c.NewTable(3)
	table.SetMargins(0, 0, 10, 0)
	if err := table.SetHeaderRows(1, 1); err != nil {
		return nil, err
	}

	addCell := func(text string) error {
		p := c.NewStyledParagraph()
		p.SetText(text)
		cell := table.NewCell()
		cell.SetBorder(creator.CellBorderSideAll, creator.CellBorderStyleSingle, 1)
		return cell.SetContent(p)
	}

	for _, h := range []string{"Product", "Description", "Price"} {
		if err := addCell(h); err != nil {
			return nil, err
		}
	}
	for i := 1; i <= 60; i++ {
		for _, text := range []string{fmt.Sprintf("Product #%d", i), fmt.Sprintf("Description #%d", i), fmt.Sprintf("$%d", i*10)} {
			if err := addCell(text); err != nil {
				return nil, err
			}
		}
	}
	return table, nil
}

// checkTagging reads the written file back and checks its tagged structure.
func checkTagging(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	r, err := model.NewPdfReader(f)
	if err != nil {
		return err
	}
	if err := tagcheck.CheckStructure(r); err != nil {
		return err
	}
	return tagcheck.CheckAllContentMarked(r)
}
