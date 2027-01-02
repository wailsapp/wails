//go:build windows

/*
 * Copyright (C) 2019 The Winc Authors. All Rights Reserved.
 * Copyright (C) 2010-2012 The W32 Authors. All Rights Reserved.
 */
package w32

import (
	"unsafe"
)

var (
	modgdi32 = lazyDLL{name: "gdi32.dll"}

	procGetDeviceCaps             = lazyProc{dll: &modgdi32, name: "GetDeviceCaps"}
	procDeleteObject              = lazyProc{dll: &modgdi32, name: "DeleteObject"}
	procCreateRectRgn             = lazyProc{dll: &modgdi32, name: "CreateRectRgn"}
	procCombineRgn                = lazyProc{dll: &modgdi32, name: "CombineRgn"}
	procCreateFontIndirect        = lazyProc{dll: &modgdi32, name: "CreateFontIndirectW"}
	procAbortDoc                  = lazyProc{dll: &modgdi32, name: "AbortDoc"}
	procBitBlt                    = lazyProc{dll: &modgdi32, name: "BitBlt"}
	procPatBlt                    = lazyProc{dll: &modgdi32, name: "PatBlt"}
	procCloseEnhMetaFile          = lazyProc{dll: &modgdi32, name: "CloseEnhMetaFile"}
	procCopyEnhMetaFile           = lazyProc{dll: &modgdi32, name: "CopyEnhMetaFileW"}
	procCreateBrushIndirect       = lazyProc{dll: &modgdi32, name: "CreateBrushIndirect"}
	procCreateCompatibleDC        = lazyProc{dll: &modgdi32, name: "CreateCompatibleDC"}
	procCreateDC                  = lazyProc{dll: &modgdi32, name: "CreateDCW"}
	procCreateDIBSection          = lazyProc{dll: &modgdi32, name: "CreateDIBSection"}
	procCreateEnhMetaFile         = lazyProc{dll: &modgdi32, name: "CreateEnhMetaFileW"}
	procCreateIC                  = lazyProc{dll: &modgdi32, name: "CreateICW"}
	procDeleteDC                  = lazyProc{dll: &modgdi32, name: "DeleteDC"}
	procDeleteEnhMetaFile         = lazyProc{dll: &modgdi32, name: "DeleteEnhMetaFile"}
	procEllipse                   = lazyProc{dll: &modgdi32, name: "Ellipse"}
	procEndDoc                    = lazyProc{dll: &modgdi32, name: "EndDoc"}
	procEndPage                   = lazyProc{dll: &modgdi32, name: "EndPage"}
	procExtCreatePen              = lazyProc{dll: &modgdi32, name: "ExtCreatePen"}
	procGetEnhMetaFile            = lazyProc{dll: &modgdi32, name: "GetEnhMetaFileW"}
	procGetEnhMetaFileHeader      = lazyProc{dll: &modgdi32, name: "GetEnhMetaFileHeader"}
	procGetObject                 = lazyProc{dll: &modgdi32, name: "GetObjectW"}
	procGetStockObject            = lazyProc{dll: &modgdi32, name: "GetStockObject"}
	procGetTextExtentExPoint      = lazyProc{dll: &modgdi32, name: "GetTextExtentExPointW"}
	procGetTextExtentPoint32      = lazyProc{dll: &modgdi32, name: "GetTextExtentPoint32W"}
	procGetTextMetrics            = lazyProc{dll: &modgdi32, name: "GetTextMetricsW"}
	procLineTo                    = lazyProc{dll: &modgdi32, name: "LineTo"}
	procMoveToEx                  = lazyProc{dll: &modgdi32, name: "MoveToEx"}
	procPlayEnhMetaFile           = lazyProc{dll: &modgdi32, name: "PlayEnhMetaFile"}
	procRectangle                 = lazyProc{dll: &modgdi32, name: "Rectangle"}
	procResetDC                   = lazyProc{dll: &modgdi32, name: "ResetDCW"}
	procSelectObject              = lazyProc{dll: &modgdi32, name: "SelectObject"}
	procSetBkMode                 = lazyProc{dll: &modgdi32, name: "SetBkMode"}
	procSetBrushOrgEx             = lazyProc{dll: &modgdi32, name: "SetBrushOrgEx"}
	procSetStretchBltMode         = lazyProc{dll: &modgdi32, name: "SetStretchBltMode"}
	procSetTextColor              = lazyProc{dll: &modgdi32, name: "SetTextColor"}
	procGetTextColor              = lazyProc{dll: &modgdi32, name: "GetTextColor"}
	procGetObjectType             = lazyProc{dll: &modgdi32, name: "GetObjectType"}
	procSetBkColor                = lazyProc{dll: &modgdi32, name: "SetBkColor"}
	procStartDoc                  = lazyProc{dll: &modgdi32, name: "StartDocW"}
	procStartPage                 = lazyProc{dll: &modgdi32, name: "StartPage"}
	procStretchBlt                = lazyProc{dll: &modgdi32, name: "StretchBlt"}
	procSetDIBitsToDevice         = lazyProc{dll: &modgdi32, name: "SetDIBitsToDevice"}
	procChoosePixelFormat         = lazyProc{dll: &modgdi32, name: "ChoosePixelFormat"}
	procDescribePixelFormat       = lazyProc{dll: &modgdi32, name: "DescribePixelFormat"}
	procGetEnhMetaFilePixelFormat = lazyProc{dll: &modgdi32, name: "GetEnhMetaFilePixelFormat"}
	procGetPixelFormat            = lazyProc{dll: &modgdi32, name: "GetPixelFormat"}
	procSetPixelFormat            = lazyProc{dll: &modgdi32, name: "SetPixelFormat"}
	procSwapBuffers               = lazyProc{dll: &modgdi32, name: "SwapBuffers"}
	procSaveDC                    = lazyProc{dll: &modgdi32, name: "SaveDC"}
	procRestoreDC                 = lazyProc{dll: &modgdi32, name: "RestoreDC"}
	procSelectClipRgn             = lazyProc{dll: &modgdi32, name: "SelectClipRgn"}
	procExcludeClipRect           = lazyProc{dll: &modgdi32, name: "ExcludeClipRect"}
	procExtTextOut                = lazyProc{dll: &modgdi32, name: "ExtTextOutW"}
)

