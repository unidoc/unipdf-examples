Parse once, validate and render many times
==========================================

This example parses a badge template once with `creator.ParseTemplate` in
strict mode, checks it against each attendee record with
`Block.ValidateTemplate`, and renders the records that pass into blocks with
`Block.RenderTemplate`. The check and the render use the same receiver type,
because a creator accepts tags such as `<page-break>` that a block rejects. Records that fail are skipped, and their errors, each
located at `badge.tpl:line:column`, are printed and written below the badges.

<p>
    <img src="templates/res/screenshot.png" alt="parse-validate-render-preview" width="100%" />
</p>
