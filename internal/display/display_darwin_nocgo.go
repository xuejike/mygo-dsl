//go:build darwin && !cgo

package display

// Monitor 不支持 cgo 的 darwin 平台退回按鼠标选屏（D1 修复）。
func Monitor() (uintptr, bool) { return 0, false }

// Activate 不支持 cgo 的 darwin 平台返回 false。
func Activate(hwnd uintptr) bool { return false }
