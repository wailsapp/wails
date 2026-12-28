package fluidui

type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}

// NewChart owns a copy of the dataset and renders native GPU chart geometry.
func NewChart(props ChartProps) Element {
	return idNewChart(placeholderID(), props)
}

// idNewChart is NewChart with the ID it is given.
func idNewChart(id string, props ChartProps) Element {
	w := cloneElementWidget(&Widget{ID: id, Kind: ChartKind, Chart: &props.Options})
	w.OnEvent = func(event Event) {
		if event.Type != Change {
			return
		}
		if selection, ok := event.Value.(ChartSelection); ok {
			if props.OnChange != nil {
				props.OnChange(selection)
			}
		} else if props.OnClear != nil {
			props.OnClear()
		}
	}
	return Element{Widget: w}
}
