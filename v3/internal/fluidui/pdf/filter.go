package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"fmt"
	"io"
)

func (p *parser) streamData(o *Object) ([]byte, error) {
	o = p.resolve(o)
	if o == nil || o.kind != objStream {
		return nil, fmt.Errorf("pdf: value is not a stream")
	}
	o.once.Do(func() {
		o.decoded, o.decErr = p.decodeStream(o)
	})
	return o.decoded, o.decErr
}

func (p *parser) decodeStream(o *Object) ([]byte, error) {
	data := append([]byte(nil), o.raw...)
	if p.enc != nil && !o.decrypted && !p.hasCryptFilter(o) && p.name(o.dict["Type"], "") != "XRef" {
		if p.enc.encryptMetadata || p.name(o.dict["Type"], "") != "Metadata" {
			decrypted, err := p.enc.decrypt(o.ref, o.gen, p.enc.streamMethod, data)
			if err != nil {
				return nil, err
			}
			data = decrypted
		}
		o.decrypted = true
	}
	filters := p.filterNames(o.dict["Filter"])
	parms := p.filterParms(o.dict["DecodeParms"])
	for i, filter := range filters {
		var parm *Object
		if i < len(parms) {
			parm = parms[i]
		}
		var err error
		switch filter {
		case "FlateDecode", "Fl":
			data, err = inflate(data, maxPDFStreamSize)
			if err == nil {
				data, err = applyPredictor(data, parm, p)
			}
		case "ASCII85Decode", "A85":
			data, err = decodeASCII85(data)
		case "ASCIIHexDecode", "AHx":
			data, err = decodeASCIIHex(data)
		case "RunLengthDecode", "RL":
			data, err = decodeRunLength(data)
		case "LZWDecode", "LZW":
			data, err = decodeLZW(data, p.number(p.dictValue(parm, "EarlyChange"), 1) != 0)
		case "DCTDecode", "DCT", "JPXDecode", "JBIG2Decode", "CCITTFaxDecode", "CCF":
			// The image renderer handles these formats. Keep the compressed
			// bytes rather than treating them as content text.
			return data, nil
		case "Crypt":
			data, err = p.decryptCryptFilter(o, data, parm)
		default:
			return nil, fmt.Errorf("pdf: unsupported stream filter %q", filter)
		}
		if err != nil {
			return nil, err
		}
		if len(data) > maxPDFStreamSize {
			return nil, fmt.Errorf("pdf: decoded stream is too large")
		}
	}
	return data, nil
}

func (p *parser) filterNames(node *Object) []string {
	node = p.resolve(node)
	if node == nil {
		return nil
	}
	if node.kind == objName {
		return []string{node.name}
	}
	if node.kind != objArray {
		return nil
	}
	var out []string
	for _, item := range node.array {
		if n := p.resolve(item); n != nil && n.kind == objName {
			out = append(out, n.name)
		}
	}
	return out
}

func (p *parser) filterParms(node *Object) []*Object {
	node = p.resolve(node)
	if node == nil {
		return nil
	}
	if node.kind == objDict || node.kind == objStream {
		return []*Object{node}
	}
	if node.kind == objArray {
		out := make([]*Object, 0, len(node.array))
		for _, item := range node.array {
			out = append(out, p.resolve(item))
		}
		return out
	}
	return nil
}

func inflate(data []byte, limit int) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("pdf: flate: %w", err)
	}
	defer zr.Close()
	out, err := io.ReadAll(io.LimitReader(zr, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("pdf: flate: %w", err)
	}
	if len(out) > limit {
		return nil, fmt.Errorf("pdf: flate stream exceeds limit")
	}
	return out, nil
}

func decodeASCIIHex(data []byte) ([]byte, error) {
	var digits []byte
	for _, c := range data {
		if c == '>' {
			break
		}
		if isSpace(c) {
			continue
		}
		if !isHex(c) {
			return nil, fmt.Errorf("pdf: invalid ASCIIHex data")
		}
		digits = append(digits, c)
	}
	if len(digits)%2 == 1 {
		digits = append(digits, '0')
	}
	out := make([]byte, len(digits)/2)
	for i := range out {
		out[i] = hexNibble(digits[i*2])<<4 | hexNibble(digits[i*2+1])
	}
	return out, nil
}

func decodeASCII85(data []byte) ([]byte, error) {
	data = bytes.TrimSpace(data)
	if bytes.HasPrefix(data, []byte("<~")) {
		data = data[2:]
	}
	if i := bytes.Index(data, []byte("~>")); i >= 0 {
		data = data[:i]
	}
	out := make([]byte, 4*((len(data)+4)/5))
	n, _, err := ascii85.Decode(out, data, true)
	if err != nil && err != io.ErrUnexpectedEOF {
		return nil, fmt.Errorf("pdf: ASCII85: %w", err)
	}
	return out[:n], nil
}

