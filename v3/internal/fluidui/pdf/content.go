package pdf

import (
	"bytes"
	"math"
)

func (r *renderer) execute(data []byte) error {
	cp := &parser{data: data}
	pos := 0
	var operands []*Object
	for {
		skipSpace(data, &pos)
		if pos >= len(data) {
			break
		}
		c := data[pos]
		if isAlpha(c) || c == '\'' || c == '"' {
			word, ok := readKeyword(data, &pos)
			if !ok {
				break
			}
			switch word {
			case "true":
				operands = append(operands, &Object{kind: objBool, b: true})
				continue
			case "false":
				operands = append(operands, &Object{kind: objBool, b: false})
				continue
			case "null":
				operands = append(operands, nullValue)
				continue
			}
			if word == "BI" {
				r.parseInlineImage(data, &pos)
				operands = nil
				continue
			}
			if err := r.executeOperator(word, operands); err != nil {
				return err
			}
			operands = nil
			continue
		}
		value, err := cp.parseValue(&pos, 0)
		if err != nil {
			return err
		}
		operands = append(operands, value)
	}
	return nil
}

func isAlpha(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }

func (r *renderer) executeOperator(op string, args []*Object) error {
	num := func(i int, fallback float64) float64 {
		if i < len(args) && args[i] != nil && args[i].kind == objNumber {
			return args[i].num
		}
		return fallback
	}
	name := func(i int) string {
		if i < len(args) && args[i] != nil && args[i].kind == objName {
			return args[i].name
		}
		return ""
	}
	str := func(i int) []byte {
		if i < len(args) && args[i] != nil && args[i].kind == objString {
			return args[i].data
		}
		return nil
	}
	switch op {
	case "q":
		r.push()
	case "Q":
		r.pop()
	case "cm":
		if len(args) >= 6 {
			r.applyMatrix(matrix{num(0, 1), num(1, 0), num(2, 0), num(3, 1), num(4, 0), num(5, 0)})
		}
	case "w":
		r.state.lineWidth = math.Max(.01, num(0, 1))
	case "J":
		r.state.lineCap = int(num(0, 0))
	case "j":
		r.state.lineJoin = int(num(0, 0))
	case "d":
		// Dash arrays affect stroke appearance; the bounded renderer uses solid
		// strokes. The operator still consumes its operands.
	case "gs":
		r.applyExtGState(name(0))
	case "g":
		r.setFillGray(num(0, 0))
	case "G":
		r.setStrokeGray(num(0, 0))
	case "rg":
		r.setFillRGB(num(0, 0), num(1, 0), num(2, 0))
	case "RG":
		r.setStrokeRGB(num(0, 0), num(1, 0), num(2, 0))
	case "k":
		r.setFillCMYK(num(0, 0), num(1, 0), num(2, 0), num(3, 0))
	case "K":
		r.setStrokeCMYK(num(0, 0), num(1, 0), num(2, 0), num(3, 0))
	case "cs":
		r.state.fillSpace = name(0)
	case "CS":
		r.state.strokeSpace = name(0)
	case "sc", "scn":
		r.setColorFromSpace(false, args)
	case "SC", "SCN":
		r.setColorFromSpace(true, args)
	case "m":
		r.moveTo(num(0, 0), num(1, 0))
	case "l":
		r.lineTo(num(0, 0), num(1, 0))
	case "c":
		r.curveTo(num(0, 0), num(1, 0), num(2, 0), num(3, 0), num(4, 0), num(5, 0))
	case "v":
		// Current point as first control point; approximate with a line curve.
		r.curveTo(num(0, 0), num(1, 0), num(2, 0), num(3, 0), num(2, 0), num(3, 0))
	case "y":
		r.curveTo(num(0, 0), num(1, 0), num(2, 0), num(3, 0), num(2, 0), num(3, 0))
	case "h":
		r.closePath()
	case "re":
		r.rect(num(0, 0), num(1, 0), num(2, 0), num(3, 0))
	case "W":
		r.pending = true
	case "W*":
		r.pending, r.evenOdd = true, true
	case "n":
		r.endPath()
	case "f", "F", "f*":
		r.fillPath(false, op == "f*")
	case "S":
		r.fillPath(true, false)
	case "B", "B*":
		if p := r.path; p != nil {
			r.path = nil
			r.paintPath(p, true, true, op == "B*", false)
		}
	case "b", "b*":
		if p := r.path; p != nil {
			r.path = nil
			r.paintPath(p, true, true, op == "b*", true)
		}
	case "BT":
		r.text = textState{matrix: identity(), line: identity()}
	case "ET":
		// Text object ends; matrices reset at the next BT.
	case "Tf":
		if f := r.fonts[name(0)]; f != nil {
			r.state.font = f
		}
		r.state.fontSize = num(1, r.state.fontSize)
	case "Tc":
		r.state.charSpacing = num(0, 0)
	case "Tw":
		r.state.wordSpacing = num(0, 0)
	case "Tz":
		r.state.hScale = num(0, 100) / 100
	case "TL":
		r.state.leading = num(0, 0)
	case "Ts":
		r.state.rise = num(0, 0)
	case "Tr":
		r.state.renderMode = int(num(0, 0))
	case "Td":
		r.moveText(num(0, 0), num(1, 0))
	case "TD":
		r.state.leading = -num(1, 0)
		r.moveText(num(0, 0), num(1, 0))
	case "Tm":
		r.text.matrix = matrix{num(0, 1), num(1, 0), num(2, 0), num(3, 1), num(4, 0), num(5, 0)}
		r.text.line = r.text.matrix
	case "T*":
		r.nextLine()
	case "Tj":
		r.showString(str(0))
	case "TJ":
		if len(args) > 0 && args[0] != nil && args[0].kind == objArray {
			r.showArray(args[0].array)
		}
	case "'":
		r.nextLine()
		r.showString(str(0))
	case `"`:
		r.state.wordSpacing = num(0, r.state.wordSpacing)
		r.state.charSpacing = num(1, r.state.charSpacing)
		r.nextLine()
		r.showString(str(2))
	case "Do":
		r.drawXObject(name(0))
	case "sh":
		r.applyShading(name(0))
	default:
		// Unknown operators are ignored so a document with optional extensions
		// can still render its supported content.
	}
	return nil
}

