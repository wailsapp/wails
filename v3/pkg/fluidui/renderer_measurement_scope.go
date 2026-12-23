package fluidui

import "sync"

type widgetMeasurement struct {
	renderer           *Renderer
	widget             *Widget
	width, height      float64
	fontScope, measure func()
}

var widgetMeasurements = sync.Pool{New: func() any {
	m := new(widgetMeasurement)
	m.fontScope, m.measure = m.withDirection, m.measureWidget
	return m
}}

func (m *widgetMeasurement) withDirection() {
	m.renderer.WithTextDirection(widgetDirection(m.widget), m.measure)
}

func (m *widgetMeasurement) measureWidget() {
	m.width, m.height = m.renderer.measureWidget(m.widget)
}

func releaseWidgetMeasurement(m *widgetMeasurement) {
	m.renderer, m.widget = nil, nil
	m.width, m.height = 0, 0
	widgetMeasurements.Put(m)
}

// The exact backend promised not to retain either pre-bound scope callback.
func (r *Renderer) measureWidgetSynchronous(w *Widget) (float64, float64) {
	m := widgetMeasurements.Get().(*widgetMeasurement)
	m.renderer, m.widget = r, w
	defer releaseWidgetMeasurement(m)
	r.WithFontFamily(widgetFontFamily(w), m.fontScope)
	return m.width, m.height
}