func GetDeviceCaps(hdc HDC, index int) int {
	ret, _, _ := procGetDeviceCaps.Call(
		uintptr(hdc),
		uintptr(index))

	return int(ret)
}

// RGN_OR is the union of two regions, for CombineRgn.
const RGN_OR = 2

// CreateRectRgn makes a rectangular region. Free it with DeleteObject.
func CreateRectRgn(left, top, right, bottom int32) HRGN {
	ret, _, _ := procCreateRectRgn.Call(uintptr(left), uintptr(top), uintptr(right), uintptr(bottom))
	return HRGN(ret)
}

// CombineRgn sets destination to source1 and source2 combined by mode.
func CombineRgn(destination, source1, source2 HRGN, mode int) int {
	ret, _, _ := procCombineRgn.Call(uintptr(destination), uintptr(source1), uintptr(source2), uintptr(mode))
	return int(ret)
}

func DeleteObject(hObject HGDIOBJ) bool {
	ret, _, _ := procDeleteObject.Call(
		uintptr(hObject))

	return ret != 0
}

func CreateFontIndirect(logFont *LOGFONT) HFONT {
	ret, _, _ := procCreateFontIndirect.Call(
		uintptr(unsafe.Pointer(logFont)))

	return HFONT(ret)
}

func AbortDoc(hdc HDC) int {
	ret, _, _ := procAbortDoc.Call(
		uintptr(hdc))

	return int(ret)
}

func BitBlt(hdcDest HDC, nXDest, nYDest, nWidth, nHeight int, hdcSrc HDC, nXSrc, nYSrc int, dwRop uint) {
	ret, _, _ := procBitBlt.Call(
		uintptr(hdcDest),
		uintptr(nXDest),
		uintptr(nYDest),
		uintptr(nWidth),
		uintptr(nHeight),
		uintptr(hdcSrc),
		uintptr(nXSrc),
		uintptr(nYSrc),
		uintptr(dwRop))

	if ret == 0 {
		panic("BitBlt failed")
	}
}

