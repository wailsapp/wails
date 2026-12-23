package pdf

import "fmt"

type page struct {
	parser    *parser
	dict      *Object
	resources *Object
	mediaBox  [4]float64
	rotate    int
}

func (p *page) box() [4]float64 {
	if p.mediaBox[2] > p.mediaBox[0] && p.mediaBox[3] > p.mediaBox[1] {
		return p.mediaBox
	}
	return [4]float64{0, 0, 612, 792}
}

func (p *page) width() float64  { b := p.box(); return b[2] - b[0] }
func (p *page) height() float64 { b := p.box(); return b[3] - b[1] }

func (p *page) content() ([]byte, error) {
	node := p.parser.resolve(p.dict.dict["Contents"])
	if node == nil {
		return nil, nil
	}
	var out []byte
	appendStream := func(n *Object) error {
		if n == nil || n.kind != objStream {
			return fmt.Errorf("pdf: page content is not a stream")
		}
		data, err := p.parser.streamData(n)
		if err != nil {
			return err
		}
		out = append(out, data...)
		out = append(out, '\n')
		return nil
	}
	switch node.kind {
	case objStream:
		if err := appendStream(node); err != nil {
			return nil, err
		}
	case objArray:
		for _, item := range node.array {
			if err := appendStream(p.parser.resolve(item)); err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("pdf: unsupported page content")
	}
	return out, nil
}

func numberArray(o *Object) []float64 {
	if o == nil || o.kind != objArray || len(o.array) < 4 {
		return nil
	}
	out := make([]float64, 4)
	for i := 0; i < 4; i++ {
		v := o.array[i]
		if v == nil || v.kind != objNumber {
			return nil
		}
		out[i] = v.num
	}
	return out
}
