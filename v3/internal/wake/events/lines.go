package events

import (
	"bytes"
	"io"
)

// maxLine bounds a line with no ending, as a progress bar's can be.
const maxLine = 64 << 10

// LineWriter turns a process's output into lines, as they arrive. Close passes on
// what is left, which is a last line with no ending.
type LineWriter struct {
	line    func(string)
	partial []byte
}

var _ io.WriteCloser = (*LineWriter)(nil)

// NewLineWriter calls line for each line written. It is as safe to share between
// goroutines as whatever writes to it: os/exec gives stdout and stderr one writer
// when they are the same writer, and calls it from one goroutine.
func NewLineWriter(line func(string)) *LineWriter { return &LineWriter{line: line} }

func (w *LineWriter) Write(data []byte) (int, error) {
	written := len(data)
	for {
		end := bytes.IndexByte(data, '\n')
		if end < 0 {
			w.partial = append(w.partial, data...)
			if len(w.partial) > maxLine {
				w.flush()
			}
			return written, nil
		}
		w.partial = append(w.partial, data[:end]...)
		w.flush()
		data = data[end+1:]
	}
}

func (w *LineWriter) flush() {
	w.line(string(bytes.TrimRight(w.partial, "\r")))
	w.partial = w.partial[:0]
}

// Close passes on an unfinished last line.
func (w *LineWriter) Close() error {
	if len(w.partial) > 0 {
		w.flush()
	}
	return nil
}
