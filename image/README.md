# PDF Images

UniPDF allows you to add, extract, list images in your PDF documents. Having the ability to play around with images allows for the creation of attractive PDF reports.

When an image is loaded from a file, its original encoded bytes and any embedded ICC color profile are retained. Embedding a JPEG with the default DCT encoder passes the original bytes through unchanged instead of decoding and re-encoding them, and a source ICC profile is attached to the embedded image as an `ICCBased` colorspace. Both apply automatically; the retained data is discarded by operations that mutate pixels.

## Examples

- [pdf_add_image_to_page.go](pdf_add_image_to_page.go) explains how to add an image in a PDF document
- [pdf_images_to_pdf.go](pdf_images_to_pdf.go) explains how to add multiple images in a PDF document, one image per page. 
- [pdf_image_masks.go](pdf_image_masks.go) explains how to mask an image with `SetSoftMask`, `SetStencilMask` and `SetColorKeyMask`, and how `OptimizeAlphaMask` stores a binary alpha channel as a 1-bit stencil. Each image is drawn over a checkerboard so the transparent areas show.
- [pdf_list_images.go](pdf_list_images.go) explains how to list images in a PDF file. Passes through each page, goes through the content stream and finds instances of both. XObject Images and inline images. Also handles images referred within XObject Form content streams.
- Image extraction example can be found in [../extract](extract) example subfolder.
