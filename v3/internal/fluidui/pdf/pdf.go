// Package pdf implements a native PDF reader and rasteriser for the FluidUI
// Workbench PDFViewer. It handles classic and compressed cross-reference
// tables, object streams, the Standard Security Handler, embedded TrueType and
// CFF fonts, transformed text, vector paths and clipping, images and shadings.
//
// It deliberately does not use a third-party PDF library or external image
// codec modules. PDF syntax, security handling, page trees, fonts,
// composition, JPEG 2000 and JBIG2 decoding live in this repository. The
// decoder packages retain their Apache-2.0 notices in pdf/jpx and pdf/jbig2.
//
// Standard Security Handler encrypted files can be opened with OpenWithPassword
// or OpenBytesWithPassword; files whose user password is empty open normally.
// The parser is bounded by size and object limits suitable for desktop
// documents.
package pdf

import (
	"fmt"
	"image"
	"math"
	"os"
)

// Document is an opened PDF. It is immutable after OpenBytes/Open and safe for
// concurrent RenderPage calls.
type Document struct {
	parser    *parser
	pages     []*page
	title     string
	encrypted bool
}

// Open reads and parses a PDF file. Password-protected files whose user
// password is empty are unlocked automatically; otherwise ErrPasswordRequired
// is returned.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return openBytes(data, "", false)
}

// OpenWithPassword reads a PDF file and unlocks it with password. The empty
// string is a valid explicit password for files with an empty user password.
func OpenWithPassword(path, password string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return openBytes(data, password, true)
}

// OpenBytes parses PDF data. See Open for password behaviour.
func OpenBytes(data []byte) (*Document, error) {
	return openBytes(data, "", false)
}

// OpenBytesWithPassword parses and unlocks PDF data.
func OpenBytesWithPassword(data []byte, password string) (*Document, error) {
	return openBytes(data, password, true)
}

func openBytes(data []byte, password string, explicit bool) (*Document, error) {
	p, err := newParserWithPassword(data, password, explicit)
	if err != nil {
		return nil, err
	}
	d := &Document{parser: p, encrypted: p.enc != nil}
	if err := d.loadPages(); err != nil {
		return nil, err
	}
	if info := p.resolve(p.trailer.dict["Info"]); info != nil && info.kind == objDict {
		if title := p.resolve(info.dict["Title"]); title != nil && title.kind == objString {
			d.title = decodeTextString(title.data)
		}
	}
	return d, nil
}

// Close releases parser state. A Document owns only its input bytes.
func (d *Document) Close() error {
	d.parser = nil
	return nil
}

// Encrypted reports whether the document uses the Standard Security Handler.
// The document may have been unlocked with an empty user password.
func (d *Document) Encrypted() bool {
	return d != nil && d.encrypted
}

// PageCount returns the number of pages.
func (d *Document) PageCount() int {
	if d == nil {
		return 0
	}
	return len(d.pages)
}

// PageSize returns the page's display size in PDF points.
func (d *Document) PageSize(page int) (width, height float64, err error) {
	if d == nil || page < 0 || page >= len(d.pages) {
		return 0, 0, fmt.Errorf("pdf: page %d out of range", page)
	}
	p := d.pages[page]
	w, h := p.width(), p.height()
	if p.rotate == 90 || p.rotate == 270 {
		w, h = h, w
	}
	return w, h, nil
}

// Title returns the document title, if present.
func (d *Document) Title() string {
	if d == nil {
		return ""
	}
	return d.title
}

// RenderPage rasterises a zero-based page at dpi. A dpi <= 0 uses 150.
func (d *Document) RenderPage(page int, dpi float64) (image.Image, error) {
	if d == nil || d.parser == nil {
		return nil, fmt.Errorf("pdf: document is closed")
	}
	if page < 0 || page >= len(d.pages) {
		return nil, fmt.Errorf("pdf: page %d out of range", page)
	}
	if dpi <= 0 || math.IsNaN(dpi) || math.IsInf(dpi, 0) {
		dpi = 150
	}
	return d.renderPage(d.pages[page], dpi)
}

func (d *Document) loadPages() error {
	root := d.parser.resolve(d.parser.trailer.dict["Root"])
	if root == nil || root.kind != objDict {
		return fmt.Errorf("pdf: missing catalog")
	}
	pagesNode := d.parser.resolve(root.dict["Pages"])
	if pagesNode == nil || pagesNode.kind != objDict {
		return fmt.Errorf("pdf: missing page tree")
	}
	var pages []*page
	seen := map[int]bool{}
	var walk func(node *Object, resources *Object, box [4]float64, rotate int, depth int) error
	walk = func(node *Object, resources *Object, box [4]float64, rotate int, depth int) error {
		if node == nil || node.kind != objDict || depth > 64 {
			return fmt.Errorf("pdf: invalid page tree")
		}
		if node.ref > 0 {
			if seen[node.ref] {
				return fmt.Errorf("pdf: cyclic page tree")
			}
			seen[node.ref] = true
		}
		if r := d.parser.resolve(node.dict["Resources"]); r != nil && r.kind == objDict {
			resources = r
		}
		if b := numberArray(d.parser.resolve(node.dict["MediaBox"])); len(b) == 4 {
			box = [4]float64{b[0], b[1], b[2], b[3]}
		}
		if b := numberArray(d.parser.resolve(node.dict["CropBox"])); len(b) == 4 {
			box = [4]float64{b[0], b[1], b[2], b[3]}
		}
		if r := d.parser.resolve(node.dict["Rotate"]); r != nil && r.kind == objNumber {
			rotate = int(math.Round(r.num))
			rotate = ((rotate % 360) + 360) % 360
		}
		typ := ""
		if t := d.parser.resolve(node.dict["Type"]); t != nil && t.kind == objName {
			typ = t.name
		}
		if typ == "Page" || (node.dict["Kids"] == nil && typ != "Pages") {
			pages = append(pages, &page{parser: d.parser, dict: node, resources: resources, mediaBox: box, rotate: rotate})
			if len(pages) > 10000 {
				return fmt.Errorf("pdf: too many pages")
			}
			return nil
		}
		kids := d.parser.resolve(node.dict["Kids"])
		if kids == nil || kids.kind != objArray {
			return fmt.Errorf("pdf: page tree node has no kids")
		}
		for _, kid := range kids.array {
			if err := walk(d.parser.resolve(kid), resources, box, rotate, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(pagesNode, nil, [4]float64{0, 0, 612, 792}, 0, 0); err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("pdf: document has no pages")
	}
	d.pages = pages
	return nil
}
