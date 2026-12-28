package main

import (
	"heomay/internal/telex"
	"unsafe"

	"golang.org/x/sys/windows"
)

// listen puts an ear at the window: the letting go of a hidden key is only told there.
func listen(t *telex.Keys) {
	const (
		keyDown, keyUp, char, sysDown = 0x100, 0x101, 0x102, 0x104
		killFocus, click              = 0x008, 0x201
		wndProc                       = ^uintptr(3) // GWLP_WNDPROC, -4
	)
	w := ours()
	if w == 0 {
		return
	}
	call := user.NewProc("CallWindowProcW")
	var old uintptr
	old, _, _ = user.NewProc("GetWindowLongPtrW").Call(w, wndProc)
	user.NewProc("SetWindowLongPtrW").Call(w, wndProc, windows.NewCallback(func(w, m, wp, lp uintptr) uintptr {
		switch m {
		case keyDown, sysDown:
			t.Press(wp)
		case keyUp:
			t.Release(wp)
		case char:
			t.Char(rune(wp))
		case killFocus, click:
			t.Forget()
		}
		r, _, _ := call.Call(old, w, m, wp, lp)
		return r
	}))
}

var user = windows.NewLazySystemDLL("user32.dll")

// ours is the window of the game: of this copy, or of the one that was open before.
func ours() uintptr {
	class, _ := windows.UTF16PtrFromString("GLFW30")
	name, _ := windows.UTF16PtrFromString(title)
	w, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(name)))
	return w
}
