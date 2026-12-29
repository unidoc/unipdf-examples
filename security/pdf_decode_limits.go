/*
 * Processing untrusted PDFs under decode limits.
 *
 * A compressed stream can inflate to far more bytes than the file holds: a
 * few kilobytes of Flate data can expand to gigabytes. UniPDF bounds how much
 * it decodes so that such a file fails with an error instead of exhausting
 * memory. Three limits apply, set per reader in model.ReaderOpts:
 *
 *   MaxDecodedStreamSize  bytes one stream, or one filter stage, may decode to
 *                         (default 256 MiB).
 *   MaxDecodedPageSize    bytes one page may decode to together while its
 *                         content is read, rendered or extracted (default 1 GiB,
 *                         cannot be turned off). Form XObject content does not
 *                         count toward it.
 *   MaxDecodedTotalSize   bytes all decodes of the reader may produce together
 *                         (off by default).
 *
 * A page that draws many form XObjects is bounded only per stream unless the
 * total limit is set, so set MaxDecodedTotalSize as well for untrusted input.
 *
 * core.SetDefaultMaxDecodedStreamSize and core.SetDefaultMaxDecodedPageSize
 * change the defaults for the whole process. Every trip returns an error that
 * matches core.ErrDecodedSizeLimitExceeded with errors.Is.
 *
 * The example builds a one-page PDF in memory whose two content streams each
 * inflate from a few kilobytes to 3 MiB. It opens it once with limits that fit,
 * extracting the text and rendering the page to decode_limits.png, then once
 * with a per-stream, a per-page and a per-reader limit that the page trips.
 * Here the trips happen in extractor.New, which reads the page's content
 * streams. Rendering returns the same error when it goes over a limit.
 *
 * Run as: go run pdf_decode_limits.go
 */

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/unidoc/unipdf/v5/common/license"
	"github.com/unidoc/unipdf/v5/core"
	"github.com/unidoc/unipdf/v5/extractor"
	"github.com/unidoc/unipdf/v5/model"
	"github.com/unidoc/unipdf/v5/render"
)

func init() {
	// Make sure to load your metered License API key prior to using the library.
	// If you need a key, you can sign up and create a free one at https://cloud.unidoc.io
	err := license.SetMeteredKey(os.Getenv(`UNIDOC_LICENSE_API_KEY`))
	if err != nil {
		panic(err)
	}
}

const mib = 1 << 20

func main() {
	// Process-wide defaults, used by any reader that leaves its own limits at 0.
	core.SetDefaultMaxDecodedStreamSize(64 * mib)
	core.SetDefaultMaxDecodedPageSize(256 * mib)

	input, err := buildInflatingPdf()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Input PDF: %d bytes, page content decodes to 6 MiB\n", len(input))

	// A limit left at 0 uses the process default, or for the total, no limit.
	cases := []struct {
		name string
		opts model.ReaderOpts
	}{
		{"fits", model.ReaderOpts{MaxDecodedStreamSize: 4 * mib, MaxDecodedPageSize: 8 * mib, MaxDecodedTotalSize: 16 * mib}},
		{"stream limit", model.ReaderOpts{MaxDecodedStreamSize: 1 * mib}},
		{"page limit", model.ReaderOpts{MaxDecodedStreamSize: 4 * mib, MaxDecodedPageSize: 5 * mib}},
		{"total limit", model.ReaderOpts{MaxDecodedStreamSize: 4 * mib, MaxDecodedTotalSize: 5 * mib}},
	}
	for _, tc := range cases {
		fmt.Printf("\n%s: stream %d, page %d, total %d\n", tc.name,
			tc.opts.MaxDecodedStreamSize, tc.opts.MaxDecodedPageSize, tc.opts.MaxDecodedTotalSize)
		err := processUntrusted(input, tc.opts)
		switch {
		case err == nil:
			fmt.Println("  processed")
		case errors.Is(err, core.ErrDecodedSizeLimitExceeded) && tc.name != "fits":
			// The file asked for more decoding than this service allows.
			fmt.Printf("  rejected, decode limit: %v\n", err)
		default:
			fmt.Printf("  failed: %v\n", err)
			os.Exit(1)
		}
	}
}

// buildInflatingPdf returns a one-page PDF with two Flate content streams that
// each decode to 3 MiB, mostly spaces after a short text operator.
func buildInflatingPdf() ([]byte, error) {
	font, err := model.NewStandard14Font(model.HelveticaName)
	if err != nil {
		return nil, err
	}
	page := model.NewPdfPage()
	page.MediaBox = &model.PdfRectangle{Urx: 612, Ury: 792}
	page.Resources.SetFontByName("F1", font.ToPdfObject())

	padding := strings.Repeat(" ", 3*mib)
	contents := []string{
		"BT /F1 24 Tf 72 700 Td (Decode limits) Tj ET" + padding,
		"BT /F1 14 Tf 72 660 Td (This page decodes to 6 MiB.) Tj ET" + padding,
	}
	if err := page.SetContentStreams(contents, core.NewFlateEncoder()); err != nil {
		return nil, err
	}

	w := model.NewPdfWriter()
	if err := w.AddPage(page); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := w.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// processUntrusted opens the PDF with opts, extracts the text of each page and
// renders it to decode_limits.png.
func processUntrusted(data []byte, opts model.ReaderOpts) error {
	opts.LazyLoad = true
	reader, err := model.NewPdfReaderWithOpts(bytes.NewReader(data), &opts)
	if err != nil {
		return err
	}
	numPages, err := reader.GetNumPages()
	if err != nil {
		return err
	}
	for i := 1; i <= numPages; i++ {
		page, err := reader.GetPage(i)
		if err != nil {
			return fmt.Errorf("page %d: %w", i, err)
		}

		ex, err := extractor.New(page)
		if err != nil {
			return fmt.Errorf("page %d content: %w", i, err)
		}
		text, err := ex.ExtractText()
		if err != nil {
			return fmt.Errorf("page %d text: %w", i, err)
		}
		fmt.Printf("  page %d text: %q\n", i, strings.Join(strings.Fields(text), " "))

		device := render.NewImageDevice()
		if err := device.RenderToPath(page, "decode_limits.png"); err != nil {
			return fmt.Errorf("page %d render: %w", i, err)
		}
		fmt.Printf("  page %d rendered to decode_limits.png\n", i)
	}
	return nil
}
