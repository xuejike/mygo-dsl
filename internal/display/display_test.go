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
