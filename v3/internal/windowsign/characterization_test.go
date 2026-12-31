package windowsign

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublisherMatchingSnapshot(t *testing.T) {
	raw, err := asn1.Marshal(pkix.RDNSequence{
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 6}, Value: "AU"}},
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 10}, Value: `Acme, "Pty"`}},
		{{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: "a+b"}, {Type: asn1.ObjectIdentifier{2, 5, 4, 11}, Value: "u"}},
	})
	require.NoError(t, err)
	certificate := &x509.Certificate{RawSubject: raw}
	var out strings.Builder
	for _, publisher := range []string{
		`CN="a+b"+OU=u, O="Acme, ""Pty""", C=AU`,
		`OU=u + cn=a\+b,O=Acme\, \22Pty\22,OID.2.5.4.6=AU`,
		`CN=a\2Bb+2.5.4.11=u, o=Acme\2C \"Pty\", C=AU`,
		`C=AU, O="Acme, ""Pty""", CN="a+b"+OU=u`,
		`CN="a+b", O="Acme, ""Pty""", C=AU`,
		`CN="a+b"+OU=u, C=AU`,
		`CN="a+b"+CN="a+b", O="Acme, ""Pty""", C=AU`,
		``, `CN=x,`, `,CN=x`, `CN="x`, `CN=x\`, `CN, O=x, C=AU`,
		`XX=1, O=x, C=AU`, `1.x=1, O=x, C=AU`, `3.1=1, O=x, C=AU`, `1.40=1, O=x, C=AU`,
		`CN=a"b+OU=u, O=x, C=AU`, `CN="a"b"+OU=u, O=x, C=AU`, `CN="+OU=u, O=x, C=AU`,
		`CN=\ff+OU=u, O=x, C=AU`, `CN="a+b"+OU=u, O="x"y, C=AU`,
	} {
		ok, err := publisherMatches(publisher, certificate)
		fmt.Fprintf(&out, "%q => %t %v\n", publisher, ok, err)
	}
	assertGolden(t, "publisher.txt", out.String())

	_, err = publisherMatches("CN=x", nil)
	assert.EqualError(t, err, "invalid MSIX publisher")
	_, err = publisherMatches(strings.Repeat("x", 16<<10+1), certificate)
	assert.EqualError(t, err, "invalid MSIX publisher")
	_, err = publisherMatches("CN=x", &x509.Certificate{RawSubject: []byte{1}})
	assert.EqualError(t, err, "invalid signing certificate subject")
	_, err = publisherValue(`a\`)
	assert.EqualError(t, err, "truncated publisher escape")
	_, err = publisherValue(`"`)
	assert.EqualError(t, err, "invalid quoted publisher value")
}

func TestXMLDecoding(t *testing.T) {
	encode := func(s string, order binary.ByteOrder, mark ...byte) []byte {
		out := append([]byte(nil), mark...)
		for _, u := range utf16.Encode([]rune(s)) {
			var b [2]byte
			order.PutUint16(b[:], u)
			out = append(out, b[:]...)
		}
		return out
	}
	const doc = `<?xml version="1.0" encoding="UTF-16"?><a>é</a>`
	for _, data := range [][]byte{
		encode(doc, binary.LittleEndian, 0xff, 0xfe),
		encode(doc, binary.BigEndian, 0xfe, 0xff),
		append([]byte{0xef, 0xbb, 0xbf}, "<a>é</a> \n"...),
	} {
		var value string
		require.NoError(t, decodeXML(data, &value))
		assert.Equal(t, "é", value)
	}
	var value string
	assert.EqualError(t, decodeXML([]byte{0xff, 0xfe, 0}, &value), "invalid UTF-16 XML")
	assert.ErrorContains(t, decodeXML([]byte(`<?xml version="1.0" encoding="latin1"?><a/>`), &value), `unsupported XML encoding "latin1"`)
	assert.EqualError(t, decodeXML([]byte(`<a/><b/>`), &value), "trailing XML content")
	assert.EqualError(t, decodeXML([]byte(`<a/>text`), &value), "trailing XML content")
	assert.Error(t, decodeXML([]byte(`<a/><`), &value))
	assert.Error(t, decodeXML([]byte(`<a>`), &value))
}

