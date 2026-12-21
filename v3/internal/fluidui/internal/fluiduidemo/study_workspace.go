package fluiduidemo

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type studyStock struct {
	symbol, name, sector string
	price, change        float64
	row                  *fluidui.Widget
}

type stockStudy struct {
	d                                                       *Demo
	stocks                                                  []*studyStock
	selected                                                *studyStock
	query, filter, period                                   string
	title, name, price, change, sector, chart, order, count *fluidui.Widget
	statistics, ranges, rangeBars                           []*fluidui.Widget
}

func newStockStudy(d *Demo) *stockStudy {
	return &stockStudy{d: d, filter: "all", period: "day", stocks: []*studyStock{
		{symbol: "ORBX", name: "Orbex Freight", sector: "Industrials", price: 46.64, change: -3.24},
		{symbol: "KLPW", name: "Kelpwise Foods", sector: "Consumer staples", price: 20.22, change: -5.29},
		{symbol: "VLTG", name: "Voltgrid Energy", sector: "Energy", price: 107.68, change: -4.37},
		{symbol: "LUMO", name: "Lumora Optics", sector: "Technology", price: 243.42, change: 2.97},
		{symbol: "BRXH", name: "Brixhill Homes", sector: "Industrials", price: 66.82, change: -1.59},
		{symbol: "QBFG", name: "Qubit Forge", sector: "Technology", price: 15.62, change: -15.20},
		{symbol: "FRNH", name: "Fernhollow Pharma", sector: "Healthcare", price: 89.21, change: -2.02},
		{symbol: "HLRB", name: "Halo Robotics", sector: "Technology", price: 170.67, change: 10.25},
		{symbol: "MNTP", name: "Mintpath Payments", sector: "Financials", price: 70.43, change: -3.72},
		{symbol: "CRGM", name: "Cragmoor Mining", sector: "Materials", price: 32.86, change: -2.20},
		{symbol: "TDWS", name: "Tidewell Shipping", sector: "Industrials", price: 27.05, change: .56},
		{symbol: "NVSM", name: "Novasem Devices", sector: "Technology", price: 418.78, change: 1.57},
	}}
}

func (s *stockStudy) workspace() fluidui.Element {
	count := studioText("study-stock-count", "12 instruments", 11, 500, true)
	s.count = count.Widget
	filter := fluidui.NewTabs(fluidui.TabsProps{Value: "all", Items: []fluidui.TabItem{{Value: "all", Text: "All"}, {Value: "gainers", Text: "Gainers"}, {Value: "losers", Text: "Losers"}}, OnChange: func(v string) { s.filter = v; s.filterStocks() }}).ID("study-stock-filter").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	search := fluidui.Input().ID("study-stock-search").Placeholder("Find a symbol or company…").OnChange(func(q string) { s.query = q; s.filterStocks() })
	searchLabel := "Find a symbol or company"
	search.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &searchLabel}
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 0}).ID("study-stock-rows")
	for i, stock := range s.stocks {
		list.Children = append(list.Children, s.stockRow(stock, i))
	}
	watchlist := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(354), MinWidth: fluidui.Px(260), Grow: 1, Gap: 0},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(16), Gap: 10},
			fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter}, studioText("study-watchlist-title", "Watchlist", 13, 600, false), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("study-count-gap"), count).ID("study-watchlist-title-row"), search, filter).ID("study-watchlist-heading"), list).ID("study-watchlist")
	watchlist.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		studyFlatSurface(r, b)
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 1, H: b.H}, 0, r.Theme.Border)
	}
	detail := s.detail()
	body := fluidui.NewFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Wrap: fluidui.Wrap, Gap: 0, AlignItems: fluidui.AlignStretch}, watchlist, detail).ID("study-stock-panes")
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, body).ID("study-workspace-scroll").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(0)})
}

func (s *stockStudy) stockRow(stock *studyStock, index int) fluidui.Element {
	e := fluidui.Button(stock.symbol).ID("study-stock-" + stock.symbol).OnClick(func() { s.selectStock(stock) }).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(58), NoShrink: true})
	stock.row = e.Widget
	label := stock.symbol + ", " + stock.name
	e.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	e.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b, t := w.Bounds, r.Theme
		if s.selected == stock {
			r.Fill(b, 0, t.Accent)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y + 10, W: 3, H: b.H - 20}, 1.5, t.Primary)
		} else if state.Hovered {
			r.Fill(b, 0, t.Secondary)
		}
		if state.Focused {
			r.Border(b.Inset(1), 3, 1, t.Ring)
		}
		r.Fill(fluidui.Rect{X: b.X + 16, Y: b.Y + b.H - 1, W: b.W - 32, H: 1}, 0, t.Border)
		r.Text(fluidui.Rect{X: b.X + 16, Y: b.Y + 8, W: b.W - 120, H: 21}, stock.symbol, 13, 600, t.Foreground, false)
		r.Text(fluidui.Rect{X: b.X + 16, Y: b.Y + 29, W: b.W - 130, H: 19}, stock.name, 11, 400, t.MutedForeground, false)
		ink := studyMarketInk(t, stock.change)
		r.Text(fluidui.Rect{X: b.X + b.W - 74, Y: b.Y + 8, W: 64, H: 21}, fmt.Sprintf("%.2f", stock.price), 13, 600, t.Foreground, false)
		r.Text(fluidui.Rect{X: b.X + b.W - 74, Y: b.Y + 29, W: 64, H: 19}, fmt.Sprintf("%+.2f%%", stock.change), 11, 500, ink, false)
		if b.W >= 330 {
			studySpark(r, fluidui.Rect{X: b.X + b.W - 162, Y: b.Y + 18, W: 72, H: 24}, index, stock.change, ink)
		}
		return true
	}
	return e
}

