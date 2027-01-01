package generator

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"updater/generator/idlreader"
)

func TestStoredIDLRegression(t *testing.T) {
	for _, tt := range []struct{ name, model, output string }{
		{"WebView2.1.0.1823.32.idl", "be27f89075fc4bb71b796cb37c25f42cd5a11cfb73fef07e9a5932c691b0d58b", "acaa8b09561361bbc594706a3992765668b85654ae0dbc6dd9ff9beb5d028e35"},
		{"WebView2.1.0.1901.177.idl", "b3824d3897d75addd009186c2e5bd98be254e02fb9f60624869f0cc73785b876", "2e9ccf2a2d02c8a836a69b380bfd5f5e1a954a4b415d00d27e2fb89e1f5b5651"},
		{"WebView2.1.0.2045.28.idl", "830c02ec9dcc68d955b3ad6b69f53588d6c9e191f81359c4a2209ca94bf9125c", "2fccfea47ee69f2b2a3c8ab6fa362fdebcc238e97086c4d74417ddc7dfff70d0"},
		{"WebView2.1.0.2592.51.idl", "80d9949fe694a84144c395cabaa9b9174acdb9487c44bfb0cfd95ad38964c6f2", "335572bbb98a007e16e47a8ca341bcf3306830b079bb597ccded8e1ba17b1ebd"},
		{"WebView2.1.0.2739.15.idl", "edda90cce41a59e2beff50b61c381a2bbf857b2f3d3da2f1b04ea92ea26cb0b2", "ea7659c1299c6c491f16a7bc18e8603178f11046a7cf894d059a15421a60688b"},
		{"WebView2.1.0.2903.40.idl", "285e5dc40f0c4a075dee4c78b084afc1f9af876c3f04459222587eef358747ed", "6392ef10b791d5790b7874aef9719b75a0ee51ff253eb76e14c2f09b7751c5e3"},
		{"WebView2.1.0.4370.26.idl", "e27a8a5cb8f5baac1810ad9ca2bfe58806c5b211a24ff50be6b92cf100f4859d", "f9cb9bc3c3f8dc57716f939a5761be6e94c6e2f3c210abac933fb085f78e875a"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile("../" + tt.name)
			if err != nil {
				t.Fatal(err)
			}
			tree, err := idlreader.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			model, err := json.Marshal(tree)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(model)); got != tt.model {
				t.Errorf("parsed model changed: %s", got)
			}
			files, err := ParseIDL(data)
			if err != nil {
				t.Fatal(err)
			}
			outputs := make(map[string]string, len(files))
			for _, f := range files {
				outputs[f.FileName] = f.Package + "\n" + f.Content.String()
			}
			output, err := json.Marshal(outputs)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(output)); got != tt.output {
				t.Errorf("generated output changed: %s", got)
			}
		})
	}
}
