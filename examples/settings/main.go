// 示例：设置面板。运行方式（仓库根目录）：go run ./examples/settings
package main

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

//go:embed ui
var uiFS embed.FS

// SettingsVM 是设置面板的 ViewModel：字段即状态，方法即动作。
type SettingsVM struct {
	AutoStart bool    `mgv:"autoStart"`
	Query     string  `mgv:"query"`
	Volume    float64 `mgv:"volume"`
	Tab       int     `mgv:"tab"`
}

// Save 是动作（无返回值），由 @click="save" 与 Cmd+S 快捷键触发。
func (vm *SettingsVM) Save() {
	fmt.Printf("保存: autoStart=%v query=%q volume=%.0f tab=%d\n",
		vm.AutoStart, vm.Query, vm.Volume, vm.Tab)
}

// Search 由输入框 @submit 触发。
func (vm *SettingsVM) Search() {
	fmt.Printf("搜索: %q\n", vm.Query)
}

// OnQueryChanged 在 query 字段变化后的帧末自动调用。
func (vm *SettingsVM) OnQueryChanged() {
	fmt.Printf("query 变更为: %q\n", vm.Query)
}

func main() {
	// embed.FS 实现了 fs.FS，模板与资源一起编译进二进制
	doc, err := dsl.Load(uiFS, []string{"ui/settings.mgv"},
		dsl.WithViewModel("settings", &SettingsVM{Volume: 60}))
	if err != nil {
		panic(err)
	}

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:  "mygo-dsl 示例 · 设置",
		Width:  680,
		Height: 480,
		Content: ui.View(func(c *ui.Context) {
			doc.Render(c, "settings")
		}),
	})
	w.Show()
	mygo.App.Run()
}