func (r *renderer) setColorFromSpace(stroke bool, args []*Object) {
	space := r.state.fillSpace
	if stroke {
		space = r.state.strokeSpace
	}
	var comps []float64
	for _, arg := range args {
		if arg != nil && arg.kind == objNumber {
			comps = append(comps, arg.num)
		}
	}
	switch {
	case len(comps) >= 4:
		if stroke {
			r.setStrokeCMYK(comps[0], comps[1], comps[2], comps[3])
		} else {
			r.setFillCMYK(comps[0], comps[1], comps[2], comps[3])
		}
	case len(comps) == 3:
		if stroke {
			r.setStrokeRGB(comps[0], comps[1], comps[2])
		} else {
			r.setFillRGB(comps[0], comps[1], comps[2])
		}
	case len(comps) == 1:
		if stroke {
			r.setStrokeGray(comps[0])
		} else {
			r.setFillGray(comps[0])
		}
	}
	_ = space
}

func (r *renderer) applyExtGState(name string) {
	obj := r.extGState[name]
	if obj == nil || obj.kind != objDict {
		return
	}
	if ca := r.doc.parser.dictValue(obj, "ca"); ca != nil && ca.kind == objNumber {
		r.state.fillAlpha = clamp01(ca.num)
	}
	if ca := r.doc.parser.dictValue(obj, "CA"); ca != nil && ca.kind == objNumber {
		r.state.strokeAlpha = clamp01(ca.num)
	}
	// Refresh alpha in the current ink without changing its hue.
	r.state.fill.A = uint8(r.state.fillAlpha * 255)
	r.state.stroke.A = uint8(r.state.strokeAlpha * 255)
}

func (r *renderer) drawXObject(name string) {
	obj := r.xobjects[name]
	if obj == nil {
		return
	}
	subtype := r.doc.parser.name(obj.dict["Subtype"], "")
	switch subtype {
	case "Image":
		r.drawImage(obj)
	case "Form":
		r.push()
		mat := numberArrayN(r.doc.parser.resolve(obj.dict["Matrix"]))
		if len(mat) == 6 {
			r.applyMatrix(matrix{mat[0], mat[1], mat[2], mat[3], mat[4], mat[5]})
		}
		r.loadResources(obj.dict["Resources"])
		data, err := r.doc.parser.streamData(obj)
		if err == nil {
			_ = r.execute(data)
		}
		r.pop()
	default:
	}
}

func (r *renderer) parseInlineImage(data []byte, pos *int) {
	cp := &parser{data: data}
	dict := make(map[string]*Object)
	for {
		skipSpace(data, pos)
		if *pos >= len(data) {
			return
		}
		if bytes.HasPrefix(data[*pos:], []byte("ID")) {
			*pos += 2
			break
		}
		if data[*pos] != '/' {
			*pos = *pos + 1
			continue
		}
		*pos = *pos + 1
		key := readName(data, pos)
		value, err := cp.parseValue(pos, 0)
		if err != nil {
			return
		}
		dict[key] = value
	}
	if *pos < len(data) && isSpace(data[*pos]) {
		*pos = *pos + 1
	}
	start := *pos
	end := start
	for end+1 < len(data) {
		if data[end] == 'E' && data[end+1] == 'I' && (end == start || isSpace(data[end-1])) && (end+2 >= len(data) || isSpace(data[end+2])) {
			break
		}
		end++
	}
	if end+1 >= len(data) || data[end] != 'E' || data[end+1] != 'I' {
		*pos = len(data)
		return
	}
	raw := trimEOL(data[start:end])
	*pos = end + 2
	r.drawInlineImage(dict, raw)
}
