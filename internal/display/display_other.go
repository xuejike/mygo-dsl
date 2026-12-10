//go:build !windows && !darwin && !linux

package display

// Monitor 不支持的平台退回按鼠标选屏。
func Monitor() (uintptr, bool) { return 0, false }

// Activate 不支持的平台返回 false。
func Activate(hwnd uintptr) bool { return false }
