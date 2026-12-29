<style>
    <class name="head" background-color="#1f4e79" color="#ffffff" border-style="single" border-width="0.5" border-color="#1f4e79" vertical-align="middle" indent="6"></class>
    <class name="cell" border-style="single" border-width="0.5" border-color="#d5d8dc" vertical-align="middle" indent="6"></class>
    <class name="caption" font="path('res/Roboto-Regular.ttf')" font-size="9" color="#7f8c8d"></class>
</style>

<image src="path('res/unidoc-logo.png')" scale-to-width="100" x="462" y="50"></image>
<paragraph font="path('res/Roboto-Regular.ttf')" font-size="20" color="#1f4e79">Weather station network</paragraph>
<paragraph class="caption" margin="2 0 16 0">Status on {{.Date}}</paragraph>

<grid columns="4" column-widths="0.08 0.42 0.14 0.36" font="path('res/Roboto-Regular.ttf')" font-size="10" color="#333333">
    <grid-row section="header" height="24">
        <grid-cell class="head" colspan="2"><paragraph>Station</paragraph></grid-cell>
        <grid-cell class="head" align="center"><paragraph>Sensor</paragraph></grid-cell>
        <grid-cell class="head"><paragraph>Last reading</paragraph></grid-cell>
    </grid-row>
    {{range .Stations}}
    {{template "station-row.tpl" .}}
    {{end}}
</grid>

<paragraph font="path('res/Roboto-Regular.ttf')" font-size="12" color="#1f4e79" x="50" y="455">Rainfall at Harbor Point, last 7 days (mm)</paragraph>

<polygon points="{{.RainArea}}" fill-color="#aed6f1" fill-opacity="0.6" border-width="0"></polygon>
<polyline points="{{.RainLine}}" color="#2e86c1" thickness="2"></polyline>
<polyline points="60 480 60 600 300 600" color="#7f8c8d" thickness="0.75"></polyline>
<curve x1="318" y1="498" cx="300" cy="470" x2="{{.PeakX}}" y2="{{.PeakY}}" color="#c0392b" thickness="1"></curve>
<paragraph class="caption" x="320" y="494" width="100">Peak: {{.PeakLabel}}</paragraph>

<paragraph font="path('res/Roboto-Regular.ttf')" font-size="12" color="#1f4e79" x="50" y="640">Elevation from Harbor Point to Ridge Top</paragraph>
<bezier-curve points="50 740, 150 740, 180 700, 260 690, 340 680, 380 650, 450 660, 520 670, 540 720, 562 740" fill-color="#d5f5e3" border-color="#1e8449" border-width="1.5"></bezier-curve>

<image src="path('res/site-map.png')" width="130" height="110" x="432" y="480"></image>
<paragraph class="caption" x="432" y="594" width="130">Site map: res/site-map.png is not shipped, so a gray placeholder is drawn.</paragraph>