func PatBlt(hdc HDC, nXLeft, nYLeft, nWidth, nHeight int, dwRop uint) {
	ret, _, _ := procPatBlt.Call(
		uintptr(hdc),
		uintptr(nXLeft),
		uintptr(nYLeft),
		uintptr(nWidth),
		uintptr(nHeight),
		uintptr(dwRop))

	if ret == 0 {
		panic("PatBlt failed")
	}
}

func CloseEnhMetaFile(hdc HDC) HENHMETAFILE {
	ret, _, _ := procCloseEnhMetaFile.Call(
		uintptr(hdc))

	return HENHMETAFILE(ret)
}

func CopyEnhMetaFile(hemfSrc HENHMETAFILE, lpszFile *uint16) HENHMETAFILE {
	ret, _, _ := procCopyEnhMetaFile.Call(
		uintptr(hemfSrc),
		uintptr(unsafe.Pointer(lpszFile)))

	return HENHMETAFILE(ret)
}

func CreateBrushIndirect(lplb *LOGBRUSH) HBRUSH {
	ret, _, _ := procCreateBrushIndirect.Call(
		uintptr(unsafe.Pointer(lplb)))

	return HBRUSH(ret)
}

func CreateCompatibleDC(hdc HDC) HDC {
	ret, _, _ := procCreateCompatibleDC.Call(
		uintptr(hdc))

	if ret == 0 {
		panic("Create compatible DC failed")
	}

	return HDC(ret)
}

func CreateDC(lpszDriver, lpszDevice, lpszOutput *uint16, lpInitData *DEVMODE) HDC {
	ret, _, _ := procCreateDC.Call(
		uintptr(unsafe.Pointer(lpszDriver)),
		uintptr(unsafe.Pointer(lpszDevice)),
		uintptr(unsafe.Pointer(lpszOutput)),
		uintptr(unsafe.Pointer(lpInitData)))

	return HDC(ret)
}

func CreateDIBSection(hdc HDC, pbmi *BITMAPINFO, iUsage uint, ppvBits *unsafe.Pointer, hSection HANDLE, dwOffset uint) HBITMAP {
	ret, _, _ := procCreateDIBSection.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(pbmi)),
		uintptr(iUsage),
		uintptr(unsafe.Pointer(ppvBits)),
		uintptr(hSection),
		uintptr(dwOffset))

	return HBITMAP(ret)
}

func CreateEnhMetaFile(hdcRef HDC, lpFilename *uint16, lpRect *RECT, lpDescription *uint16) HDC {
	ret, _, _ := procCreateEnhMetaFile.Call(
		uintptr(hdcRef),
		uintptr(unsafe.Pointer(lpFilename)),
		uintptr(unsafe.Pointer(lpRect)),
		uintptr(unsafe.Pointer(lpDescription)))

	return HDC(ret)
}

func CreateIC(lpszDriver, lpszDevice, lpszOutput *uint16, lpdvmInit *DEVMODE) HDC {
	ret, _, _ := procCreateIC.Call(
		uintptr(unsafe.Pointer(lpszDriver)),
		uintptr(unsafe.Pointer(lpszDevice)),
		uintptr(unsafe.Pointer(lpszOutput)),
		uintptr(unsafe.Pointer(lpdvmInit)))

	return HDC(ret)
}

func DeleteDC(hdc HDC) bool {
	ret, _, _ := procDeleteDC.Call(
		uintptr(hdc))

	return ret != 0
}

func DeleteEnhMetaFile(hemf HENHMETAFILE) bool {
	ret, _, _ := procDeleteEnhMetaFile.Call(
		uintptr(hemf))

	return ret != 0
}

func Ellipse(hdc HDC, nLeftRect, nTopRect, nRightRect, nBottomRect int32) bool {
	ret, _, _ := procEllipse.Call(
		uintptr(hdc),
		uintptr(nLeftRect),
		uintptr(nTopRect),
		uintptr(nRightRect),
		uintptr(nBottomRect))

	return ret != 0
}

func EndDoc(hdc HDC) int {
	ret, _, _ := procEndDoc.Call(
		uintptr(hdc))

	return int(ret)
}

func EndPage(hdc HDC) int {
	ret, _, _ := procEndPage.Call(
		uintptr(hdc))

	return int(ret)
}

