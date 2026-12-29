/*
 * Exporting form field values to an FDF file and filling a blank form from it.
 *
 * fdf.NewFromReader collects the value of every terminal field of a filled
 * form and records the source document's /ID when the source has one. Each
 * field becomes one /T (fully qualified name) and /V (value) pair: text as a
 * PDF text string, check box and radio button states as names, multi-select
 * values as arrays.
 * Fields without a value and signature fields are left out.
 * SetSourceFile records which PDF the data belongs to (/F), and WriteToFile
 * writes the file.
 *
 * The second half loads the FDF back with fdf.LoadFromPath and fills a blank
 * copy of the same form, generating field appearances so the values display
 * while the fields stay editable.
 *
 * Run as: go run pdf_form_export_fdf.go
 */

package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/unidoc/unipdf/v5/annotator"
	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/core"
	"github.com/unidoc/unipdf/v5/fdf"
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

func main() {
	filledPath := "filled_form_rich.pdf"
	blankPath := "sample_form.pdf"
	fdfPath := "form_data.fdf"
	outputPath := "form_refilled_from_fdf.pdf"

	if err := exportFDF(filledPath, blankPath, fdfPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := printFDF(fdfPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := fillFromFDF(blankPath, fdfPath, outputPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Filled form written to %s\n", outputPath)
}

// exportFDF writes the field values of the form in `filledPath` to `fdfPath`,
// naming `formPath` as the form the data belongs to.
func exportFDF(filledPath, formPath, fdfPath string) error {
	pdfReader, f, err := model.NewPdfReaderFromFile(filledPath, nil)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := fdf.NewFromReader(pdfReader)
	if err != nil {
		return err
	}

	// Path of the form as an importing application should resolve it,
	// relative to the FDF file.
	data.SetSourceFile(formPath)

	return data.WriteToFile(fdfPath)
}

// printFDF lists the field names and values stored in `fdfPath`.
func printFDF(fdfPath string) error {
	data, err := fdf.LoadFromPath(fdfPath)
	if err != nil {
		return err
	}

	values, err := data.FieldValues()
	if err != nil {
		return err
	}

	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Printf("%s holds %d fields:\n", fdfPath, len(names))
	for _, name := range names {
		value := values[name]
		if str, ok := core.GetString(value); ok {
			fmt.Printf("  %-22s %q\n", name, str.Decoded())
		} else {
			fmt.Printf("  %-22s %s\n", name, value)
		}
	}
	return nil
}

// fillFromFDF fills the blank form in `blankPath` with the values in
// `fdfPath` and writes the editable result to `outputPath`.
func fillFromFDF(blankPath, fdfPath, outputPath string) error {
	data, err := fdf.LoadFromPath(fdfPath)
	if err != nil {
		return err
	}

	pdfReader, f, err := model.NewPdfReaderFromFile(blankPath, nil)
	if err != nil {
		return err
	}
	defer f.Close()

	// Fill the fields and regenerate their appearance streams.
	appearance := annotator.FieldAppearance{OnlyIfMissing: false, RegenerateTextFields: true}
	if err := pdfReader.AcroForm.FillWithAppearance(data, appearance); err != nil {
		return err
	}

	pdfWriter, err := pdfReader.ToWriter(nil)
	if err != nil {
		return err
	}
	return pdfWriter.WriteToFile(outputPath)
}
