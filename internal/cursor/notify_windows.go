package cursor

import (
	"context"
	"runtime"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// NOTIFYICONDATAW, including the fields through hBalloonIcon.
type notification struct {
	size               uint32
	window             uintptr
	id, flags, message uint32
	icon               uintptr
	tip                [128]uint16
	state, mask        uint32
	info               [256]uint16
	timeout            uint32
	title              [64]uint16
	infoFlags          uint32
	guid               windows.GUID
	balloonIcon        uintptr
}

func notify(ctx context.Context, title, body string) {
	const (
		addIcon    = 0
		deleteIcon = 2
		showInfo   = 0x10
		showIcon   = 0x02
		warning    = 0x02
	)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user := windows.NewLazySystemDLL("user32.dll")
	shell := windows.NewLazySystemDLL("shell32.dll")
	notifyIcon := shell.NewProc("Shell_NotifyIconW")
	class, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		return
	}
	// A hidden window owns the tray icon only for the notification lifetime.
	window, _, _ := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if window == 0 {
		return
	}
	defer user.NewProc("DestroyWindow").Call(window)
	icon, _, _ := user.NewProc("LoadIconW").Call(0, 32516) // IDI_WARNING
	data := notification{window: window, id: 1, flags: showIcon | showInfo, icon: icon, infoFlags: warning}
	data.size = uint32(unsafe.Sizeof(data))
	copy(data.title[:len(data.title)-1], utf16.Encode([]rune(title)))
	copy(data.info[:len(data.info)-1], utf16.Encode([]rune(body)))
	if ok, _, _ := notifyIcon.Call(addIcon, uintptr(unsafe.Pointer(&data))); ok == 0 {
		return
	}
	defer func() { notifyIcon.Call(deleteIcon, uintptr(unsafe.Pointer(&data))) }()
	select {
	case <-ctx.Done():
	case <-time.After(12 * time.Second):
	}
}