func ExtCreatePen(dwPenStyle, dwWidth uint, lplb *LOGBRUSH, dwStyleCount uint, lpStyle *uint) HPEN {
	ret, _, _ := procExtCreatePen.Call(
		uintptr(dwPenStyle),
		uintptr(dwWidth),
		uintptr(unsafe.Pointer(lplb)),
		uintptr(dwStyleCount),
		uintptr(unsafe.Pointer(lpStyle)))

	return HPEN(ret)
}

func GetEnhMetaFile(lpszMetaFile *uint16) HENHMETAFILE {
	ret, _, _ := procGetEnhMetaFile.Call(
		uintptr(unsafe.Pointer(lpszMetaFile)))

	return HENHMETAFILE(ret)
}

func GetEnhMetaFileHeader(hemf HENHMETAFILE, cbBuffer uint, lpemh *ENHMETAHEADER) uint {
	ret, _, _ := procGetEnhMetaFileHeader.Call(
		uintptr(hemf),
		uintptr(cbBuffer),
		uintptr(unsafe.Pointer(lpemh)))

	return uint(ret)
}

func GetObject(hgdiobj HGDIOBJ, cbBuffer uintptr, lpvObject unsafe.Pointer) int {
	ret, _, _ := procGetObject.Call(
		uintptr(hgdiobj),
		uintptr(cbBuffer),
		uintptr(lpvObject))

	return int(ret)
}

// GetStockObject retrieves a handle to one of the predefined stock GDI objects.
func GetStockObject(fnObject int) HGDIOBJ {
	ret, _, _ := procGetStockObject.Call(
		uintptr(fnObject))

	return HGDIOBJ(ret)
}

func GetTextExtentExPoint(hdc HDC, lpszStr *uint16, cchString, nMaxExtent int, lpnFit, alpDx *int, lpSize *SIZE) bool {
	ret, _, _ := procGetTextExtentExPoint.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(lpszStr)),
		uintptr(cchString),
		uintptr(nMaxExtent),
		uintptr(unsafe.Pointer(lpnFit)),
		uintptr(unsafe.Pointer(alpDx)),
		uintptr(unsafe.Pointer(lpSize)))

	return ret != 0
}

func GetTextExtentPoint32(hdc HDC, lpString *uint16, c int, lpSize *SIZE) bool {
	ret, _, _ := procGetTextExtentPoint32.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(lpString)),
		uintptr(c),
		uintptr(unsafe.Pointer(lpSize)))

	return ret != 0
}

func GetTextMetrics(hdc HDC, lptm *TEXTMETRIC) bool {
	ret, _, _ := procGetTextMetrics.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(lptm)))

	return ret != 0
}

func LineTo(hdc HDC, nXEnd, nYEnd int32) bool {
	ret, _, _ := procLineTo.Call(
		uintptr(hdc),
		uintptr(nXEnd),
		uintptr(nYEnd))

	return ret != 0
}

func MoveToEx(hdc HDC, x, y int, lpPoint *POINT) bool {
	ret, _, _ := procMoveToEx.Call(
		uintptr(hdc),
		uintptr(x),
		uintptr(y),
		uintptr(unsafe.Pointer(lpPoint)))

	return ret != 0
}

func PlayEnhMetaFile(hdc HDC, hemf HENHMETAFILE, lpRect *RECT) bool {
	ret, _, _ := procPlayEnhMetaFile.Call(
		uintptr(hdc),
		uintptr(hemf),
		uintptr(unsafe.Pointer(lpRect)))

	return ret != 0
}

func Rectangle(hdc HDC, nLeftRect, nTopRect, nRightRect, nBottomRect int32) bool {
	ret, _, _ := procRectangle.Call(
		uintptr(hdc),
		uintptr(nLeftRect),
		uintptr(nTopRect),
		uintptr(nRightRect),
		uintptr(nBottomRect))

	return ret != 0
}

func ResetDC(hdc HDC, lpInitData *DEVMODE) HDC {
	ret, _, _ := procResetDC.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(lpInitData)))

	return HDC(ret)
}

func SelectObject(hdc HDC, hgdiobj HGDIOBJ) HGDIOBJ {
	ret, _, _ := procSelectObject.Call(
		uintptr(hdc),
		uintptr(hgdiobj))

	if ret == 0 {
		panic("SelectObject failed")
	}

	return HGDIOBJ(ret)
}

