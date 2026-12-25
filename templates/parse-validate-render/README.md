Parse once, validate and render many times
==========================================

This example parses a badge template once with `creator.ParseTemplate` in
strict mode, checks it against each attendee record with
`Creator.ValidateTemplate`, and renders the records that pass into blocks with
`Block.RenderTemplate`. Records that fail are skipped, and their errors, each
located at `badge.tpl:line:column`, are printed and written below the badges.

<p>
    <img src="templates/res/screenshot.png" alt="parse-validate-render-preview" width="100%" />
</p>
