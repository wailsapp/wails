// Package animations is the single animation library for FluidUI and its hosts:
// renderer-neutral Go for easing, spring physics, tweens, keyframes, timelines,
// staggers, scroll links, FLIP layout transitions, text splitting and a table
// of named presets. Renderer adapters apply the resulting Props to widgets or
// to an embedded HTML document. It deliberately has no dependency on FluidUI,
// so the same values can be sampled by tests and by other renderers.
//
// The API is small and Go-typed:
//
//	anim := animations.Tween(
//	    animations.NewProps().WithOpacity(0).WithY(24),
//	    animations.NewProps().WithOpacity(1).WithY(0),
//	    animations.Transition{Duration: .35, Easing: animations.EaseOut},
//	)
package animations
