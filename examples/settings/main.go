// Package main 展示一个简单的设置页面
package main

import (
	"embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

//go:embed views/*.mgv
var viewsFS embed.FS

// SettingsVM 设置页面的 ViewModel
type SettingsVM struct {
	// 基础设置
	AppName   string `mgv:"appName"`
	AutoStart bool   `mgv:"autoStart"`
	Theme     string `mgv:"theme"`

	// 通知设置
	NotifyEmail bool `mgv:"notifyEmail"`
	NotifySMS   bool `mgv:"notifySMS"`
	NotifyPush  bool `mgv:"notifyPush"`

	// 隐私设置
	ShareData   bool `mgv:"shareData"`
	Analytics   bool `mgv:"analytics"`

	// 状态
	Saved bool `mgv:"saved"`
}

// Save 保存设置
func (vm *SettingsVM) Save() {
	vm.Saved = true
	log.Printf("设置已保存: %+v", vm)
}

// Reset 重置设置
func (vm *SettingsVM) Reset() {
	vm.AppName = "My App"
	vm.AutoStart = false
	vm.Theme = "light"
	vm.NotifyEmail = true
	vm.NotifySMS = false
	vm.NotifyPush = true
	vm.ShareData = false
	vm.Analytics = true
	vm.Saved = false
	log.Println("设置已重置")
}

// Cancel 取消
func (vm *SettingsVM) Cancel() {
	log.Println("取消保存")
}

func main() {
	// 创建 ViewModel
	vm := &SettingsVM{
		AppName:     "My App",
		AutoStart:   false,
		Theme:       "light",
		NotifyEmail: true,
		NotifySMS:   false,
		NotifyPush:  true,
		ShareData:   false,
		Analytics:   true,
		Saved:       false,
	}

	// 加载文档
	doc, err := dsl.Load(viewsFS, []string{"views/settings.mgv"},
		dsl.WithViewModel("settings", vm),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 创建窗口
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:  "设置",
		Width:  600,
		Height: 500,
		Content: ui.View(func(c *ui.Context) {
			doc.Render(c, "settings")
		}),
	})

	w.Show()
	mygo.App.Run()
}
