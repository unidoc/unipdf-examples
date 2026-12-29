<grid-row height="42">
    <grid-cell class="cell" align="center">
        <svg width="12">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><circle cx="6" cy="6" r="5" fill="{{.StatusColor}}"/></svg>
        </svg>
    </grid-cell>
    <grid-cell class="cell">
        <paragraph>{{.Name}}</paragraph>
    </grid-cell>
    <grid-cell class="cell" align="center">
        <svg src="path('res/icons/{{.Sensor}}.svg')" height="24"></svg>
    </grid-cell>
    <grid-cell class="cell">
        <paragraph>{{.Reading}}</paragraph>
    </grid-cell>
</grid-row>
