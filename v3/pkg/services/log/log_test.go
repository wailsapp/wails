package log

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func capture(buffer *bytes.Buffer, level slog.Leveler) *slog.Logger {
	return slog.New(slog.NewTextHandler(buffer, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
}

func TestLevelsAndAttributes(t *testing.T) {
	var out bytes.Buffer
	service := NewWithConfig(&Config{Logger: capture(&out, slog.LevelDebug)})
	service.Debug("d", "k", 1)
	service.Info("i", "lonely")
	service.Warning("w")
	service.Error("e", "k", "v")
	service.DebugContext(context.Background(), "dc")
	service.InfoContext(context.Background(), "ic")
	service.WarningContext(context.Background(), "wc")
	service.ErrorContext(context.Background(), "ec")
	service.Log(context.Background(), 2, "custom")
	assert.Equal(t, `level=DEBUG msg=d k=1
level=INFO msg=i !BADKEY=lonely
level=WARN msg=w
level=ERROR msg=e k=v
level=DEBUG msg=dc
level=INFO msg=ic
level=WARN msg=wc
level=ERROR msg=ec
level=INFO+2 msg=custom
`, out.String())
}

func TestConfiguredLevel(t *testing.T) {
	assert.Equal(t, []int{-4, 0, 4, 8}, []int{Debug, Info, Warning, Error})

	service := New()
	assert.Equal(t, Info, service.LogLevel())
	assert.NotNil(t, service.config.Load().Logger)

	config := &Config{LogLevel: slog.LevelWarn}
	service.Configure(config)
	assert.Nil(t, config.Logger, "Configure must not modify the caller's config")
	assert.Equal(t, slog.LevelWarn, service.Level())

	// The service is a Leveler, so later changes reach custom handlers.
	var out bytes.Buffer
	service.Configure(&Config{Logger: capture(&out, service), LogLevel: slog.LevelError})
	service.Warning("dropped")
	service.SetLogLevel(Debug)
	assert.Equal(t, Debug, service.LogLevel())
	service.Debug("kept")
	assert.Equal(t, "level=DEBUG msg=kept\n", out.String())

	service.Configure(nil)
	assert.Equal(t, Info, service.LogLevel())
	assert.Equal(t, "github.com/wailsapp/wails/v3/plugins/log", service.ServiceName())
}