func decodeRunLength(data []byte) ([]byte, error) {
	var out []byte
	for i := 0; i < len(data); {
		n := int(data[i])
		i++
		switch {
		case n == 128:
			return out, nil
		case n < 128:
			if i+n+1 > len(data) {
				return nil, fmt.Errorf("pdf: truncated RunLength data")
			}
			out = append(out, data[i:i+n+1]...)
			i += n + 1
		default:
			if i >= len(data) {
				return nil, fmt.Errorf("pdf: truncated RunLength data")
			}
			out = append(out, bytes.Repeat([]byte{data[i]}, 257-n)...)
			i++
		}
		if len(out) > maxPDFStreamSize {
			return nil, fmt.Errorf("pdf: RunLength stream too large")
		}
	}
	return out, nil
}

func applyPredictor(data []byte, parm *Object, p *parser) ([]byte, error) {
	if parm == nil || parm.kind != objDict {
		return data, nil
	}
	predictor := int(p.number(parm.dict["Predictor"], 1))
	if predictor <= 1 {
		return data, nil
	}
	colors := int(p.number(parm.dict["Colors"], 1))
	bpc := int(p.number(parm.dict["BitsPerComponent"], 8))
	columns := int(p.number(parm.dict["Columns"], 1))
	if colors < 1 || colors > 32 || bpc <= 0 || bpc > 16 || columns < 1 || columns > 1<<20 {
		return nil, fmt.Errorf("pdf: invalid predictor")
	}
	rowBytes := (colors*bpc*columns + 7) / 8
	if rowBytes <= 0 || rowBytes > maxPDFStreamSize {
		return nil, fmt.Errorf("pdf: invalid predictor row")
	}
	bpp := (colors*bpc + 7) / 8
	if predictor == 2 {
		// TIFF predictor: horizontal differencing on each sample.
		for row := 0; row+rowBytes <= len(data); row += rowBytes {
			for i := bpp; i < rowBytes; i++ {
				data[row+i] += data[row+i-bpp]
			}
		}
		return data, nil
	}
	var out []byte
	var prev []byte
	for row := 0; row < len(data); row += rowBytes + 1 {
		if row >= len(data) {
			break
		}
		filter := data[row]
		line := append([]byte(nil), data[row+1:min(row+1+rowBytes, len(data))]...)
		if len(line) < rowBytes {
			line = append(line, make([]byte, rowBytes-len(line))...)
		}
		if prev == nil {
			prev = make([]byte, rowBytes)
		}
		for i := 0; i < rowBytes; i++ {
			left := byte(0)
			if i >= bpp {
				left = line[i-bpp]
			}
			switch filter {
			case 1:
				line[i] += left
			case 2:
				line[i] += prev[i]
			case 3:
				line[i] += byte((int(left) + int(prev[i])) / 2)
			case 4:
				line[i] += paeth(left, prev[i], prevAt(prev, i-bpp))
			}
		}
		out = append(out, line...)
		prev = line
	}
	return out, nil
}

func prevAt(prev []byte, i int) byte {
	if i < 0 {
		return 0
	}
	return prev[i]
}

func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := absInt(p-int(a)), absInt(p-int(b)), absInt(p-int(c))
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func hexNibble(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

func decodeLZW(data []byte, earlyChange bool) ([]byte, error) {
	const (
		clear = 256
		eod   = 257
	)
	dict := make([][]byte, 4096)
	for i := 0; i < 256; i++ {
		dict[i] = []byte{byte(i)}
	}
	next := 258
	width := 9
	var out []byte
	var prev []byte
	bitPos := 0
	readCode := func() (int, bool) {
		if bitPos+width > len(data)*8 {
			return 0, false
		}
		v := 0
		for i := 0; i < width; i++ {
			bytePos := (bitPos + i) / 8
			bit := 7 - uint((bitPos+i)%8)
			v = v<<1 | int((data[bytePos]>>bit)&1)
		}
		bitPos += width
		return v, true
	}
	for {
		code, ok := readCode()
		if !ok || code == eod {
			break
		}
		if code == clear {
			next = 258
			width = 9
			prev = nil
			continue
		}
		var entry []byte
		if code < next && code < len(dict) {
			entry = dict[code]
		} else if code == next && len(prev) > 0 {
			entry = append(append([]byte(nil), prev...), prev[0])
		} else {
			return nil, fmt.Errorf("pdf: invalid LZW code")
		}
		out = append(out, entry...)
		if len(prev) > 0 && next < 4096 {
			dict[next] = append(append([]byte(nil), prev...), entry[0])
			next++
		}
		prev = entry
		threshold := (1 << width) - 1
		if earlyChange {
			threshold--
		}
		if next >= threshold && width < 12 {
			width++
		}
		if len(out) > maxPDFStreamSize {
			return nil, fmt.Errorf("pdf: LZW stream too large")
		}
	}
	return out, nil
}

// decryptCryptFilter applies a stream's explicit /Crypt filter. The named
// crypt filter selects the algorithm; /Identity leaves the bytes untouched.
func (p *parser) decryptCryptFilter(o *Object, data []byte, parm *Object) ([]byte, error) {
	if p.enc == nil {
		return nil, fmt.Errorf("pdf: crypt filter without an encryption dictionary")
	}
	name := "Identity"
	if parm != nil && parm.kind == objDict {
		name = p.name(parm.dict["Name"], "Identity")
	}
	method := p.enc.methodFor(name)
	if method == cryptIdentity {
		return data, nil
	}
	return p.enc.decrypt(o.ref, o.gen, method, data)
}
