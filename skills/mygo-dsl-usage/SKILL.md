---
name: mygo-dsl-usage
description: mygo-dsl 使用说明 Skill。当用户需要了解如何使用 mygo-dsl、编写 .mgv 模板、创建 ViewModel、使用内置组件、配置快捷键、使用主题系统、运行预览器、执行 CLI 校验命令，或排查常见错误时使用本 skill。提供从入门到进阶的完整使用指南。
---

# mygo-dsl 使用说明

mygo-dsl 是面向 [mygo](https://github.com/egoist/mygo) 桌面 UI 框架的 Vue 风格声明式 DSL。用 `.mgv` 模板文件描述界面，用 Go 结构体（ViewModel）承载状态与逻辑，`mygo-dsl` 负责解析、校验并把模板翻译成 mygo 的即时模式 UI 调用。

**项目定位**：只加 DSL，不加组件。内置组件全部映射自 mygo `ui` 与 [onevra](https://github.com/oneo-me/onevra) 组件库的既有能力。

## 目录

- [安装与环境要求](#安装与环境要求)
- [快速上手](#快速上手)
- [核心概念](#核心概念)
- [.mgv 模板语法](#mgv-模板语法)
- [ViewModel 绑定](#viewmodel-绑定)
- [内置组件使用](#内置组件使用)
- [自定义组件](#自定义组件)
- [表达式语言](#表达式语言)
- [主题与颜色](#主题与颜色)
- [快捷键声明](#快捷键声明)
- [静态资源](#静态资源)
- [CLI 工具](#cli-工具)
- [预览器](#预览器)
- [线程模型](#线程模型)
- [窗口自适应](#窗口自适应)
- [ViewModel 描述文件](#viewmodel-描述文件)
- [常见错误与排查](#常见错误与排查)
- [与 Vue 的差异](#与-vue-的差异)
- [验证清单](#验证清单)

---

## 安装与环境要求

```bash
go get github.com/xuejike/mygo-dsl
```

**环境要求**：
- Go 1.27+
- mygo 框架（自动拉取）
- 支持 Windows / macOS / Linux（需要 GUI）

---

## 快速上手

### 第一步：写模板

新建 `ui/settings.mgv`：

```vue
<template name="settings" theme="onevra">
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

**要点**：
- 顶层只能有 `<template>` 和 `<shortcuts>` 两种块
- `<template name="settings">` 的 `name` 就是之后 `Render` 用的视图名
- `v-model="autoStart"` 双向绑定 ViewModel 的字段
- `@click="save"` 触发 ViewModel 的方法
- 建议每个 template 都写 `theme="onevra"` 以启用主题 token

### 第二步：写 ViewModel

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

// SettingsVM 设置页面的 ViewModel
type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`
    Query     string `mgv:"query"`
}

// 无返回值的方法 = 动作，供 @event 调用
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

    // 窗口必须在应用就绪后创建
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

### 第三步：运行

```bash
go run .
```

### 不写 Go 代码？用预览器

```bash
go run ./cmd/mygo-dsl-preview ./ui --size 680x480
```

预览器以宽松模式加载模板，未绑定的变量显示为 `⟨query⟩` 占位符，保存 `.mgv` 文件立即热重载。

---

## 核心概念

### 架构概览

```
.mgv 模板文件 ──┐
                ├──> dsl.Load() ──> Document ──> doc.Render() ──> mygo ui 调用
Go ViewModel ───┘
```

- **即时模式**：每帧重新求值整棵模板，无虚拟 DOM、无响应式依赖追踪
- **编译期校验**：未知组件、属性类型错误、表达式语法错误在 `Load` 阶段一次性报出，带 `文件:行:列` 定位
- **ViewModel 反射绑定**：Go 结构体字段即状态，方法即动作/函数

### 关键 API

| API | 说明 |
| --- | --- |
| `dsl.Load(fsys, files, ...options)` | 加载并校验模板，返回 Document |
| `doc.Render(c, viewName)` | 每帧调用，渲染指定视图 |
| `dsl.Register(&Component{})` | 注册自定义组件 |
| `dsl.NewHost()` | 创建宿主注册表 |
| `doc.FitWindow(w, viewName)` | 窗口高度自适应内容 |

### Load 选项

```go
dsl.Load(fsys, files,
    dsl.WithViewModel("settings", &SettingsVM{}),  // 绑定 ViewModel
    dsl.WithHost(host),                             // 宿主注册表
    dsl.WithWindow(w),                              // 接线主线程钩子
    dsl.WithLenient(),                              // 宽松模式
    dsl.WithProvide(db, logger),                    // 依赖注入
)
```

---

## .mgv 模板语法

### 文件结构

```vue
<!-- 视图：一个文件可以有多个 template -->
<template name="settings" theme="onevra">
  ...
</template>

<template name="about">
  ...
</template>

<!-- 快捷键声明 -->
<shortcuts>
  <shortcut mod="Cmd" key="S" global @press="save" />
</shortcuts>
```

**硬性规则**：
- 顶层**只允许** `<template>` 和 `<shortcuts>`；`<script>` 会报错
- 视图 `name` 跨文件唯一
- 注释 `<!-- ... -->`
- 自闭合 `<divider />` 合法

### 属性四形态

| 形态 | 示例 | 含义 |
| --- | --- | --- |
| 静态属性 | `gap="12"` | 字符串值，按 schema 做类型转换与校验 |
| 动态属性 | `:gap="theme.space(2)"` | 值是表达式，每帧求值 |
| 事件 | `@click="save"` | 值是动作调用 |
| 无值属性 | `fill`、`single-line` | 等价于 `="true"` |

### 指令

#### v-if / v-else-if / v-else

条件渲染，相邻兄弟节点构成条件链：

```vue
<text v-if="recording">录音中…</text>
<text v-else-if="paused">已暂停</text>
<text v-else>空闲</text>
```

#### v-for

列表渲染，两种形式：

```vue
<!-- 单变量：变量绑定到「元素值」 -->
<row v-for="n in range(3)">
  <text>{{ n }}</text>          <!-- 输出 0 1 2 -->
</row>

<!-- 双变量：(元素, 下标) -->
<row v-for="(item, i) in items">
  <text>{{ i + 1 }}. {{ item.Name }}</text>
  <button @click="remove(i)">删除</button>
</row>
```

**注意**：单变量 `v-for="x in expr"` 中 `x` 是**元素值**而不是下标；需要下标请用 `(item, i)` 双变量形式。

#### v-model

双向绑定 ViewModel 字段：

| 组件 | Go 字段类型 |
| --- | --- |
| `switch` | `bool` |
| `tabs` | `int`（选中下标） |
| `text-input` | `string` |
| `number-input` | `float64` |

```vue
<switch v-model="autoStart" label="开机自启" />
<text-input v-model="query" placeholder="搜索…" />
```

### 插值

```vue
<text>你好，{{ userName }}！共 {{ len(items) }} 项。</text>
<button @click="save">保存 {{ draftCount }} 项</button>
```

---

## ViewModel 绑定

ViewModel 是一个普通 Go 结构体指针：**字段即状态，方法即逻辑**。

### 字段命名规则

| Go 字段 | 模板名 | 规则 |
| --- | --- | --- |
| `Query` | `query` | 首字母小写 |
| `AutoStart` | `autoStart` | 首字母小写 |
| `URL` | `url` | 连续大写整体小写 |
| `HTTPServer` | `httpServer` | 混合保留最后一个大写开头 |

### mgv tag

```go
type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`          // 显式命名
    PageSize  int    `mgv:"page-size"`          // 任意名字
    Token     string `mgv:"-"`                  // 忽略，不暴露给模板
    Version   string `mgv:"version,readonly"`   // 只读：可读不可写回
}
```

| tag | 作用 |
| --- | --- |
| `mgv:"name"` | 重命名 |
| `mgv:"-"` | 完全忽略 |
| `mgv:",readonly"` | 只读，`v-model` 写回时报错 |

### 方法分类

| 签名 | 分类 | 用途 |
| --- | --- | --- |
| `func (vm *T) Save()` | 动作 | `@click="save"` |
| `func (vm *T) Remove(i int) error` | 动作 | 可带参数，返回 error 记日志 |
| `func (vm *T) FileName(i int) string` | 函数 | `{{ fileName(i) }}` |

### 变更回调

字段变化后的帧末自动触发 `On<字段>Changed` 回调：

```go
func (vm *SettingsVM) OnQueryChanged() {
    vm.Results = search(vm.Query) // 联动更新其他字段
}
```

回调名规则：`On` + 模板字段名首字母大写 + `Changed`

### 特殊字段类型

| 类型 | 用途 |
| --- | --- |
| `ui.ListState` | `list` 组件的滚动/选中状态 |
| `ui.Handle` | `text-input` 的 `bind` 属性，焦点控制 |
| `func(int) any` | `list` 的 `key` 属性 |
| `func(int) string` | `list` 的 `label` 属性 |

---

## 内置组件使用

### 布局组件

#### column / row

```vue
<column padding="16" gap="12" fill background="surface" radius="8">
  <text font-size="14">标题</text>
  <row gap="8" align="center">
    <text grow="1">内容</text>
    <button @click="edit">编辑</button>
  </row>
</column>
```

- `column`：纵向容器
- `row`：横向容器，`align="start|center|end"`（交叉轴对齐）
- 支持 `@click` 事件

#### scroll

```vue
<scroll grow="1" padding="8">
  <column gap="8">...长内容</column>
</scroll>
```

#### divider

```vue
<divider />
```

### 内容组件

#### text

```vue
<text font-size="14" color="text-muted" single-line>
  你好，{{ userName }}
</text>
```

| 属性 | 说明 |
| --- | --- |
| `font-size` | 字号 |
| `color` | 文本颜色 |
| `single-line` | 单行截断 |
| `bold` | 加粗 |
| `cursor="pointer"` | 手型光标 |

#### icon

```vue
<icon src="./icons/search.svg" size="16" color="text-muted" />
<icon name="search" size="16" />   <!-- 宿主注册的命名图标 -->
```

#### image

```vue
<image src="./assets/cover.png" width="120" height="80" />
```

### 交互组件

#### button

```vue
<button variant="primary" @click="save">保存</button>
<button variant="outline" @click="cancel">取消</button>
```

| variant | 说明 |
| --- | --- |
| `primary` | 默认，主要按钮 |
| `outline` | 描边按钮 |
| `secondary` | 次要按钮 |
| `ghost` | 幽灵按钮 |

#### switch

```vue
<switch v-model="autoStart" label="开机自启" />
```

#### tabs

```vue
<tabs v-model="tab" :labels="['通用', '声音', '关于']" segmented />
<!-- 内容用 v-if 切换 -->
<column v-if="tab == 0">通用设置</column>
<column v-if="tab == 1">声音设置</column>
```

#### text-input

```vue
<text-input v-model="query" placeholder="搜索…" @submit="search" @change="onInput" />
```

#### number-input

```vue
<number-input v-model="volume" min="0" max="100" step="5" width="120" />
```

### 虚拟化列表

```vue
<list state="fileList" :count="len(files)" grow="1"
      selected="selectedIdx" @submit="open" @change="onSelect">
  <item>
    <row gap="8" padding="4 8">
      <text>{{ fileName(i) }}</text>
    </row>
  </item>
  <empty>
    <text color="text-muted">暂无数据</text>
  </empty>
</list>
```

- `<item>` 行模板，作用域变量 `i` 为行号（0 起）
- `<empty>` 空态
- 虚拟化：只渲染可见行

### 通用布局属性

适用于大多数组件：

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `padding` | 数字列表 | 1~4 个值：`padding="16"` 或 `padding="12 18"` |
| `gap` | float | 子元素间距 |
| `grow` | float | 剩余空间权重 |
| `fill` | bool | 填满可用空间 |
| `width` / `height` | float | 固定尺寸 |
| `radius` | float | 圆角 |
| `background` | color | 背景色 |
| `border` | string/color | `"1 #ccc"` 或 `:border="theme.border"` |

---

## 自定义组件

当内置组件不够用时，用 Go 结构体定义自己的组件。

### 定义

```go
// Badge 自定义组件
type Badge struct {
    Text  string   // 属性 text
    Color ui.Color // 属性 color
    Size  float32  // 属性 size

    OnTap func() // 事件出口：@tap="..."
}

// Render 每帧调用
func (b *Badge) Render(c *ui.Context) {
    el := ui.Text(c, b.Text).FontSize(b.Size).TextColor(b.Color)
    if b.OnTap != nil {
        el.OnClick(b.OnTap)
    }
}
```

### 注册

```go
func init() {
    dsl.Register(&Badge{})                 // 标签名自动推导：badge
    dsl.TryRegister(&Badge{}, dsl.As("tag")) // 或指定别名
}
```

### 使用

```vue
<badge text="NEW" color="accent" size="11" @tap="openDetail" />
```

**属性映射规则**：
- 属性名 kebab-case / camelCase → PascalCase 字段名
- `ui.Color` 字段自动解包主题色表达式
- `On<Event> func()` 字段 = 事件出口

### 依赖注入

```go
type FileList struct {
    DB     *sql.DB   // 依赖：指针字段
    Logger Logger    // 依赖：接口字段
    Count  int       // 属性：值字段
}

// 加载时注入
doc, err := dsl.Load(fsys, files, dsl.WithProvide(db, logger))
```

---

## 表达式语言

### 字面量

```js
42          // 数字（内部统一为 float64）
3.14
'hello'     // 字符串，单双引号均可
"world"
true false  // 布尔
[1, 2, 3]   // 数组字面量
```

### 运算符

| 类别 | 运算符 | 说明 |
| --- | --- | --- |
| 三元 | `cond ? a : b` | 条件表达式 |
| 逻辑 | `\|\|` `&&` | 短路求值 |
| 相等 | `==` `!=` | 按字符串化比较 |
| 比较 | `<` `<=` `>` `>=` | 数值比较 |
| 加减 | `+` `-` | 字符串 `+` 为拼接 |
| 乘除 | `*` `/` `%` | 数值运算 |
| 一元 | `!` `-` | 逻辑非 / 取负 |

### 真值规则

| 值 | 真值 |
| --- | --- |
| `bool` | 原值 |
| 数字 | 非 0 为真 |
| 字符串 | 非空为真 |
| `nil` | 假 |

### 变量来源（按优先级）

1. 作用域变量（`v-for` 循环变量）
2. `theme`（内置主题访问器）
3. ViewModel 字段
4. Host 变量

### 内置函数

```js
range(10)          // 生成 [0..9]
len(items)         // 切片/数组/映射/字符串长度
t('key', args...)  // 翻译函数（需 Host 注册）
```

### 限制

- **不支持**普通结构体的 `.字段` 访问（除非实现访问器接口）
- **不支持**下标取值 `list[0]`
- **不支持**嵌套括号 `save(f(1))`
- 需要嵌套数据时，在 ViewModel 上提供带返回值的方法

---

## 主题与颜色

### 应用主题

```vue
<template name="settings" theme="onevra">
  ...
</template>
```

### 颜色写法

```vue
<!-- 静态 -->
<text color="#3b82f6">十六进制</text>
<text color="#38f">简写</text>
<column background="transparent">透明</column>
<text color="text-muted">主题色名</text>

<!-- 动态 -->
<text :color="theme.accent.alpha(0.85)">半透明强调色</text>
```

### 主题 token

```js
theme.dark              // bool：是否深色模式
theme.accent            // 颜色 token
theme.accent.alpha(0.5) // 调整透明度
theme.space(2)          // 2 个间距单位
theme.radius            // 圆角基准值
theme.spacing           // 间距基准值
theme.fontSize          // 字号基准值
```

### 主题色名表

| 色名 | 用途 |
| --- | --- |
| `background` | 窗口背景 |
| `surface` / `surface-hover` / `surface-pressed` | 卡片/控件表面 |
| `border` | 边框 |
| `text` / `text-muted` | 主文本 / 次要文本 |
| `accent` / `accent-hover` / `accent-pressed` | 强调色 |
| `danger` / `warning` / `success` | 语义色 |
| `selection` / `focus` | 选区 / 焦点环 |

---

## 快捷键声明

```vue
<shortcuts>
  <shortcut mod="Cmd+Shift" key="P" global @press="openPalette" />
  <shortcut key="Escape" :when="hasSelection" @press="clearSelection" />
  <shortcut key="F5" @press="refresh" />
</shortcuts>
```

| 属性 | 必填 | 说明 |
| --- | --- | --- |
| `key` | ✅ | 键名 |
| `@press` | ✅ | 触发的动作 |
| `mod` | | 修饰键：`Cmd`/`Ctrl`/`Alt`/`Shift`/`Super` |
| `global` | | 窗口级快捷键 |
| `:when` | | 条件表达式 |

**键名**：字母 `A`-`Z`、数字 `0`-`9`、功能键 `F1`-`F12`、命名键 `Enter`/`Escape`/`Delete`/`Backspace`/`Tab`/`Space`/方向键等。

---

## 静态资源

```vue
<icon src="./icons/search.svg" size="16" />
<image src="./assets/cover.png" width="120" height="80" />
```

**规则**：
- 路径必须以 `./` 或 `../` 开头（相对 .mgv 文件）
- 扩展名限 svg/png/jpg/jpeg
- `Load` 时读取并缓存
- 命名图标用 `name` 属性（`host.Icon` 注册）

---

## CLI 工具

### 校验命令

```bash
# 基础校验
go run ./cmd/mygo-dsl check ui/settings.mgv

# 详细验证，带修复建议
go run ./cmd/mygo-dsl validate ui/settings.mgv

# JSON 格式输出，适合 AI 解析
go run ./cmd/mygo-dsl validate --json ui/*.mgv

# 同时验证 DSL 和 ViewModel
go run ./cmd/mygo-dsl validate --vm vm.json ui/settings.mgv
```

### 其他命令

```bash
# 列出已注册组件及属性、事件
go run ./cmd/mygo-dsl components

# 生成 ViewModel 描述文件模板
go run ./cmd/mygo-dsl generate-vm --output vm.json

# 检查模板详情
go run ./cmd/mygo-dsl inspect ui/settings.mgv
```

---

## 预览器

免写 Go 代码预览模板：

```bash
go run ./cmd/mygo-dsl-preview ./ui --size 680x480
```

**特性**：
- 递归收集目录下的 `.mgv` 文件
- 宽松模式加载（未绑定变量显示 `⟨name⟩` 占位）
- 文件保存即热重载
- 加载错误显示在窗口顶部

---

## 线程模型

mygo 是即时模式 UI：**视图构建与 ViewModel 读写都在主线程**。

### 动作执行

- **配置了 `WithWindow`**：动作在**主线程**执行，可直接读写 ViewModel 字段
- **未配置 `WithWindow`**：动作在**独立协程**中执行，修改 UI 须经 `Window.Update()`

### 慢操作处理

```go
func (vm *MyVM) Save() {
    // 主线程，可直接读写字段
    vm.Status = "保存中..."
    
    // 慢操作放到后台
    go func() {
        doSlowWork()
        w.Update(func() { vm.Status = "完成" })
    }()
}
```

**切记**：不要在 goroutine 里直接改字段或调用 `Render`。

---

## 窗口自适应

声明 `auto-height` 后，窗口高度根据内容自动调整：

```vue
<template name="dialog" auto-height>
  <column padding="16" gap="8">
    <text>提示内容</text>
    <row gap="8">
      <button @click="cancel">取消</button>
      <button variant="primary" @click="confirm">确定</button>
    </row>
  </column>
</template>
```

```go
Content: ui.View(func(c *ui.Context) {
    doc.Render(c, "dialog")
    doc.FitWindow(w, "dialog")           // 根据内容调整窗口高度
    // 或带动画：
    // doc.FitWindowAnimated(w, "dialog", 200*time.Millisecond)
}),
```

---

## ViewModel 描述文件

ViewModel 描述文件（`.vm.json`）用于描述 ViewModel 结构，使检测程序可以在不运行 Go 代码的情况下验证 DSL 和 VM 的一致性。

### 格式

```json
{
  "version": 1,
  "viewModels": {
    "settings": {
      "type": "SettingsVM",
      "fields": {
        "autoStart": {"type": "boolean", "readonly": false},
        "query": {"type": "string", "readonly": false}
      },
      "actions": {
        "save": {},
        "search": {}
      },
      "functions": {
        "title": {"returns": "string"}
      }
    }
  }
}
```

### 使用

```bash
# 生成模板
go run ./cmd/mygo-dsl generate-vm --output settings.vm.json --view settings

# 验证 DSL + ViewModel
go run ./cmd/mygo-dsl validate --vm settings.vm.json ui/settings.mgv
```

### 验证内容

- DSL 中引用的变量/动作/函数是否在 ViewModel 中声明
- v-model 字段类型是否与组件期望类型匹配
- v-model 是否绑定到只读字段
- ViewModel 中未使用的字段（警告）

---

## 常见错误与排查

| 错误 | 修复 |
| --- | --- |
| 未知组件 "xxx" | 拼写检查；自定义组件先 `Register` |
| 属性 gap: 期望数字 | 静态值类型不符，改 `:gap="expr"` |
| 视图 "x" 未绑定 ViewModel | 补 `WithViewModel` 或 `WithLenient` |
| 未定义变量 "xxx" | 字段未导出/命名不匹配/mgv tag 写错 |
| 资源路径必须以 ./ 或 ../ 开头 | src 用相对路径 |
| 预览窗口空白 | `Render` 用模板 name 而非文件名 |
| 变量 "xxx" 不在 ViewModel 中 | 检查拼写或在 VM 描述文件中声明 |
| 动作 "xxx" 不在 ViewModel 中 | 检查拼写或在 VM 描述文件中声明 |
| v-model 字段 "xxx" 是只读的 | 移除 readonly 标记 |

---

## 与 Vue 的差异

| 特性 | Vue | mygo-dsl |
| --- | --- | --- |
| 渲染模式 | 虚拟 DOM + 响应式 | 即时模式，每帧重建 |
| 状态管理 | `data()`/`computed`/`watch` | Go 结构体字段即状态 |
| 逻辑位置 | `<script>` 块 | Go 侧（ViewModel） |
| 表达式 | 完整 JS | 受限子集（无赋值、箭头函数） |
| 组件生命周期 | Init/Mounted/Destroyed | 无（每次渲染浅拷贝新实例） |
| 快捷键 | 无内置声明 | `<shortcuts>` 声明式 |

---

## 验证清单

开发完成后，按以下清单验证：

- [ ] `go build ./...` 通过
- [ ] `go test ./...` 通过（涉及库代码改动时）
- [ ] `go run ./cmd/mygo-dsl validate <file.mgv>` 校验通过
- [ ] `go run ./cmd/mygo-dsl validate --vm <file.vm.json> <file.mgv>` 校验通过（推荐）
- [ ] `dsl.Load` 无错误（错误带 文件:行:列，逐条修复）
- [ ] 模板中每个变量/动作都能在 ViewModel 或 Host 中找到对应
- [ ] v-model 字段类型与组件匹配，且非 readonly
- [ ] ViewModel 描述文件与 Go ViewModel 结构保持一致
- [ ] 静态资源路径正确（`./` 或 `../` 开头）
- [ ] 主题属性已声明（`theme="onevra"`）

---

## 项目结构

```
mygo-dsl/
├── dsl/                  # 公开 API：Load / Document / Host / Register
├── internal/
│   ├── parser/           # .mgv 扫描与解析
│   ├── expr/             # 表达式词法/语法分析与求值
│   ├── schema/           # 组件属性表与静态值校验
│   ├── viewmodel/        # ViewModel 反射绑定与变更通知
│   ├── render/           # 节点树 → mygo ui 调用翻译
│   ├── assets/           # 静态资源路径解析与缓存
│   └── preview/          # 独立预览窗口与热重载
├── cmd/
│   ├── mygo-dsl/         # check / validate / components 命令
│   └── mygo-dsl-preview/ # 预览器 CLI
├── docs/                 # VitePress 文档站源码
├── skills/               # Agent Skills
└── examples/             # 可运行示例
```

---

## 相关资源

- 📖 在线文档：<https://xuejike.github.io/mygo-dsl/>
- 💻 GitHub：<https://github.com/xuejike/mygo-dsl>
- 📦 Go Reference：<https://pkg.go.dev/github.com/xuejike/mygo-dsl>
- 🔗 相关项目：[mygo-dsl-onevra](../mygo-dsl-onevra/) (onevra 组件扩展库)
