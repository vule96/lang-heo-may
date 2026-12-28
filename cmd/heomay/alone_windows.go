package main

import "golang.org/x/sys/windows"

// running is the mutex that says the game is open; app/setup.nsi looks for it before it replaces the program.
const running = "LangHeoMay.Running"

// alone tells whether no other copy of the game is open: two would write over each other's farms. If one is, it comes to the front.
func alone() bool {
	name, _ := windows.UTF16PtrFromString(running)
	if _, err := windows.CreateMutex(nil, false, name); err != windows.ERROR_ALREADY_EXISTS {
		return true // held until the program ends
	}
	if w := ours(); w != 0 {
		const restore = 9
		user.NewProc("ShowWindow").Call(w, restore)
		user.NewProc("SetForegroundWindow").Call(w)
	}
	return false
}