func studyMarketInk(t fluidui.Theme, change float64) color.NRGBA {
	if change < 0 {
		return t.Destructive
	}
	return t.Chart[1]
}

func studySpark(r *fluidui.Renderer, b fluidui.Rect, seed int, change float64, ink color.NRGBA) {
	points := make([][2]float64, 24)
	for i := range points {
		x := float64(i) / 23
		y := .5 + .16*math.Sin(x*14+float64(seed)) + .12*math.Sin(x*25) - math.Copysign(.35, change)*(x-.5)
		points[i] = [2]float64{b.X + x*b.W, b.Y + y*b.H}
	}
	r.Stroke(points, 1.4, ink)
}

func (s *stockStudy) detail() fluidui.Element {
	title := studioText("study-stock-symbol", "", 22, 600, false)
	name := studioText("study-stock-name", "", 13, 400, true)
	price := studioText("study-stock-price", "", 34, 600, false).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(44), NoShrink: true})
	change := studioText("study-stock-change", "", 13, 500, false)
	sector := studioText("study-stock-sector", "", 12, 400, true)
	s.title, s.name, s.price, s.change, s.sector = title.Widget, name.Widget, price.Widget, change.Widget, sector.Widget
	for _, w := range []*fluidui.Widget{s.price, s.change} {
		w.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
			r.WithOpacity(state.DisabledOpacity(.45), func() {
				r.Text(w.Bounds, w.Text, w.Size, w.Weight, studyMarketInk(r.Theme, s.selected.change), false)
			})
			return true
		}
	}
	stats := fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 16}).ID("study-stock-statistics")
	for i, label := range []string{"Open", "Previous close", "Average price", "Volume", "Day low", "Day high", "Turnover", "Market"} {
		value := studioText(fmt.Sprintf("study-stat-%d", i), "", 13, 500, false)
		s.statistics = append(s.statistics, value.Widget)
		stats.Children = append(stats.Children, fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Percent(21), Grow: 1, MinWidth: fluidui.Px(82), Gap: 4}, studioText(fmt.Sprintf("study-stat-label-%d", i), label, 11, 400, true), value).ID(fmt.Sprintf("study-stat-field-%d", i)))
	}
	heading := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 16}, fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 3, Grow: 1}, title, name).ID("study-stock-names"), sector).ID("study-stock-identity"),
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 16}, price, change).ID("study-stock-quote"), stats).ID("study-stock-summary")
	heading.Widget.Paint = studyFlatSurface
	period := fluidui.NewTabs(fluidui.TabsProps{Value: "day", Items: []fluidui.TabItem{{Value: "day", Text: "Intraday"}, {Value: "week", Text: "1 week"}, {Value: "month", Text: "1 month"}, {Value: "year", Text: "1 year"}}, OnChange: func(v string) { s.period = v; s.updateChart() }}).ID("study-stock-period").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	chart := fluidui.NewChart(fluidui.ChartProps{Options: fluidui.ChartOptions{Labels: []string{"09:30", "10:00"}, Series: []fluidui.ChartSeries{{Key: "price", Label: "Price", Values: []float64{47, 46.64}}}}, OnChange: func(p fluidui.ChartSelection) {
		s.d.status(fmt.Sprintf("%s · %s · %.2f", s.selected.symbol, p.Label, p.Value))
	}}).ID("study-stock-chart").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(326), NoShrink: true})
	s.chart = chart.Widget
	chartSection := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 12}, period, chart).ID("study-stock-chart-section")
	chartSection.Widget.Paint = studyFlatSurface
	ranges := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(20), Gap: 12}, studioText("study-stock-ranges-title", "Price ranges", 13, 600, false)).ID("study-stock-ranges")
	for i, text := range []string{"5 days", "20 days", "60 days"} {
		caption := studioText(fmt.Sprintf("study-range-caption-%d", i), "", 11, 400, true)
		s.ranges = append(s.ranges, caption.Widget)
		bar := fluidui.NewProgress(0).ID(fmt.Sprintf("study-range-value-%d", i)).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(6), Grow: 1})
		s.rangeBars = append(s.rangeBars, bar.Widget)
		ranges.Children = append(ranges.Children, fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter}, studioText(fmt.Sprintf("study-range-label-%d", i), text, 11, 400, true).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(60), NoShrink: true}), bar, caption).ID(fmt.Sprintf("study-range-%d", i)))
	}
	ranges.Widget.Paint = studyFlatSurface
	actions := fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, Padding: fluidui.AllEdges(20), AlignItems: fluidui.AlignCenter}, studioText("study-order-note", "Sample orders", 11, 400, true), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("study-order-spacer"),
		fluidui.Button("Sell…").ID("study-sell").Variant(fluidui.Outline).OnClick(func() { s.openOrder("Sell") }).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(100), Height: fluidui.Px(32)}), fluidui.Button("Buy…").ID("study-buy").OnClick(func() { s.openOrder("Buy") }).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(100), Height: fluidui.Px(32)})).ID("study-order-actions")
	detail := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(600), Grow: 2, MinWidth: fluidui.Px(380), Gap: 0}, heading, chartSection, ranges, actions).ID("study-stock-detail")
	detail.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Card) }
	return detail
}

