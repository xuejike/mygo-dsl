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
- **内置组件**：布局（column / row / scroll / divider）、内容（text / icon / image）、交互（button / switch / tabs / number-input / text-input）、虚拟化列表（list / item / empty）
- **自定义组件**：`dsl.Register(&MyComponent{})` 注册结构体原型，属性自动映射为字段，支持宿主依赖注入
- **主题系统**：内置 onevra 主题 token，表达式中可用 `theme.accent.alpha(0.85)`、`theme.space(2)` 等写法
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

    w := mygo.NewWindow(mygo.WindowOptions{
        Title:  "示例",
        Width:  680,
        Height: 480,
        Content: ui.View(func(c *ui.Context) {
            doc.Render(c, "settings")
        }),
    })
    w.Show()
    mygo.App.Run()
}
```

完整示例见 [examples/settings](examples/settings)。

## 预览模板

不写 Go 代码也能看效果：

```bash
go run ./cmd/mygo-dsl-preview ./ui --size 680x480
```

预览器递归收集目录下的 `.mgv` 文件，以宽松模式加载（未绑定的变量显示为 `⟨name⟩` 占位），监听文件变化自动重载，加载错误直接显示在窗口顶部。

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
│   └── preview/          # 独立预览窗口与热重载
├── cmd/
│   ├── mygo-dsl/         # check / components 命令（规划中）
│   └── mygo-dsl-preview/ # 预览器 CLI
├── docs/                 # VitePress 文档站源码
├── skills/mygo-dsl/      # Agent Skill
└── examples/             # 可运行示例
```

## 开发

```bash
go test ./...        # 运行测试
pnpm install         # 安装文档站依赖（pnpm 10+）
pnpm docs:dev        # 文档站开发
pnpm docs:build      # 文档站构建
```

## 许可证

[MIT](LICENSE)
