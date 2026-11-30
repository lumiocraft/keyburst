//go:build windows

package main

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pGetGUIThreadInfo    = user32.NewProc("GetGUIThreadInfo")
	pClientToScreen      = user32.NewProc("ClientToScreen")
	pPeekMessageW        = user32.NewProc("PeekMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenuW         = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pCreateCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	pCreateDIBSection    = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap        = gdi32.NewProc("CreateBitmap")
	pSelectObject        = gdi32.NewProc("SelectObject")
	pDeleteObject        = gdi32.NewProc("DeleteObject")
	pDeleteDC            = gdi32.NewProc("DeleteDC")
	pGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW        = kernel32.NewProc("CreateMutexW")
	pGetLastError        = kernel32.NewProc("GetLastError")
	pShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wsPopup         = 0x80000000
	wsExLayered     = 0x00080000
	wsExTransparent = 0x00000020
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000

	swShowNoActivate = 4
	smXVirtScreen    = 76
	smYVirtScreen    = 77
	smCXVirtScreen   = 78
	smCYVirtScreen   = 79

	ulwAlpha    = 0x2
	acSrcOver   = 0
	acSrcAlpha  = 1
	pmRemove    = 1
	wmDestroy   = 0x0002
	wmCommand   = 0x0111
	wmRButtonUp = 0x0205
	wmLButtonUp = 0x0202
	wmApp       = 0x8000
	wmTray      = wmApp + 1
	wmQuitReq   = wmApp + 2

	nimAdd    = 0
	nimDelete = 2
	nifMsg    = 0x1
	nifIcon   = 0x2
	nifTip    = 0x4

	mfString    = 0
	mfChecked   = 0x8
	mfSeparator = 0x800
	tpbRight    = 0x0002
	tpmReturn   = 0x0100

	idPause = 1
	idQuit  = 2
	idMode  = 10 // 10.. one per mode

	hwndMessage = ^uintptr(2) // HWND_MESSAGE (-3)
	errAlready  = 183
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type size struct{ CX, CY int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type blendFunction struct {
	Op, Flags, SrcAlpha, AlphaFormat byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes, Bits  uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type guiThreadInfo struct {
	Size      uint32
	Flags     uint32
	Active    uintptr
	Focus     uintptr
	Capture   uintptr
	MenuOwner uintptr
	MoveSize  uintptr
	Caret     uintptr
	CaretRect rect
}

type iconInfo struct {
	IsIcon int32
	XHot   uint32
	YHot   uint32
	Mask   uintptr
	Color  uintptr
}

type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUIDItem        [16]byte
	BalloonIcon     uintptr
}

// app is the whole state of the running overlay.
type app struct {
	cfg     Config
	sys     *System
	paused  bool
	mode    Mode
	overlay uintptr // layered, click-through window
	ctl     uintptr // hidden message window that owns the tray icon
	icon    uintptr
	trayOK  bool

	vx, vy, vw, vh int // virtual screen

	memDC    uintptr
	dib      uintptr
	oldBmp   uintptr
	bits     []byte
	capW     int
	capH     int
	shown    bool
	wasDown  [256]bool
	quitting bool
}

var theApp *app

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func runOverlay(cfg Config) int {
	runtime.LockOSThread()
	pSetProcessDPIAware.Call()

	if !cfg.Selftest {
		name := utf16("Local\\LumioKeyburstSingleInstance")
		h, _, _ := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
		if h == 0 {
			return 1
		}
		if e, _, _ := pGetLastError.Call(); e == errAlready {
			return 0 // already running
		}
	}

	a := &app{cfg: cfg, mode: cfg.Mode, sys: NewSystem(time.Now().UnixNano(), cfg.Size)}
	theApp = a
	if !a.init() {
		return 1
	}
	defer a.cleanup()
	return a.loop()
}

func (a *app) init() bool {
	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)

	wp := syscall.NewCallback(wndProc)
	register := func(name string) *uint16 {
		cn := utf16(name)
		wc := wndClassEx{WndProc: wp, Instance: hInst, Cursor: cursor, ClassName: cn}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		return cn
	}
	ovCls := register("LumioKeyburstOverlay")
	ctlCls := register("LumioKeyburstControl")

	a.vx = int(sysMetric(smXVirtScreen))
	a.vy = int(sysMetric(smYVirtScreen))
	a.vw = int(sysMetric(smCXVirtScreen))
	a.vh = int(sysMetric(smCYVirtScreen))
	if a.vw <= 0 || a.vh <= 0 {
		return false
	}

	a.overlay, _, _ = pCreateWindowExW.Call(
		wsExLayered|wsExTransparent|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(ovCls)), uintptr(unsafe.Pointer(utf16("Lumio Keyburst"))),
		wsPopup, uintptr(a.vx), uintptr(a.vy), 1, 1, 0, 0, hInst, 0)
	if a.overlay == 0 {
		return false
	}
	a.ctl, _, _ = pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(ctlCls)), uintptr(unsafe.Pointer(utf16("Lumio Keyburst Control"))),
		0, 0, 0, 0, 0, hwndMessage, 0, hInst, 0)

	screenDC, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screenDC)
	pReleaseDC.Call(0, screenDC)
	if a.memDC == 0 {
		return false
	}
	a.ensureDIB(256, 256)
	if a.dib == 0 {
		return false
	}

	a.icon = makeIcon()
	a.addTray()
	return true
}