func (s *stockStudy) selectStock(stock *studyStock) {
	s.selected = stock
	s.title.Text, s.name.Text, s.sector.Text = stock.symbol, stock.name, stock.sector
	s.price.Text, s.change.Text = fmt.Sprintf("%.2f", stock.price), fmt.Sprintf("%+.2f%% today", stock.change)
	values := []string{fmt.Sprintf("%.2f", stock.price*1.027), fmt.Sprintf("%.2f", stock.price/(1+stock.change/100)), fmt.Sprintf("%.2f", stock.price*1.007), "702.9K", fmt.Sprintf("%.2f", stock.price*.99), fmt.Sprintf("%.2f", stock.price*1.032), "33.01M", "Sample"}
	for i, w := range s.statistics {
		w.Text = values[i]
	}
	for i, w := range s.ranges {
		low := math.Round(stock.price*.99*100) / 100
		high := math.Round(stock.price*(1.047+float64(i)*.016)*100) / 100
		w.Text = fmt.Sprintf("%.2f — %.2f", low, high)
		s.rangeBars[i].Value = (stock.price - low) / (high - low)
	}
	s.updateChart()
}

func (s *stockStudy) updateChart() {
	if s.selected == nil {
		return
	}
	stock := s.selected
	values, average, labels := make([]float64, 32), make([]float64, 32), make([]string, 32)
	periodScale := map[string]float64{"day": 1, "week": 2, "month": 3, "year": 5}[s.period]
	for i := range values {
		x := float64(i) / 31
		values[i] = stock.price * (1 + (math.Sin(x*32)*.004+math.Sin(x*13)*.008+(1-x)*.024)*periodScale)
		average[i] = stock.price * (1.018 - x*.009)
		labels[i] = fmt.Sprintf("%02d:%02d", 9+(30+i*2)/60, (30+i*2)%60)
	}
	if s.period != "day" {
		for i := range labels {
			labels[i] = fmt.Sprintf("%d", i+1)
		}
	}
	values[len(values)-1] = stock.price
	minimum, maximum := stock.price*.98, stock.price*(1+.07*periodScale)
	s.chart.Chart = &fluidui.ChartOptions{Type: fluidui.ChartArea, Labels: labels, Series: []fluidui.ChartSeries{{Key: "price", Label: "Price", Values: values, Color: studyMarketInk(borealis.Light(), stock.change), DarkColor: studyMarketInk(borealis.Dark(), stock.change)}, {Key: "average", Label: "Average", Values: average}}, Min: &minimum, Max: &maximum, ValueFormat: func(v float64) string { return fmt.Sprintf("%.2f", v) }}
}

func (s *stockStudy) filterStocks() {
	count := 0
	for _, stock := range s.stocks {
		stock.row.Hidden = !(s.filter == "all" || s.filter == "gainers" && stock.change > 0 || s.filter == "losers" && stock.change < 0) || !strings.Contains(strings.ToLower(stock.symbol+" "+stock.name), strings.ToLower(s.query))
		if !stock.row.Hidden {
			count++
		}
	}
	s.count.Text = fmt.Sprintf("%d instruments", count)
	if count == 1 {
		s.count.Text = "1 instrument"
	}
}

func (s *stockStudy) orderDialog() fluidui.Element {
	dialog := fluidui.NewDialog(fluidui.DialogProps{Title: "Order preview", Description: "This is sample data. No order will be placed."},
		studyField("study-order-quantity-field", "Quantity", numberField("study-order-quantity", 10, 1, 1000, 1, nil)),
		fluidui.Button("Close preview").ID("study-order-done").OnClick(func() { _ = s.d.UI.CloseOverlay("study-order-dialog") })).ID("study-order-dialog")
	s.order = dialog.Widget
	return dialog
}
func (s *stockStudy) openOrder(action string) {
	s.order.Text = action + " " + s.selected.symbol + " · preview"
	_ = s.d.UI.OpenOverlay("study-order-dialog")
}
