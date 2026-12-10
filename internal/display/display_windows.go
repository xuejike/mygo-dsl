//go:build windows

package display

import "golang.org/x/sys/windows"

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
)

// monitorDefaultToNearest：窗口跨屏或越界时取最近的显示器。
const monitorDefaultToNearest = 2

// Monitor 返回前台窗口所在显示器的句柄，与 mygo.Display.ID 对应。
// 热键触发瞬间前台仍是用户的应用（面板尚未显示），故此刻取值正确。
// 没有前台窗口或 API 不可用时返回 (0, false)，调用方应退回按鼠标选屏。
func Monitor() (uintptr, bool) {
	if err := procGetForegroundWindow.Find(); err != nil {
		return 0, false
	}
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return 0, false
	}
	if err := procMonitorFromWindow.Find(); err != nil {
		return 0, false
	}
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return 0, false
	}
	return mon, true
}
