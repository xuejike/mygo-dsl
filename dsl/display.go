package dsl

import (
	"sync"

	"github.com/egoist/mygo"
	"github.com/xuejike/mygo-dsl/internal/display"
)

// DisplayManager 管理窗口的多显示器 DPI 感知。
// 当窗口需要跨不同缩放比例的屏幕显示时，自动检测并重建窗口，
// 避免 DWM 在移动过程中拉伸旧 DPI 的位图导致的卡顿/变形。
//
// 典型用法：
//
//	dm := dsl.NewDisplayManager(func(d mygo.Display) *mygo.Window {
//	    return mygo.NewWindow(mygo.WindowOptions{
//	        Hidden: true,  // 隐藏创建，内容就绪后 Show
//	        X: d.WorkArea.X + (d.WorkArea.Width-w) / 2,
//	        Y: d.WorkArea.Y + (d.WorkArea.Height-h) / 3,
//	        // ... 其他选项
//	    })
//	})
//
//	// 显示时
//	dm.Show()
type DisplayManager struct {
	mu       sync.Mutex // D3: 保护并发访问（热键协程 vs 主线程）
	mgr      *display.Manager
	showHook func(w *mygo.Window) // 窗口显示前的钩子（聚焦、激活等）
}

// NewDisplayManager 创建显示器管理器。
// recreate 回调在需要跨 DPI 屏幕重建窗口时调用。
// 回调应返回 Hidden: true 的新窗口，框架会在内容就绪后自动 Show。
func NewDisplayManager(recreate func(d mygo.Display) *mygo.Window) *DisplayManager {
	return &DisplayManager{
		mgr: display.NewManager(recreate),
	}
}

// Show 在目标屏幕显示窗口。
// 自动检测目标屏幕的 DPI 缩放：
//   - 同缩放：直接移动窗口到目标位置
//   - 不同缩放：销毁旧窗口，在目标屏重建（隐藏→首帧完成→揭示）
//
// 首次调用时创建初始窗口。
func (dm *DisplayManager) Show() {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	target := display.TargetDisplay()

	// 首次显示：创建初始窗口
	if dm.mgr.CurrentWindow() == nil {
		w := dm.mgr.Recreate(target)
		dm.revealWindow(w)
		return
	}

	// 跨 DPI 屏幕：重建
	if dm.mgr.NeedsRecreate(target) {
		w := dm.mgr.Recreate(target)
		dm.revealWindow(w)
		return
	}

	// 同缩放：移动窗口
	w := dm.mgr.CurrentWindow()
	x := target.WorkArea.X + (target.WorkArea.Width-w.Bounds().Width) / 2
	y := target.WorkArea.Y + (target.WorkArea.Height-w.Bounds().Height) / 3
	w.SetBounds(mygo.Rectangle{
		X:      x,
		Y:      y,
		Width:  w.Bounds().Width,
		Height: w.Bounds().Height,
	})
	w.Show()
	dm.runShowHook(w)
}

// Toggle 切换窗口显示/隐藏。
func (dm *DisplayManager) Toggle() {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	w := dm.mgr.CurrentWindow()
	if w == nil {
		dm.mu.Unlock()
		dm.Show()
		dm.mu.Lock()
		return
	}
	if w.IsVisible() {
		w.Hide()
	} else {
		dm.mu.Unlock()
		dm.Show()
		dm.mu.Lock()
	}
}

// Hide 隐藏窗口。
func (dm *DisplayManager) Hide() {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if w := dm.mgr.CurrentWindow(); w != nil {
		w.Hide()
	}
}

// IsVisible 返回窗口是否可见。
func (dm *DisplayManager) IsVisible() bool {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if w := dm.mgr.CurrentWindow(); w != nil {
		return w.IsVisible()
	}
	return false
}

// CurrentWindow 返回当前窗口。
func (dm *DisplayManager) CurrentWindow() *mygo.Window {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.mgr.CurrentWindow()
}

// CurrentScale 返回当前窗口所在屏幕的缩放因子。
func (dm *DisplayManager) CurrentScale() float64 {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.mgr.CurrentScale()
}

// OnShow 注册窗口显示前的钩子。
// 可用于聚焦输入框、激活窗口等。
func (dm *DisplayManager) OnShow(fn func(w *mygo.Window)) {
	dm.showHook = fn
}

// revealWindow 在窗口内容就绪后揭示。
// 使用 Update 延迟到下一主循环，让 DPI 变更与布局在隐藏态完成。
func (dm *DisplayManager) revealWindow(w *mygo.Window) {
	w.Update(func() {
		w.Show()
		dm.runShowHook(w)
	})
}

// runShowHook 执行显示钩子。
func (dm *DisplayManager) runShowHook(w *mygo.Window) {
	if dm.showHook != nil {
		dm.showHook(w)
	}
}

// Activate 强制把窗口提到系统前台并取得键盘焦点。
// Windows 下使用 AttachThreadInput 借前台线程的输入队列抢占前台权。
// 其他平台退回普通的 Show + Focus。
func (dm *DisplayManager) Activate() {
	w := dm.mgr.CurrentWindow()
	if w == nil {
		return
	}
	activateWindow(w)
}