func sysMetric(i int) int32 {
	r, _, _ := pGetSystemMetrics.Call(uintptr(i))
	return int32(r)
}

// ensureDIB makes sure the off-screen bitmap is at least w by h.
func (a *app) ensureDIB(w, h int) {
	if a.dib != 0 && w <= a.capW && h <= a.capH {
		return
	}
	if w < a.capW {
		w = a.capW
	}
	if h < a.capH {
		h = a.capH
	}
	// grow in steps so we don't reallocate every frame
	w = (w + 127) &^ 127
	h = (h + 127) &^ 127
	if w > a.vw {
		w = a.vw
	}
	if h > a.vh {
		h = a.vh
	}
	if a.dib != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		a.dib = 0
	}
	bi := bitmapInfoHeader{Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var ptr unsafe.Pointer
	hb, _, _ := pCreateDIBSection.Call(a.memDC, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if hb == 0 || ptr == nil {
		return
	}
	a.dib = hb
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, hb)
	a.bits = unsafe.Slice((*byte)(ptr), w*h*4)
	a.capW, a.capH = w, h
}

// makeIcon draws a small heart into a 32 x 32 icon for the tray.
func makeIcon() uintptr {
	const n = 32
	sys := NewSystem(1, 1)
	sys.P = []Particle{{X: n / 2, Y: n / 2, Size: 12, Age: 1, Life: 99, Shape: Heart, Color: palette[0]}}
	buf := make([]byte, n*n*4)
	sys.Render(buf, n*4, n, n, 0, 0)

	bi := bitmapInfoHeader{Width: n, Height: -n, Planes: 1, Bits: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var ptr unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0,
		uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if color == 0 || ptr == nil {
		return 0
	}
	copy(unsafe.Slice((*byte)(ptr), n*n*4), buf)
	mask, _, _ := pCreateBitmap.Call(n, n, 1, 1, 0)
	ii := iconInfo{IsIcon: 1, Mask: mask, Color: color}
	ic, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return ic
}

func (a *app) addTray() {
	if a.ctl == 0 || a.icon == 0 {
		return
	}
	nid := notifyIconData{Hwnd: a.ctl, ID: 1, Flags: nifMsg | nifIcon | nifTip, CallbackMessage: wmTray, Icon: a.icon}
	nid.Size = uint32(unsafe.Sizeof(nid))
	tip, _ := syscall.UTF16FromString("Lumio Keyburst")
	copy(nid.Tip[:], tip)
	r, _, _ := pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	a.trayOK = r != 0
}

func (a *app) removeTray() {
	if !a.trayOK {
		return
	}
	nid := notifyIconData{Hwnd: a.ctl, ID: 1}
	nid.Size = uint32(unsafe.Sizeof(nid))
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	a.trayOK = false
}

func (a *app) cleanup() {
	a.removeTray()
	if a.dib != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
	}
	if a.memDC != 0 {
		pDeleteDC.Call(a.memDC)
	}
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
	}
	if a.overlay != 0 {
		pDestroyWindow.Call(a.overlay)
	}
	if a.ctl != 0 {
		pDestroyWindow.Call(a.ctl)
	}
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil && hwnd == a.ctl {
		switch m {
		case wmTray:
			ev := uint32(lParam & 0xFFFF)
			if ev == wmRButtonUp || ev == wmLButtonUp {
				a.showMenu()
			}
			return 0
		case wmCommand:
			id := int(wParam & 0xFFFF)
			switch {
			case id == idPause:
				a.paused = !a.paused
			case id == idQuit:
				a.quitting = true
			case id >= idMode && id < idMode+len(Modes):
				a.mode = Modes[id-idMode]
			}
			return 0
		case wmQuitReq:
			a.quitting = true
			return 0
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	label := "Pause bursts"
	if a.paused {
		label = "Resume bursts"
	}
	pAppendMenuW.Call(menu, mfString, idPause, uintptr(unsafe.Pointer(utf16(label))))
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	for i, m := range Modes {
		flags := uintptr(mfString)
		if m == a.mode {
			flags |= mfChecked
		}
		title := string(m)
		title = string(title[0]-32) + title[1:]
		pAppendMenuW.Call(menu, flags, uintptr(idMode+i), uintptr(unsafe.Pointer(utf16(title))))
	}
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	pAppendMenuW.Call(menu, mfString, idQuit, uintptr(unsafe.Pointer(utf16("Quit"))))

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	// The menu closes on its own only if our window is in the foreground.
	pSetForegroundWindow.Call(a.ctl)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturn|tpbRight, uintptr(pt.X), uintptr(pt.Y), 0, a.ctl, 0)
	pPostMessageW.Call(a.ctl, 0, 0, 0) // documented fix so the menu dismisses cleanly
	if cmd != 0 {
		pPostMessageW.Call(a.ctl, wmCommand, cmd, 0)
	}
}

