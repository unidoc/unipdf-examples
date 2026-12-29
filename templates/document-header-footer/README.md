Document settings, contents, header and footer from a template
===============================================================

This example builds a short handbook whose page size, margins, title,
language, table of contents, running header and page-numbered footer are all
set by the template, using the `<document>`, `<toc>`, `<header>` and
`<footer>` tags. The header and footer call the `pageNum`, `totalPages` and
`chapter` page helpers, so the Go code only loads `report.json` and calls
`DrawTemplate`. Each chapter and section starts on a new page, so the running
header always names the chapter the page is in.

<p>
    <img src="templates/res/screenshot.png" alt="document-header-footer-preview" width="100%" />
</p>
