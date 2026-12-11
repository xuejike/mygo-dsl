// Package display 提供多显示器 DPI 感知的基础设施。
// 解决跨不同缩放比例的屏幕移动窗口时 DWM 拉伸旧位图导致的卡顿/变形问题。
package display

import (
	"sync"

	"github.com/egoist/mygo"
)

// Manager 管理窗口的显示器感知。
// 当窗口需要跨不同 DPI 的屏幕显示时，Manager 检测缩放变化并通知宿主重建窗口，
// 避免 DWM 在移动过程中拉伸旧 DPI 的位图。
type Manager struct {
	mu sync.Mutex // D3: 保护并发访问
	// currentScale 记录当前窗口创建时所在屏幕的缩放因子。
	currentScale float64
	// recreate 是宿主提供的窗口重建回调。
	// 当检测到目标屏幕缩放不同时，调用此回调创建新窗口。
	recreate func(d mygo.Display) *mygo.Window
	// currentWindow 是当前窗口指针，用于 Destroy 旧窗口。
	currentWindow *mygo.Window
	// initialized 标记是否已设置过初始窗口（D4 修复）
	initialized bool
	// A4 修复：重建回调，允许宿主重新绑定 Document
	onRecreate func(old, new *mygo.Window)
}

// NewManager 创建显示器管理器。
// recreate 回调在需要重建窗口时调用，宿主应在此创建新窗口并返回。
func NewManager(recreate func(d mygo.Display) *mygo.Window) *Manager {
	return &Manager{
		recreate: recreate,
	}
}

// SetWindow 设置当前窗口并记录其缩放因子。
// 首次创建窗口后调用，或重建后更新。
func (m *Manager) SetWindow(w *mygo.Window, d mygo.Display) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.currentWindow = w
	m.currentScale = d.ScaleFactor
	m.initialized = true
}

// CurrentScale 返回当前窗口所在屏幕的缩放因子。
func (m *Manager) CurrentScale() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.currentScale
}

// CurrentWindow 返回当前窗口。
func (m *Manager) CurrentWindow() *mygo.Window {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.currentWindow
}

// NeedsRecreate 检查目标屏幕是否需要重建窗口。
// 当目标屏幕缩放与当前不同时返回 true。
// D4 修复：首次调用（未初始化）时也返回 true 以触发初始创建。
func (m *Manager) NeedsRecreate(target mygo.Display) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.initialized {
		return true
	}
	return target.ScaleFactor != m.currentScale
}

// Recreate 在目标屏幕重建窗口。
// 销毁旧窗口，调用 recreate 回调创建新窗口，返回新窗口。
// 新窗口应 Hidden: true 创建，调用方负责在内容就绪后 Show。
// A4 修复：提供 OnRecreate 钩子，允许宿主在重建后重新绑定 Document。
// P1-10 修复：释放锁后再调用回调，避免回调再入时死锁。
func (m *Manager) Recreate(target mygo.Display) *mygo.Window {
	m.mu.Lock()
	oldWindow := m.currentWindow
	m.mu.Unlock()

	// 销毁旧窗口（无锁）
	if oldWindow != nil {
		oldWindow.Destroy()
	}

	// 创建新窗口（无锁）
	newWindow := m.recreate(target)

	// 更新状态（加锁）
	m.mu.Lock()
	m.currentWindow = newWindow
	m.currentScale = target.ScaleFactor
	m.initialized = true
	onRecreate := m.onRecreate
	m.mu.Unlock()

	// 调用 OnRecreate 钩子（无锁）
	if onRecreate != nil {
		onRecreate(oldWindow, newWindow)
	}

	return newWindow
}

// OnRecreate 设置重建回调，允许宿主在窗口重建后重新绑定 Document。
// A4 修复：提供钩子解决 Document 绑定脱节问题。
func (m *Manager) OnRecreate(fn func(old, new *mygo.Window)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onRecreate = fn
}

// TargetDisplay 选择窗口应该弹出的屏幕。
// 优先前台窗口所在显示器（用户正在工作的屏幕），
// 无前台窗口时退回鼠标所在屏幕。
func TargetDisplay() mygo.Display {
	if mon, ok := Monitor(); ok {
		if d, found := DisplayByMonitor(mygo.Screen.Displays(), mon); found {
			return d
		}
	}
	return mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
}

// DisplayByMonitor 按显示器句柄查找对应的 Display。
// mygo.Display.ID 即 HMONITOR（Windows）或平台等价的显示器标识。
func DisplayByMonitor(displays []mygo.Display, mon uintptr) (mygo.Display, bool) {
	for _, d := range displays {
		if d.ID == int64(mon) {
			return d, true
		}
	}
	return mygo.Display{}, false
}
