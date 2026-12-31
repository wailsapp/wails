package viewgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// A view or a data file is JSON that a person may have laid out by hand, so a rename
// changes the strings it has to and leaves every other byte as it was. jsonPath names
// a string in a document: the keys and indexes that lead to it.
type jsonPath []any

func (p jsonPath) String() string {
	var b strings.Builder
	for _, step := range p {
		switch typed := step.(type) {
		case string:
			b.WriteString("/" + strings.ReplaceAll(typed, "/", "~1"))
		case int:
			b.WriteString("/" + strconv.Itoa(typed))
		}
	}
	return b.String()
}

func (p jsonPath) with(steps ...any) jsonPath { return append(slices.Clone(p), steps...) }

// jsonEdits are the strings to write in place of others: by the path of a string
// value, or by the path of an object key, written as the object's path and the key.
type jsonEdits struct {
	values map[string]string
	keys   map[string]string
}

func (e *jsonEdits) value(path jsonPath, text string) {
	if e.values == nil {
		e.values = map[string]string{}
	}
	e.values[path.String()] = text
}

func (e *jsonEdits) key(object jsonPath, old, name string) {
	if e.keys == nil {
		e.keys = map[string]string{}
	}
	e.keys[object.with(old).String()] = name
}

func (e *jsonEdits) empty() bool { return len(e.values) == 0 && len(e.keys) == 0 }

// apply writes the edits into data, string by string, keeping the rest of it.
func (e *jsonEdits) apply(data []byte) ([]byte, error) {
	if e.empty() {
		return data, nil
	}
	type splice struct {
		start, end int
		text       string
	}
	var splices []splice
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	type level struct {
		object bool
		key    string
		index  int
		keyed  bool // an object's next string is a value, not a key
	}
	var stack []*level
	path := func() jsonPath {
		var p jsonPath
		for _, l := range stack {
			if l.object {
				p = append(p, l.key)
			} else {
				p = append(p, l.index)
			}
		}
		return p
	}
	// after moves the innermost container past a value.
	after := func() {
		if len(stack) == 0 {
			return
		}
		top := stack[len(stack)-1]
		if top.object {
			top.keyed = false
		} else {
			top.index++
		}
	}
	for {
		before := int(decoder.InputOffset())
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		end := int(decoder.InputOffset())
		switch typed := token.(type) {
		case json.Delim:
			switch typed {
			case '{', '[':
				// A container is the value at the path its parent is at.
				stack = append(stack, &level{object: typed == '{'})
			case '}', ']':
				stack = stack[:len(stack)-1]
				after()
			}
			continue
		case string:
			start := before + bytes.IndexByte(data[before:end], '"')
			if len(stack) > 0 && stack[len(stack)-1].object && !stack[len(stack)-1].keyed {
				top := stack[len(stack)-1]
				top.key, top.keyed = typed, true
				if name, ok := e.keys[path().String()]; ok {
					splices = append(splices, splice{start, end, jsonString(name)})
				}
				continue
			}
			if text, ok := e.values[path().String()]; ok && text != typed {
				splices = append(splices, splice{start, end, jsonString(text)})
			}
		}
		after()
	}
	var out bytes.Buffer
	last := 0
	for _, s := range splices {
		out.Write(data[last:s.start])
		out.WriteString(s.text)
		last = s.end
	}
	out.Write(data[last:])
	if !json.Valid(out.Bytes()) {
		return nil, fmt.Errorf("a rename would have left JSON that does not parse")
	}
	return out.Bytes(), nil
}

// jsonString is text as a JSON string, without the escapes for HTML that encoding/json
// adds by default, so that an expression with a < in it reads as it did.
func jsonString(text string) string {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(text)
	return strings.TrimSuffix(b.String(), "\n")
}

// editJSONText edits a string that holds JSON, as a property may: the same edits, by
// paths inside it, and the text as it was where nothing changed.
func editJSONText(text string, edit func(value any, edits *jsonEdits)) (string, bool) {
	var value any
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if decoder.Decode(&value) != nil {
		return text, false
	}
	var edits jsonEdits
	edit(value, &edits)
	if edits.empty() {
		return text, false
	}
	updated, err := edits.apply([]byte(text))
	if err != nil {
		return text, false
	}
	return string(updated), string(updated) != text
}