func TestSignedContentTypes(t *testing.T) {
	const head = `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`
	signature := `<Override PartName="/AppxSignature.p7x" ContentType="application/vnd.ms-appx.signature"/>`
	present := []byte(head + signature + `</Types>`)
	got, err := signedContentTypes(present)
	require.NoError(t, err)
	assert.Equal(t, present, got)
	got, err = signedContentTypes([]byte(head + `<Default Extension="bin" ContentType="x/y"/></Types>`))
	require.NoError(t, err)
	assertGolden(t, "content-types.xml", string(got))
	_, err = signedContentTypes([]byte(head + signature + signature + `</Types>`))
	assert.EqualError(t, err, "duplicate MSIX signature content type")
	_, err = signedContentTypes([]byte(head + `<Override PartName="/AppxSignature.p7x" ContentType="x"/></Types>`))
	assert.EqualError(t, err, "incorrect MSIX signature content type")
	_, err = signedContentTypes([]byte(`<Types/>`))
	assert.EqualError(t, err, "invalid MSIX content types")
	_, err = signedContentTypes([]byte(`<`))
	assert.Error(t, err)
}

type entry struct {
	name, body string
	method     uint16
}

func makeZIP(t *testing.T, comment string, entries ...entry) []byte {
	t.Helper()
	var buffer bytes.Buffer
	w := zip.NewWriter(&buffer)
	for _, e := range entries {
		f, err := w.CreateHeader(&zip.FileHeader{Name: e.name, Method: e.method})
		require.NoError(t, err)
		_, err = f.Write([]byte(e.body))
		require.NoError(t, err)
	}
	require.NoError(t, w.SetComment(comment))
	require.NoError(t, w.Close())
	return buffer.Bytes()
}

