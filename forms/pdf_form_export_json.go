/*
 * Listing form field values and exporting them as JSON.
 *
 * PdfAcroForm.AllFieldValues returns one entry per terminal field, in
 * document order: the fully qualified name, the field itself and its /V
 * exactly as stored. Text comes back as a PDF text string (often UTF-16BE),
 * check box and radio button states as names, multi-select choice values as
 * arrays, and nil for an empty field. A field without /V takes its parent's.
 *
 * fjson.LoadFromPDFFile builds on the same list and decodes it for JSON: text
 * as plain strings, button states with their allowed options. The JSON is
 * written to a file, loaded back with fjson.LoadFromJSONFile and filled into
 * a blank copy of the form, which stays editable.
 *
 * A multi-select choice value is exported as an empty string and skipped on
 * fill, so it does not survive the JSON round trip. The FDF export in
 * pdf_form_export_fdf.go keeps it.
 *
 * Run as: go run pdf_form_export_json.go
 */

package main

import (
	"fmt"
	"os"

	"github.com/unidoc/unipdf/v5/annotator"
	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/core"
	"github.com/unidoc/unipdf/v5/fjson"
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
	jsonPath := "form_data.json"
	outputPath := "form_refilled_from_json.pdf"

	if err := listFieldValues(filledPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := exportJSON(filledPath, jsonPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := fillFromJSON(blankPath, jsonPath, outputPath); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Filled form written to %s\n", outputPath)
}

// listFieldValues prints the name, field type and raw value of every
// terminal field in `inputPath`.
func listFieldValues(inputPath string) error {
	pdfReader, f, err := model.NewPdfReaderFromFile(inputPath, nil)
	if err != nil {
		return err
	}
	defer f.Close()

	if pdfReader.AcroForm == nil {
		return fmt.Errorf("%s has no form", inputPath)
	}

	for _, fv := range pdfReader.AcroForm.AllFieldValues() {
		var kind string
		switch fv.Field.GetContext().(type) {
		case *model.PdfFieldText:
			kind = "text"
		case *model.PdfFieldButton:
			kind = "button"
		case *model.PdfFieldChoice:
			kind = "choice"
		case *model.PdfFieldSignature:
			kind = "signature"
		}

		switch v := fv.Value.(type) {
		case nil:
			fmt.Printf("%-22s %-7s (no value)\n", fv.Name, kind)
		case *core.PdfObjectString:
			fmt.Printf("%-22s %-7s string %q\n", fv.Name, kind, v.Decoded())
		case *core.PdfObjectName:
			fmt.Printf("%-22s %-7s name   /%s\n", fv.Name, kind, *v)
		default:
			fmt.Printf("%-22s %-7s %T %s\n", fv.Name, kind, v, v)
		}
	}
	return nil
}

// exportJSON writes the field values of `inputPath` to `jsonPath`.
func exportJSON(inputPath, jsonPath string) error {
	data, err := fjson.LoadFromPDFFile(inputPath)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("%s has no form", inputPath)
	}

	text, err := data.JSON()
	if err != nil {
		return err
	}
	return os.WriteFile(jsonPath, []byte(text), 0644)
}

// fillFromJSON fills the blank form in `blankPath` with the values in
// `jsonPath` and writes the editable result to `outputPath`.
func fillFromJSON(blankPath, jsonPath, outputPath string) error {
	data, err := fjson.LoadFromJSONFile(jsonPath)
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
