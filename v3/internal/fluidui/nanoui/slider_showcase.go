package nanoui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func sliderShowcaseSection() fluidui.Element {
	value := NewText("nanoui-slider-value", "45%", TextProps{Variant: TextLabel, Tone: TextTonePrimary})
	interactive := NewSlider("nanoui-slider-interactive", SliderProps{
		Value: 45, Label: "Screen brightness", Description: "Adjust the display brightness.",
		FormatValue: func(value float64) string { return fmt.Sprintf("%.0f percent", value) },
		OnChange:    func(next float64) { value.Widget.Text = fmt.Sprintf("%.0f%%", next) },
	})
	interactive.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(SliderHeight), NoShrink: true}
	focused := NewSlider("nanoui-slider-focused", SliderProps{
		Value: 72, Label: "Focused range", Description: "A slider with keyboard focus feedback.",
	})
	focused.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(SliderHeight), NoShrink: true}
	disabled := NewSlider("nanoui-slider-disabled", SliderProps{
		Value: 28, Label: "Unavailable range", Description: "This range cannot currently be changed.", Disabled: true,
	})
	disabled.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(SliderHeight), NoShrink: true}
	steppedMin := NewSlider("nanoui-slider-minimum", SliderProps{
		Min: -10, Max: 10, Step: 2, Value: -10, Label: "Minimum value", Description: "Lower endpoint of a stepped range.",
	})
	steppedMax := NewSlider("nanoui-slider-maximum", SliderProps{
		Min: -10, Max: 10, Step: 2, Value: 10, Label: "Maximum value", Description: "Upper endpoint of a stepped range.",
	})
	for _, element := range []*fluidui.Element{&steppedMin, &steppedMax} {
		element.Widget.Flex = &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(SliderHeight), NoShrink: true}
	}
	left := NewCard("nanoui-slider-card-interactive", CardProps{
		Label:       "Interactive slider examples",
		Description: "A live brightness control, keyboard focus state and disabled state.",
		Layout:      &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(18), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)},
	},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Width: fluidui.Percent(100)},
			NewLabel("nanoui-slider-label", "Screen brightness"), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID("nanoui-slider-value-spacer"), value).ID("nanoui-slider-value-row"),
		interactive,
		NewLabel("nanoui-slider-help", "Drag the thumb or use the arrow keys."),
		NewDivider("nanoui-slider-divider"),
		NewLabel("nanoui-slider-focus-caption", "Keyboard focus"), focused,
		NewLabel("nanoui-slider-disabled-caption", "Disabled"), disabled,
	)
	right := NewCard("nanoui-slider-card-range", CardProps{
		Label:       "Slider range endpoints",
		Description: "Stepped values at both ends of a negative-to-positive range.",
		Layout:      &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10, Padding: fluidui.AllEdges(18), Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)},
	},
		NewText("nanoui-slider-range-title", "Stepped range", TextProps{Variant: TextHeadline}),
		NewLabel("nanoui-slider-minimum-caption", "Minimum · −10"), steppedMin,
		NewLabel("nanoui-slider-maximum-caption", "Maximum · 10"), steppedMax,
		NewLabel("nanoui-slider-range-help", "The range and step remain available to accessibility clients."),
	)
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 20, AlignItems: fluidui.AlignStart, NoShrink: true}, left, right).ID("nanoui-slider-section")
}
