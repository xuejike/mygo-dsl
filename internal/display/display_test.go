package display

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestManager_NeedsRecreate(t *testing.T) {
	mgr := NewManager(nil)

	// D4 修复：未初始化时应需要重建（触发首次创建）
	if !mgr.NeedsRecreate(mygo.Display{ScaleFactor: 1.0}) {
		t.Error("未初始化时应需要重建")
	}

	// 使用 SetWindow 设置 1.0 缩放
	mgr.SetWindow(nil, mygo.Display{ScaleFactor: 1.0})

	// 同缩放不需要重建
	if mgr.NeedsRecreate(mygo.Display{ScaleFactor: 1.0}) {
		t.Error("同缩放不应需要重建")
	}

	// 不同缩放需要重建
	if !mgr.NeedsRecreate(mygo.Display{ScaleFactor: 1.5}) {
		t.Error("不同缩放应需要重建")
	}

	if !mgr.NeedsRecreate(mygo.Display{ScaleFactor: 2.0}) {
		t.Error("不同缩放应需要重建")
	}
}

func TestManager_CurrentScale(t *testing.T) {
	mgr := NewManager(nil)

	if mgr.CurrentScale() != 0 {
		t.Error("初始缩放应为 0")
	}

	mgr.SetWindow(nil, mygo.Display{ScaleFactor: 1.5})
	if mgr.CurrentScale() != 1.5 {
		t.Errorf("期望 1.5，实际 %v", mgr.CurrentScale())
	}
}

func TestManager_CurrentWindow(t *testing.T) {
	mgr := NewManager(nil)

	// 初始应为 nil
	if mgr.CurrentWindow() != nil {
		t.Error("初始窗口应为 nil")
	}

	// 设置窗口后应返回设置的窗口
	// 注意：mygo.Window 是外部类型，这里用 nil 测试
	mgr.SetWindow(nil, mygo.Display{ScaleFactor: 1.0})
	if mgr.CurrentWindow() != nil {
		t.Error("设置 nil 窗口后应返回 nil")
	}
}

func TestManager_OnRecreate(t *testing.T) {
	mgr := NewManager(nil)

	// 设置回调
	mgr.OnRecreate(func(old, new *mygo.Window) {
		// 回调逻辑
	})

	// 验证回调已设置（通过内部字段检查）
	mgr.mu.Lock()
	hasCallback := mgr.onRecreate != nil
	mgr.mu.Unlock()

	if !hasCallback {
		t.Error("OnRecreate 应设置回调")
	}
}

func TestDisplayByMonitor(t *testing.T) {
	displays := []mygo.Display{
		{ID: 100, ScaleFactor: 1.0},
		{ID: 200, ScaleFactor: 1.5},
		{ID: 300, ScaleFactor: 2.0},
	}

	// 找到匹配的
	d, ok := DisplayByMonitor(displays, 200)
	if !ok {
		t.Error("应找到 ID=200 的显示器")
	}
	if d.ScaleFactor != 1.5 {
		t.Errorf("期望缩放 1.5，实际 %v", d.ScaleFactor)
	}

	// 找不到
	_, ok = DisplayByMonitor(displays, 999)
	if ok {
		t.Error("不应找到 ID=999 的显示器")
	}

	// 空列表
	_, ok = DisplayByMonitor(nil, 100)
	if ok {
		t.Error("空列表不应找到任何显示器")
	}
}

func TestManager_Recreate(t *testing.T) {
	// 创建 recreate 回调
	recreateCalled := false
	mgr := NewManager(func(d mygo.Display) *mygo.Window {
		recreateCalled = true
		// 返回 nil 作为新窗口（测试环境）
		return nil
	})

	// 设置初始窗口
	mgr.SetWindow(nil, mygo.Display{ScaleFactor: 1.0})

	// 调用 Recreate
	target := mygo.Display{ScaleFactor: 2.0}
	newWindow := mgr.Recreate(target)

	// 验证 recreate 回调被调用
	if !recreateCalled {
		t.Error("Recreate 应调用 recreate 回调")
	}

	// 验证返回新窗口（这里是 nil）
	if newWindow != nil {
		t.Error("期望返回 nil 窗口")
	}

	// 验证状态已更新
	if mgr.CurrentScale() != 2.0 {
		t.Errorf("期望缩放更新为 2.0，实际 %v", mgr.CurrentScale())
	}
}

func TestManager_RecreateWithOnRecreate(t *testing.T) {
	// 创建 recreate 回调
	mgr := NewManager(func(d mygo.Display) *mygo.Window {
		return nil
	})

	// 设置 OnRecreate 回调
	onRecreateCalled := false
	mgr.OnRecreate(func(old, new *mygo.Window) {
		onRecreateCalled = true
	})

	// 设置初始窗口
	mgr.SetWindow(nil, mygo.Display{ScaleFactor: 1.0})

	// 调用 Recreate
	target := mygo.Display{ScaleFactor: 2.0}
	mgr.Recreate(target)

	// 验证 OnRecreate 回调被调用
	if !onRecreateCalled {
		t.Error("Recreate 应调用 OnRecreate 回调")
	}
}
