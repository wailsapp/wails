package application

import (
	"fmt"
	"math"
	"net"
	"net/url"
	"strings"
)

// EmbeddedWebViewOptions configures a browser child inside a NativeContent
// window. It has no Wails runtime, service bindings or filesystem URL scheme.
// Permissions, downloads and new windows are denied. Page navigation stays on
// the initial origin plus AllowedOrigins; explicit Navigate changes that origin.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type EmbeddedWebViewOptions struct {
	URL, HTML      string
	JavaScript     bool
	AllowedOrigins []string
	OnLoad         func(error)
}

type embeddedWebViewImpl interface {
	layout(Rect, []Rect, float64) error
	navigate(string) error
	html(string) error
	focus() error
	evaluate(string, func(string, error)) error
	close()
}

// EmbeddedWebView is a native child browser. Geometry is in logical client
// coordinates. Clips are disjoint visible rectangles relative to its bounds.
// The child must be closed before its parent NativeContent is destroyed.
//
// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
type EmbeddedWebView struct {
	impl          embeddedWebViewImpl
	options       EmbeddedWebViewOptions
	primaryOrigin string
	origins       map[string]bool
	closed        bool
}

// Experimental: part of FluidUI (WAILS_EXP_FLUIDUI); it may change.
func NewEmbeddedWebView(parent *WebviewWindow, options EmbeddedWebViewOptions) (*EmbeddedWebView, error) {
	if parent == nil || parent.options.NativeContent == nil {
		return nil, fmt.Errorf("embedded webviews require a native-content parent")
	}
	if strings.IndexByte(options.HTML, 0) >= 0 {
		return nil, fmt.Errorf("embedded HTML contains a NUL byte")
	}
	if options.URL != "" && options.HTML != "" {
		return nil, fmt.Errorf("embedded webview requires URL or HTML, not both")
	}
	v := &EmbeddedWebView{options: options, origins: make(map[string]bool)}
	for _, origin := range options.AllowedOrigins {
		normalized, err := embeddedWebOrigin(origin)
		if err != nil {
			return nil, err
		}
		v.origins[normalized] = true
	}
	if options.URL != "" {
		origin, err := embeddedWebOrigin(options.URL)
		if err != nil {
			return nil, err
		}
		v.primaryOrigin = origin
	}
	err := InvokeSyncWithError(func() error {
		var err error
		if parent.NativeWindow() == nil {
			return fmt.Errorf("embedded webview parent has no native window")
		}
		warnIfWebKitSandboxBlocked(globalApplication)
		v.impl, err = newEmbeddedWebView(parent, v)
		if err != nil {
			return err
		}
		if options.URL != "" {
			err = v.impl.navigate(options.URL)
		} else {
			err = v.impl.html(options.HTML)
		}
		if err != nil {
			v.impl.close()
			v.closed = true
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}
func embeddedWebOrigin(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("embedded webview only accepts http(s) URLs without credentials")
	}
	host := strings.ToLower(u.Host)
	if port := u.Port(); port != "" {
		host = net.JoinHostPort(strings.ToLower(u.Hostname()), port)
	}
	if u.Scheme == "http" && u.Port() == "80" || u.Scheme == "https" && u.Port() == "443" {
		host = strings.ToLower(u.Hostname())
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
	}
	return u.Scheme + "://" + host, nil
}
func (v *EmbeddedWebView) allowNavigation(raw string) bool {
	if raw == "about:blank" || strings.HasPrefix(raw, "about:blank#") {
		return true
	}
	origin, err := embeddedWebOrigin(raw)
	return err == nil && (origin == v.primaryOrigin || v.origins[origin])
}
func (v *EmbeddedWebView) loaded(err error) {
	if !v.closed && v.options.OnLoad != nil {
		v.options.OnLoad(err)
	}
}
func (v *EmbeddedWebView) SetLayout(bounds Rect, visible []Rect, radius float64) error {
	if math.IsNaN(radius) || math.IsInf(radius, 0) || radius < 0 {
		return fmt.Errorf("embedded webview radius must be finite and nonnegative")
	}
	if bounds.Width < 0 || bounds.Height < 0 {
		return fmt.Errorf("embedded webview size must be nonnegative")
	}
	regions := make([]Rect, 0, len(visible))
	for _, r := range visible {
		x, y := max(0, r.X), max(0, r.Y)
		right, bottom := min(bounds.Width, r.X+r.Width), min(bounds.Height, r.Y+r.Height)
		if right > x && bottom > y {
			regions = append(regions, Rect{X: x, Y: y, Width: right - x, Height: bottom - y})
		}
	}
	return InvokeSyncWithError(func() error {
		if v.closed {
			return fmt.Errorf("embedded webview is closed")
		}
		return v.impl.layout(bounds, regions, radius)
	})
}
func (v *EmbeddedWebView) Navigate(raw string) error {
	origin, err := embeddedWebOrigin(raw)
	if err != nil {
		return err
	}
	return InvokeSyncWithError(func() error {
		if v.closed {
			return fmt.Errorf("embedded webview is closed")
		}
		previous := v.primaryOrigin
		v.primaryOrigin = origin
		err := v.impl.navigate(raw)
		if err != nil {
			v.primaryOrigin = previous
		}
		return err
	})
}
func (v *EmbeddedWebView) SetHTML(html string) error {
	if strings.IndexByte(html, 0) >= 0 {
		return fmt.Errorf("embedded HTML contains a NUL byte")
	}
	return InvokeSyncWithError(func() error {
		if v.closed {
			return fmt.Errorf("embedded webview is closed")
		}
		previous := v.primaryOrigin
		v.primaryOrigin = ""
		err := v.impl.html(html)
		if err != nil {
			v.primaryOrigin = previous
		}
		return err
	})
}
func (v *EmbeddedWebView) Focus() error {
	return InvokeSyncWithError(func() error {
		if v.closed {
			return fmt.Errorf("embedded webview is closed")
		}
		return v.impl.focus()
	})
}

// EvaluateJavaScript returns a JSON-encoded value on the native main thread.
// It is available only when JavaScript was explicitly enabled by the app.
func (v *EmbeddedWebView) EvaluateJavaScript(script string, result func(string, error)) error {
	if strings.IndexByte(script, 0) >= 0 {
		return fmt.Errorf("embedded JavaScript contains a NUL byte")
	}
	if !v.options.JavaScript {
		return fmt.Errorf("embedded webview JavaScript is disabled")
	}
	if result == nil {
		return fmt.Errorf("JavaScript result callback is required")
	}
	return InvokeSyncWithError(func() error {
		if v.closed {
			return fmt.Errorf("embedded webview is closed")
		}
		return v.impl.evaluate(script, func(value string, err error) {
			if !v.closed {
				result(value, err)
			}
		})
	})
}
func (v *EmbeddedWebView) Close() {
	InvokeSync(func() {
		if v.closed {
			return
		}
		v.closed = true
		v.impl.close()
	})
}
