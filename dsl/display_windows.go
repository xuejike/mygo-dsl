//go:build windows

package dsl

import (
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

var (
	user32Display               = windows.NewLazySystemDLL("user32.dll")
	procSetForegroundWindow     = user32Display.NewProc("SetForegroundWindow")
	procBringWindowToTop        = user32Display.NewProc("BringWindowToTop")
	procGetWindowThreadProcId   = user32Display.NewProc("GetWindowThreadProcessId")
	procAttachThreadInputDisp   = user32Display.NewProc("AttachThreadInput")
	procGetForegroundWindowDisp = user32Display.NewProc("GetForegroundWindow")

	kernel32Display            = windows.NewLazySystemDLL("kernel32.dll")
	procGetCurrentThreadIdDisp = kernel32Display.NewProc("GetCurrentThreadId")
)

// activateWindow 用 AttachThreadInput 借前台线程的输入队列抢占前台权。
// 把自身线程挂到当前前台线程，SetForegroundWindow 便不再被前台锁拦截，
// 完成后立即解除挂载，避免共享输入状态。
func activateWindow(w *mygo.Window) {
	hwnd := w.NativeHandle()
	if hwnd == 0 {
		return
	}
	if err := procSetForegroundWindow.Find(); err != nil {
		w.Show()
		return
	}
	fg, _, _ := procGetForegroundWindowDisp.Call()
	if fg == hwnd {
		w.Show()
		return
	}
	var fgThread uintptr
	if fg != 0 {
		fgThread, _, _ = procGetWindowThreadProcId.Call(fg, 0)
	}
	ourThread, _, _ := procGetCurrentThreadIdDisp.Call()
	attached := false
	if fgThread != 0 && fgThread != ourThread {
		if r, _, _ := procAttachThreadInputDisp.Call(ourThread, fgThread, 1); r != 0 {
			attached = true
		}
	}
	procSetForegroundWindow.Call(hwnd)
	procBringWindowToTop.Call(hwnd)
	if attached {
		procAttachThreadInputDisp.Call(ourThread, fgThread, 0)
	}
	w.Show()
}