func SetBkMode(hdc HDC, iBkMode int) int {
	ret, _, _ := procSetBkMode.Call(
		uintptr(hdc),
		uintptr(iBkMode))

	if ret == 0 {
		panic("SetBkMode failed")
	}

	return int(ret)
}

// TrySetBkMode sets the background mode of a device context and reports
// whether it worked. Window procedures use it instead of SetBkMode, which
// panics on failure (#6311).
func TrySetBkMode(hdc HDC, iBkMode int) bool {
	ret, _, _ := procSetBkMode.Call(uintptr(hdc), uintptr(iBkMode))
	return ret != 0
}

func SetBrushOrgEx(hdc HDC, nXOrg, nYOrg int, lppt *POINT) bool {
	ret, _, _ := procSetBrushOrgEx.Call(
		uintptr(hdc),
		uintptr(nXOrg),
		uintptr(nYOrg),
		uintptr(unsafe.Pointer(lppt)))

	return ret != 0
}

func SetStretchBltMode(hdc HDC, iStretchMode int) int {
	ret, _, _ := procSetStretchBltMode.Call(
		uintptr(hdc),
		uintptr(iStretchMode))

	return int(ret)
}

func SetTextColor(hdc HDC, crColor COLORREF) COLORREF {
	ret, _, _ := procSetTextColor.Call(
		uintptr(hdc),
		uintptr(crColor))

	if ret == CLR_INVALID {
		panic("SetTextColor failed")
	}

	return COLORREF(ret)
}

// TrySetTextColor sets the text colour of a device context and reports
// whether it worked. Window procedures use it instead of SetTextColor, which
// panics on failure: a failed paint must never take the whole app down
// (#6311).
func TrySetTextColor(hdc HDC, crColor COLORREF) bool {
	ret, _, _ := procSetTextColor.Call(uintptr(hdc), uintptr(crColor))
	// COLORREF is a 32-bit value returned in EAX; the upper half of the
	// register is not defined, so compare only the low 32 bits.
	if uint32(ret) != CLR_INVALID {
		return true
	}
	// CLR_INVALID is the failure value, but it is also what the call returns
	// when the DC's previous text colour was CLR_INVALID. Read the colour back
	// to tell the two apart: on a real failure it will not have changed.
	cur, _, _ := procGetTextColor.Call(uintptr(hdc))
	return uint32(cur) == uint32(crColor)
}

// IsValidDC reports whether hdc is a device context GDI recognises
// (GetObjectType returns 0 for anything else).
func IsValidDC(hdc HDC) bool {
	if hdc == 0 {
		return false
	}
	ret, _, _ := procGetObjectType.Call(uintptr(hdc))
	switch ret {
	case 3, 4, 10, 12: // OBJ_DC, OBJ_METADC, OBJ_MEMDC, OBJ_ENHMETADC
		return true
	}
	return false
}

func SetBkColor(hdc HDC, crColor COLORREF) COLORREF {
	ret, _, _ := procSetBkColor.Call(
		uintptr(hdc),
		uintptr(crColor))

	if ret == CLR_INVALID {
		panic("SetBkColor failed")
	}

	return COLORREF(ret)
}

func StartDoc(hdc HDC, lpdi *DOCINFO) int {
	ret, _, _ := procStartDoc.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(lpdi)))

	return int(ret)
}

func StartPage(hdc HDC) int {
	ret, _, _ := procStartPage.Call(
		uintptr(hdc))

	return int(ret)
}

func StretchBlt(hdcDest HDC, nXOriginDest, nYOriginDest, nWidthDest, nHeightDest int, hdcSrc HDC, nXOriginSrc, nYOriginSrc, nWidthSrc, nHeightSrc int, dwRop uint) {
	ret, _, _ := procStretchBlt.Call(
		uintptr(hdcDest),
		uintptr(nXOriginDest),
		uintptr(nYOriginDest),
		uintptr(nWidthDest),
		uintptr(nHeightDest),
		uintptr(hdcSrc),
		uintptr(nXOriginSrc),
		uintptr(nYOriginSrc),
		uintptr(nWidthSrc),
		uintptr(nHeightSrc),
		uintptr(dwRop))

	if ret == 0 {
		panic("StretchBlt failed")
	}
}

