# mygo-dsl

[![CI](https://github.com/xuejike/mygo-dsl/actions/workflows/ci.yml/badge.svg)](https://github.com/xuejike/mygo-dsl/actions/workflows/ci.yml)
[![Docs](https://github.com/xuejike/mygo-dsl/actions/workflows/deploy-docs.yml/badge.svg)](https://xuejike.github.io/mygo-dsl/)
[![Go Reference](https://pkg.go.dev/badge/github.com/xuejike/mygo-dsl.svg)](https://pkg.go.dev/github.com/xuejike/mygo-dsl)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

> 面向 [mygo](https://github.com/egoist/mygo) 桌面 UI 框架的 Vue 风格声明式界面 DSL。

**项目定位**：mygo-dsl 只是一层 DSL，**不增加新组件**——内置组件全部映射自 [mygo](https://github.com/egoist/mygo) `ui` 与 [onevra](https://github.com/oneo-me/onevra) 组件库的既有能力；自定义组件是宿主注册自己组件的机制，组件实现仍在宿主侧。

用 `.mgv` 模板文件描述界面，用 Go 结构体（ViewModel）承载状态与逻辑，`mygo-dsl` 负责解析、校验并把模板翻译成 mygo 的即时模式 UI 调用。

```vue
<template name="settings" theme="onevra">
  <column padding="16" gap="12" fill>
    <text font-size="18">设置</text>
    <switch v-model="autoStart" label="开机自启" />
    <text-input v-model="query" placeholder="搜索…" @submit="search" />
    <button variant="primary" @click="save">保存</button>
  </column>
</template>
```

```go
doc, err := dsl.Load(fsys, []string{"settings.mgv"},
    dsl.WithViewModel("settings", &SettingsVM{}))
// 每帧调用：
doc.Render(c, "settings")
```

## 特性

- **Vue 风格语法**：`<template>` 视图、`:prop` 动态属性、`@event` 事件、`{{ expr }}` 插值、`v-if / v-else-if / v-else / v-for / v-model` 指令
- **编译期校验**：未知组件、属性类型错误、表达式语法错误、视图重名等在 `Load` 阶段一次性报出，带 `文件:行:列` 定位
- **ViewModel 反射绑定**：Go 结构体字段即状态，方法即动作/函数，`mgv` tag 支持重命名、只读、忽略；字段变更自动触发 `On<字段>Changed` 回调
- **内置组件**：布局（column / row / grid / scroll / divider）、内容（text / icon / image）、交互（button / split-button / switch / tabs / number-input / text-input）、选择（checkbox / checkbox-state / radio / select / combobox / segmented）、数据（table / list / outline / grid-view）、导航（sidebar / tree / breadcrumbs / back-button）、浮层（popover / modal / alert-dialog）、通知（toast）等 90 个组件
- **自定义组件**：`dsl.Register(&MyComponent{})` 注册结构体原型，属性自动映射为字段，支持宿主依赖注入
- **主题系统**：内置 onevra 主题 token，表达式中可用 `theme.accent.alpha(0.85)`、`theme.space(2)` 等写法
- **窗口自适应**：`<template auto-height>` 配合 `doc.FitWindow(w, view)` 实现窗口高度根据内容自动调整，支持动画过渡
- **快捷键声明**：`<shortcuts>` 块声明按键绑定，支持修饰键、条件表达式与全局快捷键
- **独立预览器**：`mygo-dsl-preview` 免写 Go 代码预览模板，文件保存即热重载，宽松模式下用 mock 值占位

## 安装

```bash
go get github.com/xuejike/mygo-dsl
```

要求 Go 1.27+。

## 快速开始

```go
package main

import (
    "os"

    "github.com/egoist/mygo"
    "github.com/egoist/mygo/ui"
    "github.com/xuejike/mygo-dsl/dsl"
)

type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`
    Query     string `mgv:"query"`
}

func (vm *SettingsVM) Save()          { /* 动作：无返回值 */ }
func (vm *SettingsVM) Search()        { /* @submit 触发 */ }
func (vm *SettingsVM) OnQueryChanged() { /* query 变化回调 */ }

func main() {
    fsys := os.DirFS("ui")
    doc, err := dsl.Load(fsys, []string{"settings.mgv"},
        dsl.WithViewModel("settings", &SettingsVM{}))
    if err != nil {
        panic(err)
    }

    // 窗口必须在应用就绪后创建，直接在 main 里 NewWindow 会 panic
    mygo.App.WhenReady(func() {
        w := mygo.NewWindow(mygo.WindowOptions{
            Title:  "示例",
            Width:  680,
            Height: 480,
            Content: ui.View(func(c *ui.Context) {
                doc.Render(c, "settings")
            }),
        })
        w.Show()
    })
    if err := mygo.App.Run(); err != nil {
        panic(err)
    }
}
```

完整示例见 [examples/settings](examples/settings)。

## 预览模板

不写 Go 代码也能看效果：

```bash
go run ./cmd/mygo-dsl-preview ./ui --size 680x480
```

预览器递归收集目录下的 `.mgv` 文件，以宽松模式加载（未绑定的变量显示为 `⟨name⟩` 占位），监听文件变化自动重载，加载错误直接显示在窗口顶部。

## 命令行校验

```bash
go run ./cmd/mygo-dsl check ui/settings.mgv ui/panel.mgv   # 校验语法/组件/属性/资源
go run ./cmd/mygo-dsl validate ui/settings.mgv             # 详细验证，带修复建议
go run ./cmd/mygo-dsl validate --json ui/*.mgv             # JSON 格式输出，适合 AI 解析
go run ./cmd/mygo-dsl validate --vm vm.json ui/settings.mgv  # 同时验证 DSL 和 ViewModel
go run ./cmd/mygo-dsl generate-vm --output vm.json         # 生成 ViewModel 描述文件模板
go run ./cmd/mygo-dsl components                            # 列出已注册组件及属性、事件
```

`check` 以宽松模式加载（跳过 ViewModel 校验）。项目自定义组件需先在该项目内注册，故含自定义组件的模板应在项目测试中校验（参见 openDitto `ui_check_test.go`，它导入组件包后断言 `initUI` 无错误）。

`validate` 提供更详细的诊断信息，包括：
- **结构化输出**：支持 `--json` 参数输出 JSON 格式，方便 AI 工具解析
- **修复建议**：根据错误类型提供针对性的修复建议
- **位置信息**：精确到文件、行号、列号
- **统计摘要**：提供文件数、错误数、警告数的统计信息
- **ViewModel 验证**：支持 `--vm` 参数指定 ViewModel 描述文件，验证 DSL 和 VM 的一致性

## 线程约定

mygo 是即时模式 UI：**视图构建与 ViewModel 读写都在主线程**。`Document.Render` 必须在窗口内容回调（主线程）中调用。

**动作执行**：模板中的事件动作（如 `@click="save"`）**默认在主线程同步执行**，可直接读写 ViewModel 字段。如需执行慢操作，应在动作方法内自行开启 goroutine：

```go
func (vm *MyVM) Save() {
    // 这里在主线程，可直接读写字段
    vm.Status = "保存中..."
    
    // 慢操作放到后台
    go func() {
        doSlowWork()
        w.Update(func() { vm.Status = "完成" })
    }()
}
```

数据库、网络等慢操作完成后，经 `Window.Update(func(){ ... })` 回到主线程修改 ViewModel 字段，再触发重建。切勿在 goroutine 里直接改字段或调用 `Render`。

```go
go func() {
    clips := loadFromDB()              // 慢操作在后台
    w.Update(func() { vm.Clips = clips }) // 回主线程发布
}()
```

## 静态资源

`<icon src="./icons/search.svg">`、`<image src="./pic.png">` 的路径相对模板所在目录，在 `Load` 阶段读取并缓存；越界路径（`../` 逃逸 fs 根）与非白名单扩展名会被拒绝。`:src` 动态表达式路径不支持（资源须编译期确定）。命名图标 `<icon name="search">` 由宿主 `Host.Icon("search", svg)` 注册，渲染期解析。

## 与 Vue 的差异

- **即时模式**：每帧重新求值整棵模板，无虚拟 DOM、无响应式依赖追踪；状态变化靠每帧重建体现。
- **ViewModel 是 Go 结构体**：字段即状态（首字母小写映射），方法即动作/函数；无 `data()`/`computed`/`watch`，变更通知用 `On<字段>Changed` 约定。
- **表达式受限**：支持字面量、标识符、成员/方法/函数调用、一元/二元/三元；**拒绝赋值、箭头函数、对象字面量**。算术统一返回 `float64`，按参数类型自动收窄。
- **无组件生命周期钩子**：自定义组件只有 `Render` 方法，每次渲染浅拷贝原型创建新实例，无 Init/销毁钩子、不保留实例状态。
- **快捷键声明式**：`<shortcuts>` 的 `:when` 在注册期求值（按键被首个匹配声明消费），而非 Vue 的事件监听。

## 文档

- 📖 在线文档（VitePress）：<https://xuejike.github.io/mygo-dsl/>
- 本地运行文档站：

```bash
pnpm install
pnpm docs:dev
```

## Agent Skill

仓库内置面向 AI 编码助手的 Skill：[skills/mygo-dsl/SKILL.md](skills/mygo-dsl/SKILL.md)。
把它安装到你的 Agent 技能目录（如 `~/.config/opencode/skills/mygo-dsl/`），Agent 即可按规范编写 `.mgv` 模板与 ViewModel 绑定代码。

## 项目结构

```
mygo-dsl/
├── dsl/                  # 公开 API：Load / Document / Host / Register
├── internal/
│   ├── parser/           # .mgv 扫描与解析
│   ├── expr/             # 表达式词法/语法分析与求值
│   ├── schema/           # 组件属性表与静态值校验
│   ├── viewmodel/        # ViewModel 反射绑定与变更通知
│   ├── render/           # 节点树 → mygo ui 调用翻译、主题、快捷键
│   ├── assets/           # 静态资源路径解析与缓存
│   ├── display/          # 多显示器管理与 DPI 感知
│   ├── strutil/          # 字符串处理工具（kebab-case 转换等）
│   └── preview/          # 独立预览窗口与热重载
├── cmd/
│   ├── mygo-dsl/         # check / validate / components / inspect 命令
│   └── mygo-dsl-preview/ # 预览器 CLI
├── docs/                 # VitePress 文档站源码
├── skills/mygo-dsl/      # Agent Skill
└── examples/             # 可运行示例
```

## 开发

```bash
go test ./...        # 运行测试
go generate ./...    # mygo 升级后重新生成组件适配代码
pnpm install         # 安装文档站依赖（pnpm 10+）
pnpm docs:dev        # 文档站开发
pnpm docs:build      # 文档站构建
```

**mygo 升级适配**：当 mygo UI 库升级时，运行 `go generate ./...` 触发代码生成器，自动扫描 mygo `ui` 包 API 并补全 DSL 组件映射。生成代码与手写 Spec 共存，手写优先。详见 [内置组件 - mygo 升级适配](docs/guide/components.md#mygo-升级适配)。

## 许可证

[MIT](LICENSE)
