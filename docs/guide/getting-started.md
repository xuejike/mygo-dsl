# 快速上手

十分钟跑通第一个 mygo-dsl 界面。

## 安装

```bash
go get github.com/xuejike/mygo-dsl
```

要求 Go 1.27+。依赖 [mygo](https://github.com/egoist/mygo) UI 框架，会自动拉取。

## 第一步：写模板

新建 `ui/settings.mgv`：

```vue
<template name="settings">
  <column padding="20" gap="14" fill>
    <text font-size="18">设置</text>
    <switch v-model="autoStart" label="开机自启" />
    <text-input v-model="query" placeholder="搜索设置…" @submit="search" />
    <text color="text-muted" font-size="12">当前关键词：{{ query }}</text>
    <button variant="primary" @click="save">保存</button>
  </column>
</template>

<shortcuts>
  <shortcut mod="Cmd" key="S" global @press="save" />
</shortcuts>
```

要点：

- 顶层只能有 `<template>` 和 `<shortcuts>` 两种块；
- `<template name="settings">` 的 `name` 就是之后 `Render` 用的视图名；
- `v-model="autoStart"` 双向绑定 ViewModel 的字段；
- `@click="save"` 触发 ViewModel 的方法。

## 第二步：写 ViewModel

```go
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

type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`
    Query     string `mgv:"query"`
}

// 无返回值（或只返回 error）的方法 = 动作，供 @event 调用
func (vm *SettingsVM) Save()   { fmt.Println("保存", vm.AutoStart, vm.Query) }
func (vm *SettingsVM) Search() { fmt.Println("搜索", vm.Query) }

// 字段变化回调：On + 字段名(首字母大写) + Changed
func (vm *SettingsVM) OnQueryChanged() { fmt.Println("query 变了:", vm.Query) }

func main() {
    // 加载 DSL 文档
    doc, err := dsl.Load(uiFS, []string{"ui/settings.mgv"},
        dsl.WithViewModel("settings", &SettingsVM{}),
    )
    if err != nil {
        panic(err) // Load 阶段集中报出全部语法/校验错误
    }

    // 窗口必须在应用就绪后创建（App.WhenReady），直接在 main 里 NewWindow 会 panic
    mygo.App.WhenReady(func() {
        w := mygo.NewWindow(mygo.WindowOptions{
            Title:  "设置",
            Width:  600,
            Height: 500,
            Content: ui.View(func(c *ui.Context) {
                doc.Render(c, "settings") // 每帧调用
            }),
        })
        w.Show()
    })
    if err := mygo.App.Run(); err != nil {
        panic(err)
    }
}
```

命名规则：Go 字段/方法名**首字母小写**后就是模板里的名字（`AutoStart` → `autoStart`），也可以用 `mgv` tag 显式指定。详见 [ViewModel 绑定](/guide/viewmodel)。

## 第三步：运行

```bash
go run .
```

一个可运行的完整示例在仓库 [examples/settings](https://github.com/xuejike/mygo-dsl/tree/main/examples/settings)：

```bash
git clone https://github.com/xuejike/mygo-dsl
cd mygo-dsl
go run ./examples/settings
```

## 不想写 Go？先用预览器

```bash
go run ./cmd/mygo-dsl-preview ./ui --size 680x480
```

预览器以宽松模式加载模板：未绑定的变量显示为 `⟨query⟩` 这样的占位符，保存 `.mgv` 文件立即热重载。详见 [独立预览器](/guide/preview)。

## 接下来

- [.mgv 语法](/guide/syntax)：指令、属性、插值全览
- [内置组件](/guide/components)：每个组件的属性与事件
- [Host 宿主注册表](/guide/host)：翻译函数、图标、全局动作