func TestSignMSIXRejectsSnapshot(t *testing.T) {
	identity := signingIdentity(t)
	manifest := func(publisher string) entry {
		return entry{name: "AppxManifest.xml", body: `<Package><Identity Publisher="` + publisher + `"/></Package>`}
	}
	good := manifest("CN=" + identity.Certificate.Subject.CommonName)
	cases := []struct {
		name string
		data []byte
	}{
		{"not a zip", []byte("junk")},
		{"comment", makeZIP(t, "c", good)},
		{"bad escape", makeZIP(t, "", entry{name: "a%zz"})},
		{"duplicate", makeZIP(t, "", entry{name: "A"}, entry{name: "a"})},
		{"traversal", makeZIP(t, "", entry{name: "../a"})},
		{"backslash", makeZIP(t, "", entry{name: `a\b`})},
		{"directory", makeZIP(t, "", entry{name: "d/"})},
		{"method", func() []byte {
			var buffer bytes.Buffer
			w := zip.NewWriter(&buffer)
			_, err := w.CreateRaw(&zip.FileHeader{Name: "a", Method: 12})
			require.NoError(t, err)
			require.NoError(t, w.Close())
			return buffer.Bytes()
		}()},
		{"escaped footprint", makeZIP(t, "", entry{name: "AppxManifest%2Exml"})},
		{"bundle", makeZIP(t, "", entry{name: "AppxMetadata/AppxBundleManifest.xml"})},
		{"no manifest", makeZIP(t, "", entry{name: "a"})},
		{"bad manifest", makeZIP(t, "", entry{name: "AppxManifest.xml", body: "<"})},
		{"bad publisher", makeZIP(t, "", manifest("nonsense"))},
		{"other publisher", makeZIP(t, "", manifest("CN=Someone Else"))},
		{"wrong root", makeZIP(t, "", entry{name: "AppxManifest.xml", body: `<Bundle><Identity Publisher="CN=Wails Portable Signing Test Only"/></Bundle>`})},
		{"no block map", makeZIP(t, "", good)},
	}
	var out strings.Builder
	for _, tc := range cases {
		dir := t.TempDir()
		input, output := filepath.Join(dir, "in.msix"), filepath.Join(dir, "out.msix")
		require.NoError(t, os.WriteFile(input, tc.data, 0o600))
		err := SignMSIX(context.Background(), input, output, identity, Options{})
		require.Error(t, err, tc.name)
		assert.NoFileExists(t, output, tc.name)
		left, globErr := filepath.Glob(filepath.Join(dir, ".wake-*"))
		require.NoError(t, globErr)
		assert.Empty(t, left, tc.name)
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	assertGolden(t, "msix-rejections.txt", out.String())
	assert.EqualError(t, SignMSIX(context.Background(), "a", "b", Identity{}, Options{}), "MSIX signing requires a certificate and private key")
}

func TestVerifyBlockMapSnapshot(t *testing.T) {
	hash := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return base64.StdEncoding.EncodeToString(sum[:])
	}
	data := makeZIP(t, "", entry{name: "a/b", body: "hello", method: zip.Store}, entry{name: "c", body: strings.Repeat("c", 100), method: zip.Deflate})
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	entries := map[string]*zip.File{}
	for _, f := range reader.File {
		entries[f.Name] = f
	}
	compressed := entries["c"].CompressedSize64
	const open = `<BlockMap xmlns="http://schemas.microsoft.com/appx/2010/blockmap" xmlns:b="http://schemas.microsoft.com/appx/2021/blockmap" HashMethod="http://www.w3.org/2001/04/xmlenc#sha256">`
	a := func(size int, block, extra string) string {
		return fmt.Sprintf(`<File Name="a\b" Size="%d" LfhSize="0">%s%s</File>`, size, block, extra)
	}
	goodA := a(5, `<Block Hash="`+hash("hello")+`"/>`, `<b:FileHash Hash="`+hash("hello")+`"/>`)
	c := func(size uint64) string {
		return fmt.Sprintf(`<File Name="c" Size="100" LfhSize="0"><Block Hash="%s" Size="%d"/></File>`, hash(strings.Repeat("c", 100)), size)
	}
	var out strings.Builder
	for _, tc := range []struct{ name, body string }{
		{"size mismatch", a(6, `<Block/>`, "")},
		{"unknown file", `<File Name="zz"/>`},
		{"stored with size", a(5, `<Block Size="1"/>`, "")},
		{"bad base64", a(5, `<Block Hash="!"/>`, "")},
		{"wrong hash", a(5, `<Block Hash="`+hash("x")+`"/>`, "")},
		{"wrong file hash", a(5, `<Block Hash="`+hash("hello")+`"/>`, `<b:FileHash Hash="`+hash("x")+`"/>`)},
		{"zero compressed block", c(0)},
		{"oversized compressed block", c(compressed + 1)},
		{"short compressed blocks", c(compressed - 3)},
		{"omits file", goodA},
		{"not sync flushed", goodA + c(compressed)},
	} {
		headers := map[string]int{}
		err := verifyBlockMap(context.Background(), []byte(open+tc.body+`</BlockMap>`), entries, headers)
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	assertGolden(t, "block-map.txt", out.String())
	assert.EqualError(t, verifyBlockMap(context.Background(), []byte(`<BlockMap/>`), entries, nil), "MSIX signing requires a SHA256 block map")
	assert.Error(t, verifyBlockMap(context.Background(), []byte(`<`), entries, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, verifyBlockMap(ctx, []byte(open+goodA+`</BlockMap>`), entries, map[string]int{}), context.Canceled)
}

func TestZIPDirectoryFooters(t *testing.T) {
	run := func(data []byte) (int64, error) {
		path := filepath.Join(t.TempDir(), "z")
		require.NoError(t, os.WriteFile(path, data, 0o600))
		f, err := os.Open(path)
		require.NoError(t, err)
		defer f.Close()
		return zipDirectory(f, int64(len(data)))
	}
	end := func(length, offset uint32) []byte {
		b := make([]byte, 22)
		binary.LittleEndian.PutUint32(b, 0x06054b50)
		binary.LittleEndian.PutUint32(b[12:], length)
		binary.LittleEndian.PutUint32(b[16:], offset)
		return b
	}
	zip64 := func(signature uint32, length, offset uint64) []byte {
		b := make([]byte, 98)
		binary.LittleEndian.PutUint32(b, signature)
		binary.LittleEndian.PutUint64(b[40:], length)
		binary.LittleEndian.PutUint64(b[48:], offset)
		copy(b[76:], end(0, 0xffffffff))
		return b
	}
	for message, data := range map[string][]byte{
		"truncated MSIX ZIP":                                     nil,
		"invalid MSIX ZIP footer":                                make([]byte, 22),
		"portable signing requires a non-ZIP64 output directory": end(1, 1),
		"truncated ZIP64 footer":                                 end(0, 0xffffffff),
		"invalid ZIP64 footer":                                   zip64(1, 0, 0),
		"invalid ZIP64 directory":                                zip64(0x06064b50, 1, 1),
	} {
		_, err := run(data)
		assert.EqualError(t, err, message)
	}
	offset, err := run(zip64(0x06064b50, 0, 0))
	require.NoError(t, err)
	assert.Zero(t, offset)
}

func TestPELayoutRejectionsSnapshot(t *testing.T) {
	base, err := os.ReadFile(peFixture(t))
	require.NoError(t, err)
	le := binary.LittleEndian
	identity := signingIdentity(t)
	var out strings.Builder
	for _, tc := range []struct {
		name  string
		patch func([]byte) []byte
	}{
		{"not PE", func(b []byte) []byte { return []byte("junk") }},
		{"few directories", func(b []byte) []byte { le.PutUint32(b[152+108:], 4); return b }},
		{"small headers", func(b []byte) []byte { le.PutUint32(b[152+60:], 8); return b }},
		{"unaligned certificates", func(b []byte) []byte { le.PutUint32(b[296:], 1001); le.PutUint32(b[300:], 23); return b }},
		{"short entry", func(b []byte) []byte {
			le.PutUint32(b[296:], 1016)
			le.PutUint32(b[300:], 8)
			le.PutUint32(b[1016:], 4)
			return b
		}},
		{"truncated table", func(b []byte) []byte {
			b = append(b, make([]byte, 12)...)
			le.PutUint32(b[296:], 1024)
			le.PutUint32(b[300:], 12)
			le.PutUint32(b[1024:], 8)
			return b
		}},
		{"section in headers", func(b []byte) []byte { le.PutUint32(b[392+20:], 8); return b }},
		{"section beyond end", func(b []byte) []byte { le.PutUint32(b[392+16:], 4096); return b }},
	} {
		dir := t.TempDir()
		input := filepath.Join(dir, "in.exe")
		require.NoError(t, os.WriteFile(input, tc.patch(bytes.Clone(base)), 0o600))
		err := SignPE(context.Background(), input, filepath.Join(dir, "out.exe"), identity, Options{})
		require.Error(t, err, tc.name)
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	assertGolden(t, "pe-rejections.txt", out.String())
}

func TestFilePreconditions(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	_, _, err := snapshotInput(ctx, filepath.Join(dir, "absent"), filepath.Join(dir, "o"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, _, err = snapshotInput(ctx, dir, filepath.Join(dir, "o"))
	assert.EqualError(t, err, "portable Windows signing requires a regular file smaller than 4 GiB")
	input := peFixture(t)
	_, _, err = snapshotInput(ctx, input, filepath.Join(input, "below-a-file", "o"))
	assert.Error(t, err)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, _, err = snapshotInput(cancelled, input, filepath.Join(dir, "o"))
	assert.ErrorIs(t, err, context.Canceled)
	left, err := filepath.Glob(filepath.Join(dir, ".wake-*"))
	require.NoError(t, err)
	assert.Empty(t, left)
}
