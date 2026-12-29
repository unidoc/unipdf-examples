SVG, grids and shapes from an embedded filesystem
=================================================

This example draws a weather station status page from a template whose font,
logo, SVG icons and row subtemplate are compiled into the binary with
`embed.FS` and read through `TemplateOptions.FS` and
`TemplateOptions.SubtemplatePatterns`. The station table is a `<grid>` with a
header row and a two-column cell, the status dots are inline `<svg>` markup,
the sensor icons are `<svg src="path('...')">` files, and the charts use
`<polygon>`, `<polyline>`, `<curve>` and `<bezier-curve>`. The site map image
is not shipped, so it is drawn as a gray placeholder.

<p>
    <img src="templates/res/screenshot.png" alt="svg-grid-shapes-preview" width="100%" />
</p>
