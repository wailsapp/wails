//go:build windows && amd64

package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	win "golang.org/x/sys/windows"
	"unsafe"
)

var (
	iidSelection     = win.GUID{Data1: 0xfb8b03af, Data2: 0x3bdf, Data3: 0x48d4, Data4: [8]byte{0xbd, 0x36, 0x1a, 0x65, 0x79, 0x3b, 0xe1, 0x68}}
	iidSelectionItem = win.GUID{Data1: 0x2acad808, Data2: 0xb2d4, Data3: 0x452d, Data4: [8]byte{0xa4, 0x07, 0x91, 0xff, 0x1a, 0xd1, 0x67, 0xb2}}
	iidGrid          = win.GUID{Data1: 0xb17d6187, Data2: 0x0907, Data3: 0x464b, Data4: [8]byte{0xa1, 0x68, 0x0e, 0xf1, 0x7a, 0x15, 0x72, 0xb1}}
	iidGridItem      = win.GUID{Data1: 0xd02541f1, Data2: 0xfb81, Data3: 0x4d64, Data4: [8]byte{0xae, 0x32, 0xf5, 0x20, 0xf8, 0xa6, 0xdb, 0xd1}}
)

func selectionContainer(role fluidui.AccessibilityRole) bool {
	switch role {
	case fluidui.AccessibilityList, fluidui.AccessibilityListBox, fluidui.AccessibilityTree, fluidui.AccessibilityTable, fluidui.AccessibilityGrid, fluidui.AccessibilityTabList, fluidui.AccessibilityRadioGroup:
		return true
	}
	return false
}
func comSelection(this, out uintptr) uintptr {
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		var values []uintptr
		s := e.native.owner.snapshot
		for i := range s.order {
			id := s.order[i].ID
			if s.order[i].Selected == fluidui.AccessibilityTrue && containerFor(e.native.elements[id], false) == e.id {
				values = append(values, e.native.elements[id].address(simpleInterface))
			}
		}
		return putUnknownArray(out, values)
	})
}
func selectionFlag(this, out uintptr, required bool) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		value := n.MultiSelectable
		if required {
			value = n.SelectionRequired
		}
		*(*int32)(unsafe.Pointer(out)) = 0
		if value {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}
func comMultiple(this, out uintptr) uintptr          { return selectionFlag(this, out, false) }
func comSelectionRequired(this, out uintptr) uintptr { return selectionFlag(this, out, true) }
func comSelectItem(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Disabled {
			return uiaNotEnabled
		}
		if n.Selected == fluidui.AccessibilityTrue {
			return sOK
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySelect})
	})
}
func comRemoveItem(this uintptr) uintptr {
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if n.Selected != fluidui.AccessibilityTrue {
			return sOK
		}
		return queueCommand(e, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityDeselect})
	})
}
func comSelected(this, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		*(*int32)(unsafe.Pointer(out)) = 0
		if n.Selected == fluidui.AccessibilityTrue {
			*(*int32)(unsafe.Pointer(out)) = 1
		}
		return sOK
	})
}
func containerFor(e *element, grid bool) fluidui.AccessibilityID {
	s := e.native.owner.snapshot
	for parent := s.node(e.id).Parent; parent != 0; parent = s.node(parent).Parent {
		role := s.node(parent).Role
		if grid {
			if role == fluidui.AccessibilityTable || role == fluidui.AccessibilityGrid {
				return parent
			}
		} else if selectionContainer(role) {
			return parent
		}
	}
	return 0
}
func nativeContainer(this, out uintptr, grid bool) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, _ fluidui.AccessibilityNode) uintptr {
		id := containerFor(e, grid)
		if id != 0 {
			parent := e.native.elements[id]
			parent.addRef()
			*(*uintptr)(unsafe.Pointer(out)) = parent.address(simpleInterface)
		}
		return sOK
	})
}
func comSelectionContainer(this, out uintptr) uintptr { return nativeContainer(this, out, false) }
func comGridContainer(this, out uintptr) uintptr      { return nativeContainer(this, out, true) }
func comGridItem(this, row, column, out uintptr) uintptr {
	if out == 0 {
		return ePointer
	}
	*(*uintptr)(unsafe.Pointer(out)) = 0
	return withElement(this, func(e *element, n fluidui.AccessibilityNode) uintptr {
		if int32(row) < 0 || int32(column) < 0 || int(row) >= n.RowCount || int(column) >= n.ColumnCount {
			return eInvalidArg
		}
		s := e.native.owner.snapshot
		for i := range s.order {
			cell := &s.order[i]
			id := cell.ID
			if cell.Role == fluidui.AccessibilityCell && cell.RowIndex == int(row) && cell.ColumnIndex == int(column) && containerFor(e.native.elements[id], true) == e.id {
				target := e.native.elements[id]
				target.addRef()
				*(*uintptr)(unsafe.Pointer(out)) = target.address(simpleInterface)
				return sOK
			}
		}
		// Cells on another page are reached through the exposed page controls.
		return uiaUnavailable
	})
}
func gridNumber(this, out uintptr, which int) uintptr {
	if out == 0 {
		return ePointer
	}
	return withElement(this, func(_ *element, n fluidui.AccessibilityNode) uintptr {
		value := 1
		switch which {
		case 0:
			value = n.RowCount
		case 1:
			value = n.ColumnCount
		case 2:
			value = n.RowIndex
		case 3:
			value = n.ColumnIndex
		}
		*(*int32)(unsafe.Pointer(out)) = int32(value)
		return sOK
	})
}
func comRows(this, out uintptr) uintptr    { return gridNumber(this, out, 0) }
func comColumns(this, out uintptr) uintptr { return gridNumber(this, out, 1) }
func comRow(this, out uintptr) uintptr     { return gridNumber(this, out, 2) }
func comColumn(this, out uintptr) uintptr  { return gridNumber(this, out, 3) }
func comSpan(this, out uintptr) uintptr    { return gridNumber(this, out, 4) }