func SetDIBitsToDevice(hdc HDC, xDest, yDest, dwWidth, dwHeight, xSrc, ySrc int, uStartScan, cScanLines uint, lpvBits []byte, lpbmi *BITMAPINFO, fuColorUse uint) int {
	ret, _, _ := procSetDIBitsToDevice.Call(
		uintptr(hdc),
		uintptr(xDest),
		uintptr(yDest),
		uintptr(dwWidth),
		uintptr(dwHeight),
		uintptr(xSrc),
		uintptr(ySrc),
		uintptr(uStartScan),
		uintptr(cScanLines),
		uintptr(unsafe.Pointer(&lpvBits[0])),
		uintptr(unsafe.Pointer(lpbmi)),
		uintptr(fuColorUse))

	return int(ret)
}

func ChoosePixelFormat(hdc HDC, pfd *PIXELFORMATDESCRIPTOR) int {
	ret, _, _ := procChoosePixelFormat.Call(
		uintptr(hdc),
		uintptr(unsafe.Pointer(pfd)),
	)
	return int(ret)
}

func DescribePixelFormat(hdc HDC, iPixelFormat int, nBytes uint, pfd *PIXELFORMATDESCRIPTOR) int {
	ret, _, _ := procDescribePixelFormat.Call(
		uintptr(hdc),
		uintptr(iPixelFormat),
		uintptr(nBytes),
		uintptr(unsafe.Pointer(pfd)),
	)
	return int(ret)
}

func GetEnhMetaFilePixelFormat(hemf HENHMETAFILE, cbBuffer uint32, pfd *PIXELFORMATDESCRIPTOR) uint {
	ret, _, _ := procGetEnhMetaFilePixelFormat.Call(
		uintptr(hemf),
		uintptr(cbBuffer),
		uintptr(unsafe.Pointer(pfd)),
	)
	return uint(ret)
}

func GetPixelFormat(hdc HDC) int {
	ret, _, _ := procGetPixelFormat.Call(
		uintptr(hdc),
	)
	return int(ret)
}

func SetPixelFormat(hdc HDC, iPixelFormat int, pfd *PIXELFORMATDESCRIPTOR) bool {
	ret, _, _ := procSetPixelFormat.Call(
		uintptr(hdc),
		uintptr(iPixelFormat),
		uintptr(unsafe.Pointer(pfd)),
	)
	return ret == TRUE
}

func SwapBuffers(hdc HDC) bool {
	ret, _, _ := procSwapBuffers.Call(uintptr(hdc))
	return ret == TRUE
}

func SaveDC(hdc HDC) int {
	ret, _, _ := procSaveDC.Call(uintptr(hdc))
	return int(ret)
}

func RestoreDC(hdc HDC, nSavedDC int) bool {
	ret, _, _ := procRestoreDC.Call(
		uintptr(hdc),
		uintptr(nSavedDC))
	return ret != 0
}

func SelectClipRgn(hdc HDC, hrgn HRGN) int {
	ret, _, _ := procSelectClipRgn.Call(
		uintptr(hdc),
		uintptr(hrgn))
	return int(ret)
}

func ExcludeClipRect(hdc HDC, left, top, right, bottom int32) int {
	ret, _, _ := procExcludeClipRect.Call(
		uintptr(hdc),
		uintptr(left),
		uintptr(top),
		uintptr(right),
		uintptr(bottom))
	return int(ret)
}

func ExtTextOut(hdc HDC, x, y int32, fuOptions uint32, lprc *RECT, lpString *uint16, cbCount uint32, lpDx *int) bool {
	var rectPtr uintptr
	if lprc != nil {
		rectPtr = uintptr(unsafe.Pointer(lprc))
	}
	var dxPtr uintptr
	if lpDx != nil {
		dxPtr = uintptr(unsafe.Pointer(lpDx))
	}
	ret, _, _ := procExtTextOut.Call(
		uintptr(hdc),
		uintptr(x),
		uintptr(y),
		uintptr(fuOptions),
		rectPtr,
		uintptr(unsafe.Pointer(lpString)),
		uintptr(cbCount),
		dxPtr)
	return ret != 0
}
