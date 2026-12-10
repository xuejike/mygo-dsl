//go:build linux && !cgo

package dsl

import "github.com/egoist/mygo"

// activateWindow 不支持 cgo 的 linux 平台退回普通的 Show（D1 修复）。
func activateWindow(w *mygo.Window) {
	w.Show()
}
