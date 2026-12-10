//go:build !windows && !darwin && !linux

package dsl

import "github.com/egoist/mygo"

// activateWindow 不支持的平台退回普通的 Show。
func activateWindow(w *mygo.Window) {
	w.Show()
}
