<document page-size="A5" margin="70 45 60 45" title="{{.Title}}" lang="en-US" font="helvetica" font-size="10" line-height="1.2" color="#333333">

<toc heading="Contents" heading-font="helvetica-bold" heading-font-size="16" heading-color="#1f4e79" font-size="10" separator="." level-offset="12" line-margin="0 0 4 0" show-links="true"/>

<header font-size="8" color="#7f7f7f">
    <division margin="30 45 0 45">
        <paragraph>{{.Title}}{{with chapter}} / {{.Number}}. {{.Title}}{{end}}</paragraph>
        <line x1="45" y1="48" x2="375" y2="48" thickness="0.5" color="#bfbfbf"></line>
    </division>
</header>

<footer font-size="8" color="#7f7f7f">
    <division margin="25 45 0 45">
        <paragraph text-align="right">Page {{pageNum}} of {{totalPages}}</paragraph>
    </division>
</footer>

{{range $i, $chapter := .Chapters}}
{{if $i}}<page-break></page-break>{{end}}
<chapter margin="0 0 12 0">
    <chapter-heading font="helvetica-bold" font-size="16" color="#1f4e79" margin="0 0 10 0">{{.Title}}</chapter-heading>
    {{range .Paragraphs}}
    <paragraph text-align="justify" margin="0 0 8 0">{{.}}</paragraph>
    {{end}}
    {{range .Sections}}
    <page-break></page-break>
    <chapter>
        <chapter-heading font="helvetica-bold" font-size="12" color="#2e75b6" margin="0 0 6 0">{{.Title}}</chapter-heading>
        {{range .Paragraphs}}
        <paragraph text-align="justify" margin="0 0 8 0">{{.}}</paragraph>
        {{end}}
    </chapter>
    {{end}}
</chapter>
{{end}}

</document>
