package dsl

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
)

// 全局主题注册表：扩展库在导入时注册主题（如 mygo-dsl-onevra 注册 "onevra"），
// 模板 <template theme="名字"> 渲染时应用。核心库不内置任何第三方主题。
var (
	themeMu      sync.RWMutex
	globalThemes = map[string]func(*ui.Context){}
)

// RegisterTheme 全局注册主题应用函数。重复注册返回错误。
func RegisterTheme(name string, fn func(*ui.Context)) error {
	if name == "" || fn == nil {
		return fmt.Errorf("RegisterTheme: 名字与函数不能为空")
	}
	themeMu.Lock()
	defer themeMu.Unlock()
	if _, exists := globalThemes[name]; exists {
		return fmt.Errorf("主题 %q 重复注册", name)
	}
	globalThemes[name] = fn
	return nil
}

// themeSnapshot 合并全局主题与宿主主题（宿主优先）。
func themeSnapshot(host *Host) map[string]func(*ui.Context) {
	themeMu.RLock()
	out := make(map[string]func(*ui.Context), len(globalThemes))
	for name, fn := range globalThemes {
		out[name] = fn
	}
	themeMu.RUnlock()
	if host != nil {
		host.mu.RLock()
		for name, fn := range host.themes {
			out[name] = fn
		}
		host.mu.RUnlock()
	}
	return out
}
