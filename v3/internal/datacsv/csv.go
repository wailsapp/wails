// Package datacsv reads and writes the CSV files a data-source exports and imports:
// the file format, matching a file's columns to an object's fields, the report of an
// import, and writing a file safely. It imports nothing of the toolkit or the database,
// so the wails3 CLI, Constructor's Preview and an application all share it.
//
// A file written is RFC 4180: a header row of the columns' labels, UTF-8 without a
// byte-order mark, CRLF line ends, and fields quoted when they hold a comma, a quote or
// a line break. Yes and no are written true and false, and times in ISO 8601. A file
// read may start with a byte-order mark, use semicolons or tabs between fields (sniffed
// from its header row), quote fields and hold line breaks inside quoted ones.
package datacsv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Encode writes headers and rows as an RFC 4180 file. The csv writer's UseCRLF would
// drop a carriage return that stands alone in a field, so a line break in a field is
// made CRLF here, and each record's line end after it.
func Encode(headers []string, rows [][]string) []byte {
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	write := func(record []string) {
		fields := make([]string, len(record))
		for i, field := range record {
			fields[i] = strings.ReplaceAll(strings.ReplaceAll(field, "\r\n", "\n"), "\n", "\r\n")
		}
		_ = w.Write(fields)
		w.Flush()
		out.Truncate(out.Len() - 1) // the writer's \n
		out.WriteString("\r\n")
	}
	write(headers)
	for _, row := range rows {
		write(row)
	}
	return out.Bytes()
}

// Cell is a record's value as a file holds it: yes and no as true and false, a time
// at midnight as its day, any other time as its day and second in ISO 8601, a number
// in full, and text as it is.
func Cell(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		return strconv.FormatBool(v)
	case time.Time:
		switch {
		case v.IsZero():
			return ""
		case v.Hour() == 0 && v.Minute() == 0 && v.Second() == 0:
			return v.Format(time.DateOnly)
		}
		return v.Format("2006-01-02T15:04:05")
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case []string:
		return strings.Join(v, "; ")
	}
	return fmt.Sprint(value)
}

// File is a file that was read: its header row and the records after it, each with
// its record number in the file (the header is record 1), so a problem names the row a
// spreadsheet shows.
type File struct {
	Headers []string
	Rows    [][]string
	Lines   []int
	// Separator is the field separator the file uses.
	Separator rune
}

// Parse reads a CSV file: an optional UTF-8 byte-order mark, then a header row and
// records separated by commas, semicolons or tabs, whichever the header row has most of
// outside quotes. Records may be shorter or longer than the header row. Blank records
// are left out, but still counted.
func Parse(data []byte) (File, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(data) {
		return File{}, errors.New("the file is not UTF-8 text; save it from the spreadsheet as CSV UTF-8")
	}
	file := File{Separator: sniffSeparator(data)}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = file.Separator
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	// record counts the blank lines the reader skips too, as a spreadsheet's row
	// numbers do; end is the line the last record ended on.
	record, end := 0, 0
	for {
		fields, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return File{}, fmt.Errorf("the file is not CSV: %w", err)
		}
		start, _ := r.FieldPos(0)
		record += max(0, start-end-1) + 1
		last, _ := r.FieldPos(len(fields) - 1)
		end = last + strings.Count(fields[len(fields)-1], "\n")
		if file.Headers == nil {
			for i := range fields {
				fields[i] = strings.TrimSpace(fields[i])
			}
			file.Headers = fields
			continue
		}
		if blank(fields) {
			continue
		}
		file.Rows = append(file.Rows, fields)
		file.Lines = append(file.Lines, record)
	}
	if file.Headers == nil {
		return File{}, errors.New("the file is empty: it has no header row")
	}
	return file, nil
}

func blank(fields []string) bool {
	for _, field := range fields {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}

// sniffSeparator counts the commas, semicolons and tabs on the first line, outside
// quotes, and picks the most common: a comma when there are none. Blank lines before
// it are skipped, as the reader skips them.
func sniffSeparator(data []byte) rune {
	data = bytes.TrimLeft(data, "\r\n")
	counts := map[rune]int{}
	quoted := false
	for _, c := range string(data) {
		if c == '"' {
			quoted = !quoted
			continue
		}
		if quoted {
			continue
		}
		if c == '\n' || c == '\r' {
			break
		}
		if c == ',' || c == ';' || c == '\t' {
			counts[c]++
		}
	}
	best := ','
	for _, c := range []rune{';', '\t'} {
		if counts[c] > counts[best] {
			best = c
		}
	}
	return best
}

// Column is a field a file's column can fill: its name, as a view spells it, and its
// heading.
type Column struct {
	Name, Label string
}

// Skip is the mapping of a file's column that no field takes.
const Skip = ""

// Match maps each of a file's headers to the column it names, by its name or label,
// ignoring case, spaces, underscores and dashes. A header that names none, or a column
// an earlier header took, maps to Skip.
func Match(columns []Column, headers []string) []string {
	mapping := make([]string, len(headers))
	taken := map[string]bool{}
	for i, header := range headers {
		key := matchKey(header)
		for _, column := range columns {
			if taken[column.Name] {
				continue
			}
			if key != "" && (key == matchKey(column.Name) || key == matchKey(column.Label)) {
				mapping[i] = column.Name
				taken[column.Name] = true
				break
			}
		}
	}
	return mapping
}

func matchKey(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '_', '-', '\t':
			return -1
		}
		return r
	}, strings.ToLower(strings.TrimSpace(text)))
}

// Values are the text each of a file's rows gives the columns mapping names, with each
// cell trimmed, and each row's record number in the file.
func Values(file File, mapping []string) ([]map[string]string, []int) {
	rows := make([]map[string]string, len(file.Rows))
	lines := make([]int, len(file.Rows))
	for i, row := range file.Rows {
		values := map[string]string{}
		for c, column := range mapping {
			if column == Skip || c >= len(row) {
				continue
			}
			values[column] = strings.TrimSpace(row[c])
		}
		rows[i] = values
		lines[i] = i + 2
		if i < len(file.Lines) {
			lines[i] = file.Lines[i]
		}
	}
	return rows, lines
}
