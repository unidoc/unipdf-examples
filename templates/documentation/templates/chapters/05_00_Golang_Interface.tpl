<chapter margin="10 0">
    {{template "chapter-title" dict "Text" "Golang Interface"}}

    <paragraph margin="10 0 5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk font="helvetica-bold" color="text">Templates </text-chunk>
        <text-chunk color="text">can be rendered using the </text-chunk>
        <text-chunk color="secondary">DrawTemplate </text-chunk>
        <text-chunk color="text">method of the </text-chunk>
        <text-chunk font="helvetica-bold" color="text">creator </text-chunk>
        <text-chunk color="text">package, which invokes the internal template processor. The processing of templates is done in two phases. First, templates are executed as </text-chunk>
        <text-chunk link="url('https://pkg.go.dev/text/template#Template')">text/template#Template </text-chunk>
        <text-chunk color="text">instances. This allows injecting data and executing actions. The second processing phase takes the output of the first one, parses and translates it into </text-chunk>
        <text-chunk font="helvetica-bold" color="text">components</text-chunk>
        <text-chunk color="text">.</text-chunk>
    </paragraph>

    <division enable-page-wrap="false">
        {{$codeBlock :=
`func (c *Creator) DrawTemplate(r io.Reader, data interface{}, options *TemplateOptions) error`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <paragraph margin="0 0 5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The method renders the template specified through the specified reader </text-chunk>
        <text-chunk color="secondary">r</text-chunk>
        <text-chunk color="text">, using the provided </text-chunk>
        <text-chunk color="secondary">options</text-chunk>
        <text-chunk color="text">. The passed in </text-chunk>
        <text-chunk color="secondary">data </text-chunk>
        <text-chunk color="text">is available in the rendered template.</text-chunk>
    </paragraph>

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">Resources like </text-chunk>
        <text-chunk font="helvetica-bold" color="text">fonts</text-chunk>
        <text-chunk color="text">, </text-chunk>
        <text-chunk font="helvetica-bold" color="text">images</text-chunk>
        <text-chunk color="text">, </text-chunk>
        <text-chunk font="helvetica-bold" color="text">colors</text-chunk>
        <text-chunk color="text"> and </text-chunk>
        <text-chunk font="helvetica-bold" color="text">charts </text-chunk>
        <text-chunk color="text">can be shared with the templates through the resource maps in the </text-chunk>
        <text-chunk font="helvetica-bold" color="text">template options</text-chunk>
        <text-chunk color="text">. In addition, </text-chunk>
        <text-chunk font="helvetica-bold" color="text">Go functions </text-chunk>
        <text-chunk color="text">can be made available to templates through the </text-chunk>
        <text-chunk font="helvetica-bold" color="text">helper function map</text-chunk>
        <text-chunk color="text">. The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">subtemplates map </text-chunk>
        <text-chunk color="text">is used to provide additional templates which are automatically available to be accessed both from within the main template and from one another. All the resources added to the maps in the template options can be accessed in templates by their assigned name (map key).</text-chunk>
    </paragraph>

    <division enable-page-wrap="false">
        {{$codeBlock :=
`type TemplateOptions struct {
    FontMap  map[string]*model.PdfFont
    ImageMap map[string]*model.Image
    ColorMap map[string]Color
    ChartMap map[string]render.ChartRenderable

    HelperFuncMap  template.FuncMap
    SubtemplateMap map[string]io.Reader
}`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <!-- Font map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Font map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">font map </text-chunk>
        <text-chunk color="text">is used to pass fonts to templates. The fonts are accessed in templates using their assigned map key.</text-chunk>
    </paragraph>

    <division>
        {{$codeBlock :=
`<paragraph>
    <text-chunk color="#4dd0e1" font-size="12"
        font="deja-vu-sans-mono">Sample text</text-chunk>
</paragraph>`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "Code" $codeBlock}}

        {{$codeBlock :=
`// Load DejaVuSansMono font.
dejaVuSansMono, err := model.NewPdfFontFromTTFFile("templates/res/fonts/DejaVuSansMono.ttf")
if err != nil {
    log.Fatal(err)
}

// Create template options.
tplOpts := &creator.TemplateOptions{
    FontMap: map[string]*model.PdfFont{
        "deja-vu-sans-mono": dejaVuSansMono,
    },
}

// Draw template.
c := creator.New()
if err := c.DrawTemplate(tpl, nil, tplOpts); err != nil {
    log.Fatal(err)
}
`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <!-- Image map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Image map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">image map </text-chunk>
        <text-chunk color="text">is used to pass images to templates. The images are accessed in templates using their assigned map key.</text-chunk>
    </paragraph>

    <division>
        {{$codeBlock :=
`<image src="sample"
    width="128" height="72" align="center"></image>`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "Code" $codeBlock}}

        {{$codeBlock :=
`// Load sample image.
f, err := os.Open("templates/res/images/sample-image-2.jpg")
if err != nil {
    log.Fatal(err)
}
defer f.Close()

img, err := model.ImageHandling.Read(f)
if err != nil {
    log.Fatal(err)
}

// Create template options.
tplOpts := &creator.TemplateOptions{
    ImageMap: map[string]*model.Image{
        "sample": img,
    },
}

// Draw template.
c := creator.New()
if err := c.DrawTemplate(tpl, nil, tplOpts); err != nil {
    log.Fatal(err)
}`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <!-- Color map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Color map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">color map </text-chunk>
        <text-chunk color="text">is used to pass colors to templates. The colors are accessed in templates using their assigned map key.</text-chunk>
    </paragraph>

    <division>
        {{$codeBlock :=
`<rectangle width="6" height="1.5" position="relative"
    fit-mode="fill-width" border-width="3"
    border-color="secondary" fill-color="primary"></rectangle>`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "Code" $codeBlock}}

        {{$codeBlock :=
`// Create template options.
tplOpts := &creator.TemplateOptions{
    ColorMap: map[string]creator.Color{
        "primary":   creator.ColorRGBFromHex("#0772cd"),
        "secondary": creator.ColorRGBFromHex("#f00c27"),
    },
}

// Draw template.
c := creator.New()
if err := c.DrawTemplate(tpl, nil, tplOpts); err != nil {
    log.Fatal(err)
}`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <!-- Chart map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Chart map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">chart map </text-chunk>
        <text-chunk color="text">is used to pass charts to templates. The charts are accessed in templates using their assigned map key.</text-chunk>
    </paragraph>

    <division>
        {{createLineChart "sample-chart" 50 0.0 100.0}}
        {{$codeBlock :=
`<chart src="sample-chart" height="150"></chart>`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "Code" $codeBlock}}

        {{$codeBlock :=
`// Create sample chart.
mainSeries := dataset.ContinuousSeries{
    XValues: sequence.Wrapper{Sequence: sequence.NewLinearSequence().WithStart(1.0).WithEnd(float64(50)).WithStep(1)}.Values(),
    YValues: sequence.Wrapper{Sequence: sequence.NewRandomSequence().WithLen(50).WithMin(0).WithMax(100)}.Values(),
    Style: render.Style{
        FillColor: color.RGBA{R: 38, G: 198, B: 218},
    },
}

linRegSeries := &dataset.LinearRegressionSeries{
    InnerSeries: mainSeries,
    Style: render.Style{
        StrokeColor: color.RGBA{R: 255, G: 167, B: 38},
    },
}

sampleChart := &unichart.Chart{
    Series: []dataset.Series{
        mainSeries,
        linRegSeries,
    },
}

// Create template options.
tplOpts := &creator.TemplateOptions{
    ChartMap: map[string]render.ChartRenderable{
        "sample-chart": sampleChart,
    },
}

// Draw template.
c := creator.New()
if err := c.DrawTemplate(tpl, nil, tplOpts); err != nil {
    log.Fatal(err)
}`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <!-- Helper function map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Helper function map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">helper function map </text-chunk>
        <text-chunk color="text">is used to pass functions to templates. The functions are accessed in templates using their assigned map key.</text-chunk>
    </paragraph>

    <division>
        {{$codeBlock :=
`<paragraph>
    <text-chunk font="helvetica-bold" font-size="12"
        color="#1b5e20">%s</text-chunk>
</paragraph>`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "Code" (printf $codeBlock `{{strToUpper "sample text"}}`) "Result" (printf $codeBlock (strToUpper "sample text"))}}

        {{$codeBlock :=
`// Create template options.
tplOpts := &creator.TemplateOptions{
    HelperFuncMap: template.FuncMap{
        "strToUpper": strings.ToUpper,
    },
}

// Draw template.
c := creator.New()
if err := c.DrawTemplate(tpl, nil, tplOpts); err != nil {
    log.Fatal(err)
}`
        }}
        {{template "code-block" dict "Margin" "0 0 5 0" "HideResult" true "CodeLabel" "GO" "Code" $codeBlock}}
    </division>

    <paragraph margin="5 0" line-height="1.1">
        <text-chunk color="text">For more information, please see </text-chunk>
        <text-chunk link="url('https://pkg.go.dev/text/template#FuncMap')">text/template#FuncMap</text-chunk>
        <text-chunk color="text">.</text-chunk>
    </paragraph>

    <!-- Built-in helpers -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Built-in helpers"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">Every template can call the helpers below without adding them to the </text-chunk>
        <text-chunk font="helvetica-bold" color="text">helper function map</text-chunk>
        <text-chunk color="text">. Arithmetic helpers take their operands in expression order. Formatting, string and data helpers take the value they act on last, so it can be piped in, as in </text-chunk>
        <text-chunk color="secondary">{{`{{.total | formatNumber 2}}`}}</text-chunk>
        <text-chunk color="text">. Numeric arguments can be any Go integer or float type or a numeric string. Time arguments can be a time.Time or a string in RFC 3339 or 2006-01-02 form, optionally followed by a 15:04:05 time. A bad argument makes template execution fail with an error that names the template line. The output of every action is XML-escaped, so values with characters such as &amp; or &lt; can be printed as they are. The </text-chunk>
        <text-chunk color="secondary">raw</text-chunk>
        <text-chunk color="text"> helper writes its argument without escaping, for values that already hold template markup. A helper function map entry with the name of a built-in helper replaces it, except raw.</text-chunk>
    </paragraph>

    <table columns="3" column-widths="0.2 0.55 0.25" margin="0 0 5 0">
        {{template "helper-row" dict "Header" true "Name" "Helper" "Example" "Example" "Output" "Output"}}
        {{template "helper-row" dict "Name" "add" "Example" `{{add 2 3}}` "Output" (add 2 3)}}
        {{template "helper-row" dict "Name" "sub" "Example" `{{sub 10 3}}` "Output" (sub 10 3)}}
        {{template "helper-row" dict "Name" "mul" "Example" `{{mul 4 2.5}}` "Output" (mul 4 2.5)}}
        {{template "helper-row" dict "Name" "div" "Example" `{{div 7 2}}` "Output" (div 7 2)}}
        {{template "helper-row" dict "Name" "mod" "Example" `{{mod 7 3}}` "Output" (mod 7 3)}}
        {{template "helper-row" dict "Name" "round" "Example" `{{round 2 3.14159}}` "Output" (round 2 3.14159)}}
        {{template "helper-row" dict "Name" "floor" "Example" `{{floor 2.7}}` "Output" (floor 2.7)}}
        {{template "helper-row" dict "Name" "ceil" "Example" `{{ceil 2.1}}` "Output" (ceil 2.1)}}
        {{template "helper-row" dict "Name" "formatNumber" "Example" `{{formatNumber 2 1234567.891}}` "Output" (formatNumber 2 1234567.891)}}
        {{template "helper-row" dict "Name" "formatNumber" "Example" `{{formatNumber 2 "." "," 1234.5}}` "Output" (formatNumber 2 "." "," 1234.5)}}
        {{template "helper-row" dict "Name" "formatCurrency" "Example" `{{formatCurrency "$" 2 -1234.5}}` "Output" (formatCurrency "$" 2 -1234.5)}}
        {{template "helper-row" dict "Name" "formatPercent" "Example" `{{formatPercent 1 0.256}}` "Output" (formatPercent 1 0.256)}}
        {{template "helper-row" dict "Name" "now" "Example" `{{now | formatTime "2006-01-02"}}` "Output" (now | formatTime "2006-01-02")}}
        {{template "helper-row" dict "Name" "formatTime" "Example" `{{formatTime "Jan 2, 2006" "2024-03-15"}}` "Output" (formatTime "Jan 2, 2006" "2024-03-15")}}
        {{template "helper-row" dict "Name" "parseTime" "Example" `{{parseTime "02/01/2006" "15/03/2024" | formatTime "2006-01-02"}}` "Output" (parseTime "02/01/2006" "15/03/2024" | formatTime "2006-01-02")}}
        {{template "helper-row" dict "Name" "addDate" "Example" `{{addDate 0 1 0 "2024-01-15" | formatTime "2006-01-02"}}` "Output" (addDate 0 1 0 "2024-01-15" | formatTime "2006-01-02")}}
        {{template "helper-row" dict "Name" "upper" "Example" `{{upper "abc"}}` "Output" (upper "abc")}}
        {{template "helper-row" dict "Name" "lower" "Example" `{{lower "ABC"}}` "Output" (lower "ABC")}}
        {{template "helper-row" dict "Name" "trim" "Example" `{{trim " abc "}}` "Output" (trim " abc ")}}
        {{template "helper-row" dict "Name" "title" "Example" `{{title "hello world"}}` "Output" (title "hello world")}}
        {{template "helper-row" dict "Name" "repeat" "Example" `{{repeat 3 "ab"}}` "Output" (repeat 3 "ab")}}
        {{template "helper-row" dict "Name" "replace" "Example" `{{replace "-" "/" "2024-03-15"}}` "Output" (replace "-" "/" "2024-03-15")}}
        {{template "helper-row" dict "Name" "join" "Example" `{{join ", " (array "a" "b")}}` "Output" (join ", " (array "a" "b"))}}
        {{template "helper-row" dict "Name" "split" "Example" `{{split "," "a,b,c"}}` "Output" (split "," "a,b,c")}}
        {{template "helper-row" dict "Name" "truncate" "Example" `{{truncate 5 "Hello world"}}` "Output" (truncate 5 "Hello world")}}
        {{template "helper-row" dict "Name" "default" "Example" `{{default "n/a" ""}}` "Output" (default "n/a" "")}}
        {{template "helper-row" dict "Name" "hasKey" "Example" `{{hasKey "a" (dict "a" 1)}}` "Output" (hasKey "a" (dict "a" 1))}}
        {{template "helper-row" dict "Name" "contains" "Example" `{{contains 2 (array 1 2 3)}}` "Output" (contains 2 (array 1 2 3))}}
        {{template "helper-row" dict "Name" "first" "Example" `{{first (array "a" "b")}}` "Output" (first (array "a" "b"))}}
        {{template "helper-row" dict "Name" "last" "Example" `{{last (array "a" "b")}}` "Output" (last (array "a" "b"))}}
        {{template "helper-row" dict "Name" "isEven" "Example" `{{isEven 4}}` "Output" (isEven 4)}}
        {{template "helper-row" dict "Name" "isOdd" "Example" `{{isOdd 4}}` "Output" (isOdd 4)}}
        {{template "helper-row" dict "Name" "ternary" "Example" `{{ternary "yes" "no" true}}` "Output" (ternary "yes" "no" true)}}
        {{template "helper-row" dict "Name" "dict" "Example" `{{(dict "a" 1).a}}` "Output" ((dict "a" 1).a)}}
        {{template "helper-row" dict "Name" "array" "Example" `{{index (array "x" "y") 1}}` "Output" (index (array "x" "y") 1)}}
        {{template "helper-row" dict "Name" "extendDict" "Example" `{{(extendDict (dict "a" 1) "b" 2).b}}` "Output" ((extendDict (dict "a" 1) "b" 2).b)}}
        {{template "helper-row" dict "Name" "makeSeq" "Example" `{{makeSeq 1 2 7}}` "Output" (makeSeq 1 2 7)}}
    </table>

    <!-- Subtemplate map -->
    {{template "paragraph" dict "Margin" "10 0 0 0" "Font" "helvetica-bold" "Text" "Subtemplate map"}}

    <paragraph margin="5 0" line-height="1.1" enable-word-wrap="true">
        <text-chunk color="text">The </text-chunk>
        <text-chunk font="helvetica-bold" color="text">subtemplate map </text-chunk>
        <text-chunk color="text">is used to include additional templates to the processing pipeline. The added </text-chunk>
        <text-chunk font="helvetica-bold" color="text">subtemplates </text-chunk>
        <text-chunk color="text">can be accessed both by the main template and by the other subtemplates using their assigned map key. Subtemplates defined inside the provided subtemplates are accessible without including their parent templates. All the resources available to the main template are also available to the subtemplates.{{.newline}}{{.newline}}Subtemplates are useful both for splitting long content into more manageable pieces and for defining reusable chunks of content. For example, this documentation is split into chapters using subtemplates.</text-chunk>
    </paragraph>

    <paragraph margin="5 0" line-height="1.1">
        <text-chunk color="text">For more information, please see the </text-chunk>
        <text-chunk font="helvetica-bold" color="text">text/template </text-chunk>
        <text-chunk color="text">package documentation regarding </text-chunk>
        <text-chunk link="url('https://pkg.go.dev/text/template#Associated_templates')">associated and nested templates</text-chunk>
        <text-chunk color="text">.</text-chunk>
    </paragraph>
</chapter>
