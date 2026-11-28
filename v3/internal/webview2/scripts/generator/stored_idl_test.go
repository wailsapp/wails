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
		{"WebView2.1.0.1823.32.idl", "be27f89075fc4bb71b796cb37c25f42cd5a11cfb73fef07e9a5932c691b0d58b", "9fcdc5f548fd01bd29baa57fa5becc3aac7457f1a4ef65c6cf040930b0a2ed38"},
		{"WebView2.1.0.1901.177.idl", "b3824d3897d75addd009186c2e5bd98be254e02fb9f60624869f0cc73785b876", "f99f993b2f4b38db5063420920462dfae93fb7ff2a6402e6dd032de976bd43db"},
		{"WebView2.1.0.2045.28.idl", "830c02ec9dcc68d955b3ad6b69f53588d6c9e191f81359c4a2209ca94bf9125c", "79788818c757adbf87f0c6731680e767ab0e307dcab230c19ae0f1dbf371efa8"},
		{"WebView2.1.0.2592.51.idl", "80d9949fe694a84144c395cabaa9b9174acdb9487c44bfb0cfd95ad38964c6f2", "ba316d6cfac57ed23dae45fa1661ff4dace10e83de114eb225400ead6fd62537"},
		{"WebView2.1.0.2739.15.idl", "edda90cce41a59e2beff50b61c381a2bbf857b2f3d3da2f1b04ea92ea26cb0b2", "a8f51d0bd5a6687a40a377e36d1a0128fd0c374220506ad7865c457375d4d347"},
		{"WebView2.1.0.2903.40.idl", "285e5dc40f0c4a075dee4c78b084afc1f9af876c3f04459222587eef358747ed", "77bf20166a4105db71c09b143df0e45bde282762e4eaa8c283c7f4cffecf056b"},
		{"WebView2.1.0.4370.26.idl", "e27a8a5cb8f5baac1810ad9ca2bfe58806c5b211a24ff50be6b92cf100f4859d", "7a24db0e8aa56625b6c4b324aa54df5d93e60a8555504a3d9a5c6371c94f4c2c"},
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
