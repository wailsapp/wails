package application

import "testing"

func TestAnEditMenuReachesContentAndNotAWebPage(t *testing.T) {
	var got []EditAction
	window := &WebviewWindow{options: WebviewWindowOptions{NativeContent: &NativeContentOptions{
		Edit: func(action EditAction) bool { got = append(got, action); return true },
	}}}
	for _, action := range []EditAction{EditCut, EditCopy, EditPaste, EditSelectAll, EditUndo, EditRedo, EditDelete} {
		if !window.editContent(action) {
			t.Fatalf("%v went on to a web page", action)
		}
	}
	if len(got) != 7 {
		t.Fatalf("content heard %v", got)
	}
}

func TestContentWithoutEditStillKeepsTheCommandFromTheWebPage(t *testing.T) {
	window := &WebviewWindow{options: WebviewWindowOptions{NativeContent: &NativeContentOptions{}}}
	if !window.editContent(EditCopy) {
		t.Fatal("a window with no web page tried to use one")
	}
}

func TestAWebWindowKeepsItsEditCommands(t *testing.T) {
	if (&WebviewWindow{}).editContent(EditCopy) {
		t.Fatal("a web page lost its Edit menu")
	}
}
