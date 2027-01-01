package data

import (
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestFileURI(t *testing.T) {
	cases := map[string]string{
		"/home/me/data.db":         "file:///home/me/data.db?",
		"C:/Users/Me/App/data.db":  "file:///C:/Users/Me/App/data.db?",
		"/a b/c?d#e%f.db":          "file:///a%20b/c%3Fd%23e%25f.db?",
		"C:/Users/Mé Ñame/data.db": "file:///C:/Users/M%C3%A9%20%C3%91ame/data.db?",
	}
	for path, want := range cases {
		got := fileURI(path)
		if len(got) < len(want) || got[:len(want)] != want {
			t.Errorf("%s: %s, want the prefix %s", path, got, want)
		}
	}
}

func TestSnake(t *testing.T) {
	for name, want := range map[string]string{
		"Note": "note", "OrderLine": "order_line", "URLList": "url_list", "HTTPServer2": "http_server2", "A": "a",
	} {
		if got := snake(name); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

func TestTimeTextSorts(t *testing.T) {
	early := time.Date(2026, 1, 1, 0, 0, 0, 100, time.UTC).Format(timeLayout)
	late := time.Date(2026, 1, 1, 0, 0, 0, 20000, time.UTC).Format(timeLayout)
	if early >= late || len(early) != len(late) {
		t.Fatal(early, late)
	}
}

func TestDecodeRefusesWhatDoesNotFit(t *testing.T) {
	f := &field{name: "Small", typ: reflect.TypeFor[int8](), kind: kindInt}
	var small int8
	if err := f.decode(reflect.ValueOf(&small).Elem(), int64(300)); err == nil {
		t.Fatal("300 went into an int8")
	}
	u := &field{name: "Unsigned", typ: reflect.TypeFor[uint8](), kind: kindInt}
	var unsigned uint8
	if err := u.decode(reflect.ValueOf(&unsigned).Elem(), int64(-1)); err == nil {
		t.Fatal("-1 went into a uint8")
	}
}

func TestEncodeRefusesWhatCannotBeStored(t *testing.T) {
	big := &field{name: "Big", typ: reflect.TypeFor[uint64](), kind: kindInt}
	if _, err := big.encode(reflect.ValueOf(uint64(1 << 63))); err == nil {
		t.Fatal("a uint64 above the column's range was stored")
	}
	when := &field{name: "When", typ: timeType, kind: kindTime}
	if _, err := when.encode(reflect.ValueOf(time.Date(12000, 1, 1, 0, 0, 0, 0, time.UTC))); err == nil {
		t.Fatal("a year that breaks the fixed width was stored")
	}
}

type internalNote struct {
	ID    string
	Title string
}

func TestAStoreDoesNotKeepAListAlive(t *testing.T) {
	db, err := OpenFile(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := Open[internalNote](db)
	if err != nil {
		t.Fatal(err)
	}
	keep, err := store.Rows()
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if _, err := store.Rows(); err != nil {
			t.Fatal(err)
		}
	}
	runtime.GC()
	if err := store.Put(internalNote{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	if len(store.lists) != 1 {
		t.Fatalf("the store holds %d lists", len(store.lists))
	}
	if len(keep.Get()) != 1 {
		t.Fatal("the list that was kept stopped following")
	}
	runtime.KeepAlive(keep)
}

func TestIntegerRange(t *testing.T) {
	cases := []struct {
		kind      reflect.Type
		low, high int64
	}{
		{reflect.TypeFor[int8](), -128, 127},
		{reflect.TypeFor[int16](), -32768, 32767},
		{reflect.TypeFor[uint8](), 0, 255},
		{reflect.TypeFor[uint32](), 0, 1<<32 - 1},
		{reflect.TypeFor[int64](), -1 << 63, 1<<63 - 1},
		{reflect.TypeFor[uint64](), 0, 1<<63 - 1},
	}
	for _, c := range cases {
		if low, high := integerRange(c.kind); low != c.low || high != c.high {
			t.Errorf("%s: %d to %d", c.kind, low, high)
		}
	}
}
