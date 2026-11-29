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
		{"WebView2.1.0.1823.32.idl", "be27f89075fc4bb71b796cb37c25f42cd5a11cfb73fef07e9a5932c691b0d58b", "8d61fff0536fccf2a5b82787ea4d989586c35ffa4f1cbd478d65db307e1ba42e"},
		{"WebView2.1.0.1901.177.idl", "b3824d3897d75addd009186c2e5bd98be254e02fb9f60624869f0cc73785b876", "67b3b553b6017636cac4674efaa678d0321b7e66a72c4dd54dab77e27c69f205"},
		{"WebView2.1.0.2045.28.idl", "830c02ec9dcc68d955b3ad6b69f53588d6c9e191f81359c4a2209ca94bf9125c", "b97dc9590e0820ed02cafc5cfcea461c3c1508ecfd5285a82d9227e3c903a1b5"},
		{"WebView2.1.0.2592.51.idl", "80d9949fe694a84144c395cabaa9b9174acdb9487c44bfb0cfd95ad38964c6f2", "f8c001c31ce0f0eaf04439ed55e87666368b679e5fdd00bd9f252b2ee75b8a51"},
		{"WebView2.1.0.2739.15.idl", "edda90cce41a59e2beff50b61c381a2bbf857b2f3d3da2f1b04ea92ea26cb0b2", "797f87535d8525059dc2188345a1dc5863fb45072e791f62da41ff8818eb8f19"},
		{"WebView2.1.0.2903.40.idl", "285e5dc40f0c4a075dee4c78b084afc1f9af876c3f04459222587eef358747ed", "c27e388a480bcc5184602b6e05ffec1aae914477ee13d206534cd13f86ed3f3f"},
		{"WebView2.1.0.4370.26.idl", "e27a8a5cb8f5baac1810ad9ca2bfe58806c5b211a24ff50be6b92cf100f4859d", "3c7d2048701858b51d8efc706b72d1e61b266b921094f53faefe10c3f3d95904"},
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
