//go:build darwin && !cgo

package dsl

import "github.com/egoist/mygo"

// activateWindow 不支持 cgo 的 darwin 平台退回普通的 Show（D1 修复）。
func activateWindow(w *mygo.Window) {
	w.Show()
}
