package generator

import (
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/generator/config"
)

var variantPatterns = []string{
	"./testcases/complex_method",
	"./testcases/directives",
	"./testcases/events_only",
	"./testcases/function_single",
}

func variantOptions(ts bool) *flags.GenerateBindingsOptions {
	return &flags.GenerateBindingsOptions{
		ModelsFilename: "models",
		IndexFilename:  "index",
		TimeType:       "string",
		TS:             ts,
	}
}

func runVariant(t *testing.T, options *flags.GenerateBindingsOptions, creator config.FileCreator, patterns ...string) *ErrorReport {
	t.Helper()
	_, err := NewGenerator(options, creator, nil).Generate(patterns...)
	if err == nil {
		return NewErrorReport(nil)
	}
	var report *ErrorReport
	require.True(t, errors.As(err, &report), "unexpected error: %v", err)
	return report
}

// The main golden matrix (generate_test.go) always uses the bundled runtime,
// emits indexes and events. These snapshots pin the other switches.
func TestGenerateOptionVariants(t *testing.T) {
	tests := []struct {
		name  string
		ts    bool
		setup func(*flags.GenerateBindingsOptions)
	}{
		{"npm_runtime_js", false, func(*flags.GenerateBindingsOptions) {}},
		{"npm_runtime_ts_noindex", true, func(o *flags.GenerateBindingsOptions) { o.NoIndex = true }},
		{"npm_runtime_ts_noevents", true, func(o *flags.GenerateBindingsOptions) { o.NoEvents = true }},
		{"custom_filenames_js", false, func(o *flags.GenerateBindingsOptions) {
			o.ModelsFilename, o.IndexFilename = "types", "barrel"
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := variantOptions(test.ts)
			test.setup(options)
			out := newMemoryOutput()
			report := runVariant(t, options, out, variantPatterns...)
			assert.Empty(t, report.Errors())
			snapshot(t, test.name+".txt", out.dump()+"-- [warnings] --\n"+normaliseMessages(report.Warnings()))
		})
	}
}

func TestGenerateStatsAndDryRun(t *testing.T) {
	out := newMemoryOutput()
	options := variantOptions(false)
	stats, err := NewGenerator(options, out, nil).WithEnvironment(nil).Generate("./testcases/function_single")
	require.NoError(t, err)
	assert.Positive(t, stats.NumPackages)
	assert.Equal(t, 1, stats.NumServices)
	assert.Equal(t, 1, stats.NumMethods)
	assert.GreaterOrEqual(t, stats.Elapsed(), stats.EndTime.Sub(stats.EndTime))

	// A nil creator discards everything.
	_, err = NewGenerator(options, nil, nil).Generate("./testcases/function_single")
	assert.NoError(t, err)
}

type failingWriter struct{ failClose bool }

func (w failingWriter) Write(p []byte) (int, error) {
	if w.failClose {
		return len(p), nil
	}
	return 0, errors.New("write refused")
}

func (w failingWriter) Close() error {
	if w.failClose {
		return errors.New("close refused")
	}
	return nil
}

func TestGenerateOutputFailuresAreReported(t *testing.T) {
	tests := []struct {
		name    string
		creator config.FileCreatorFunc
	}{
		{"create", func(string) (io.WriteCloser, error) { return nil, errors.New("create refused") }},
		{"write", func(string) (io.WriteCloser, error) { return failingWriter{}, nil }},
		{"close", func(string) (io.WriteCloser, error) { return failingWriter{failClose: true}, nil }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := runVariant(t, variantOptions(true), test.creator, variantPatterns...)
			snapshot(t, "output_failure_"+test.name+".txt", normaliseMessages(report.Errors()))
		})
	}
}

func TestGenerateRejectsBadInput(t *testing.T) {
	options := variantOptions(false)
	options.ModelsFilename = ""
	_, err := NewGenerator(options, nil, nil).Generate("./testcases/function_single")
	assert.EqualError(t, err, "models filename must not be empty")

	options = variantOptions(false)
	options.TimeType = "nope"
	_, err = NewGenerator(options, nil, nil).Generate("./testcases/function_single")
	assert.EqualError(t, err, "invalid time type: nope (must be either 'string' or 'Date')")

	options = variantOptions(false)
	options.BuildFlagsString = `-tags="x`
	_, err = NewGenerator(options, nil, nil).Generate("./testcases/function_single")
	assert.ErrorIs(t, err, flags.ErrUnmatchedQuote)
}

func TestObfuscatedOutput(t *testing.T) {
	options := variantOptions(false)
	options.Obfuscated = true
	options.ObfuscatedOutput = filepath.Join(t.TempDir(), "bindingids")
	report := runVariant(t, options, nil, "./testcases/complex_method", "./testcases/function_single")
	assert.Empty(t, report.Errors())
	snapshot(t, "obfuscated_bindings.txt", readFile(t, filepath.Join(options.ObfuscatedOutput, bindingIDMetadataFile)))
}