// emitPos is where a burst appears for the current keystroke.
func (a *app) emitPos() (float32, float32) {
	if a.cfg.At != "mouse" {
		gi := guiThreadInfo{}
		gi.Size = uint32(unsafe.Sizeof(gi))
		if r, _, _ := pGetGUIThreadInfo.Call(0, uintptr(unsafe.Pointer(&gi))); r != 0 && gi.Caret != 0 {
			pt := point{gi.CaretRect.Left, gi.CaretRect.Top}
			r2, _, _ := pClientToScreen.Call(gi.Caret, uintptr(unsafe.Pointer(&pt)))
			if r2 != 0 && (gi.CaretRect.Right > gi.CaretRect.Left || gi.CaretRect.Bottom > gi.CaretRect.Top) {
				return float32(pt.X), float32(pt.Y)
			}
		}
	}
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return float32(pt.X), float32(pt.Y)
}

func skipKey(vk int) bool {
	switch {
	case vk >= 0x01 && vk <= 0x07: // mouse buttons
		return true
	case vk >= 0x10 && vk <= 0x12: // shift, ctrl, alt
		return true
	case vk == 0x5B || vk == 0x5C || vk == 0x14: // windows keys, caps lock
		return true
	case vk >= 0xA0 && vk <= 0xA5:
		return true
	}
	return false
}

