package dsl

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestDisplayManager_NewDisplayManager(t *testing.T) {
	dm := NewDisplayManager(func(d mygo.Display) *mygo.Window {
		return nil // 测试用，不实际创建窗口
	})
	if dm == nil {
		t.Fatal("NewDisplayManager 返回 nil")
	}
	if dm.CurrentWindow() != nil {
		t.Error("初始窗口应为 nil")
	}
	if dm.CurrentScale() != 0 {
		t.Error("初始缩放应为 0")
	}
	if dm.IsVisible() {
		t.Error("初始不应可见")
	}
}

func TestDisplayManager_OnShow(t *testing.T) {
	dm := NewDisplayManager(nil)
	called := false
	dm.OnShow(func(w *mygo.Window) {
		called = true
	})
	// T5 修复：验证钩子注册
	if dm.showHook == nil {
		t.Error("钩子应已注册")
	}
	// T5 修复：补充行为断言 - 调用钩子应设置 called
	if dm.showHook != nil {
		dm.showHook(nil)
		if !called {
			t.Error("钩子应被调用")
		}
	}
}
