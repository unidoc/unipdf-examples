# Drawing on PDF
Drawing in PDF is done through vectorized operands in the content stream.
UniPDF provides functions to do this for common shapes, otherwise custom
objects can always be applied to the content stream directly.

## Examples

- [pdf_draw_shapes.go](pdf_draw_shapes.go) draws multiple shapes in a new PDF file.
- [pdf_draw_lines.go](pdf_draw_lines.go) showcases the capabilities of creator lines.
- [pdf_gradient_transparent_stops.go](pdf_gradient_transparent_stops.go) fades gradients to transparent over text and shapes drawn underneath.
- [pdf_gradient_function_based.go](pdf_gradient_function_based.go) fills shapes with gradients computed by PostScript functions.
- [pdf_tiling_pattern_shapes.go](pdf_tiling_pattern_shapes.go) draws checkerboard, dot and diagonal hatch pattern cells and fills a rectangle, an ellipse, a polygon and a filled curve with them.
- [pdf_tiling_pattern_uncolored.go](pdf_tiling_pattern_uncolored.go) paints one uncolored hatch pattern in several colors with `WithColor`, next to the colored pattern made from the same cell.
- [pdf_tiling_pattern_matrix.go](pdf_tiling_pattern_matrix.go) scales and offsets the grid of a tiling pattern with `SetMatrix`, and shows that a pattern drawn in a moved block follows the block.