// pollKeys finds keys that went down since the last poll. It only looks at
// whether a key is down, never which character it types, and stores nothing.
func (a *app) pollKeys() (pressed, big int) {
	for vk := 0x08; vk < 0xFF; vk++ {
		if skipKey(vk) {
			continue
		}
		r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
		down := r&0x8000 != 0
		if down && !a.wasDown[vk] {
			pressed++
			if vk == 0x0D || vk == 0x20 { // enter, space
				big++
			}
		}
		a.wasDown[vk] = down
	}
	return
}

// quitHotkey is Ctrl + Shift + Alt + Q, a way out if the tray icon is hidden.
func (a *app) quitHotkey() bool {
	down := func(vk uintptr) bool {
		r, _, _ := pGetAsyncKeyState.Call(vk)
		return r&0x8000 != 0
	}
	return down(0x11) && down(0x10) && down(0x12) && down('Q')
}

func (a *app) loop() int {
	last := time.Now()
	frames := 0
	var m msg
	for !a.quitting {
		for {
			r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
			if r == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		if a.quitHotkey() {
			break
		}
		now := time.Now()
		dt := float32(now.Sub(last).Seconds())
		last = now

		if a.cfg.Selftest {
			if frames%5 == 0 {
				x, y := float32(a.vx+a.vw/2), float32(a.vy+a.vh/2)
				a.sys.Emit(x, y, a.mode, BurstBig)
			}
		} else if !a.paused {
			if n, big := a.pollKeys(); n > 0 {
				x, y := a.emitPos()
				for i := 0; i < n && i < 4; i++ {
					kind := BurstKey
					if i < big {
						kind = BurstBig
					}
					a.sys.Emit(x+float32(i*10), y, a.mode, kind)
				}
			}
		} else {
			a.pollKeys() // keep edge state fresh while paused
			a.sys.P = a.sys.P[:0]
		}

		a.sys.Step(dt)
		if !a.draw() {
			if a.cfg.Selftest {
				return 3
			}
		}
		frames++
		if a.cfg.Selftest && frames >= 40 {
			return 0
		}
		if a.sys.Alive() {
			time.Sleep(15 * time.Millisecond)
		} else {
			time.Sleep(20 * time.Millisecond)
		}
	}
	return 0
}

// draw paints the current particles. It shrinks the window to the area that
// has particles in it, so a quiet overlay costs almost nothing.
func (a *app) draw() bool {
	x0, y0, x1, y1, ok := a.sys.Bounds()
	if !ok {
		if a.shown {
			pShowWindow.Call(a.overlay, 0) // SW_HIDE
			a.shown = false
		}
		return true
	}
	if x0 < a.vx {
		x0 = a.vx
	}
	if y0 < a.vy {
		y0 = a.vy
	}
	if x1 > a.vx+a.vw {
		x1 = a.vx + a.vw
	}
	if y1 > a.vy+a.vh {
		y1 = a.vy + a.vh
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		if a.shown {
			pShowWindow.Call(a.overlay, 0)
			a.shown = false
		}
		return true
	}
	a.ensureDIB(w, h)
	if a.dib == 0 || w > a.capW || h > a.capH {
		return false
	}
	stride := a.capW * 4
	for y := 0; y < h; y++ {
		row := a.bits[y*stride : y*stride+w*4]
		for i := range row {
			row[i] = 0
		}
	}
	a.sys.Render(a.bits, stride, w, h, x0, y0)

	dst := point{int32(x0), int32(y0)}
	sz := size{int32(w), int32(h)}
	src := point{0, 0}
	bf := blendFunction{Op: acSrcOver, SrcAlpha: 255, Flags: 0, AlphaFormat: acSrcAlpha}
	r, _, _ := pUpdateLayeredWindow.Call(a.overlay, 0,
		uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)),
		a.memDC, uintptr(unsafe.Pointer(&src)), 0,
		uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	if !a.shown {
		pShowWindow.Call(a.overlay, swShowNoActivate)
		a.shown = true
	}
	return r != 0
}
