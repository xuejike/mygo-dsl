package dsl

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// --- RegisterTheme ---

func TestRegisterTheme(t *testing.T) {
	// 清理全局状态
	themeMu.Lock()
	savedThemes := globalThemes
	globalThemes = map[string]func(*ui.Context){}
	themeMu.Unlock()
	defer func() {
		themeMu.Lock()
		globalThemes = savedThemes
		themeMu.Unlock()
	}()

	fn := func(c *ui.Context) {}

	// 正常注册
	if err := RegisterTheme("test-theme", fn); err != nil {
		t.Fatalf("RegisterTheme 失败: %v", err)
	}

	// 重复注册
	if err := RegisterTheme("test-theme", fn); err == nil {
		t.Error("重复注册应报错")
	}

	// 空名字
	if err := RegisterTheme("", fn); err == nil {
		t.Error("空名字应报错")
	}

	// nil 函数
	if err := RegisterTheme("nil-theme", nil); err == nil {
		t.Error("nil 函数应报错")
	}
}

// --- themeSnapshot ---

func TestThemeSnapshot(t *testing.T) {
	// 清理全局状态
	themeMu.Lock()
	savedThemes := globalThemes
	globalThemes = map[string]func(*ui.Context){}
	themeMu.Unlock()
	defer func() {
		themeMu.Lock()
		globalThemes = savedThemes
		themeMu.Unlock()
	}()

	globalFn := func(c *ui.Context) {}
	RegisterTheme("global", globalFn)

	// 无宿主
	snap := themeSnapshot(nil)
	if _, ok := snap["global"]; !ok {
		t.Error("全局主题应出现在快照中")
	}

	// 有宿主（宿主优先）
	host := NewHost()
	hostFn := func(c *ui.Context) {}
	host.Theme("host-theme", hostFn)
	// 宿主覆盖全局
	host.Theme("global", hostFn)

	snap = themeSnapshot(host)
	if _, ok := snap["global"]; !ok {
		t.Error("全局主题应出现在快照中")
	}
	if _, ok := snap["host-theme"]; !ok {
		t.Error("宿主主题应出现在快照中")
	}
}
