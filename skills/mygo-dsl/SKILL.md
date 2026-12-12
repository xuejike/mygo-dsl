---
name: mygo-dsl
description: 编写与校验 mygo-dsl 的 .mgv 界面模板和 Go ViewModel 绑定代码。当用户要求为 mygo 桌面应用编写 .mgv 模板、声明式界面、DSL 视图、ViewModel 绑定、自定义组件注册、快捷键声明，或使用 mygo-dsl-preview 预览模板时使用本 skill。
---

# mygo-dsl 模板开发

mygo-dsl 是面向 mygo 桌面 UI 框架的 Vue 风格声明式 DSL：`.mgv` 模板描述界面，Go 结构体（ViewModel）承载状态与逻辑。模块路径 `github.com/xuejike/mygo-dsl`，公开 API 在 `dsl` 包。

**项目定位：只加 DSL，不加组件。** 内置组件全部映射自 mygo `ui` 与 onevra 组件库的既有能力，本项目不实现新的 UI 组件；自定义组件是宿主注册自己组件的机制。不要向本库添加新组件实现——需要新组件时，在宿主侧实现并通过 `dsl.Register` 注册。

## 工作流程

1. **写模板**：新建/修改 `.mgv` 文件（语法见下）。
2. **写 ViewModel**：Go 结构体指针，字段即状态、方法即动作/函数。
3. **创建 ViewModel 描述文件**（可选但推荐）：创建 `.vm.json` 文件描述 ViewModel 结构，用于提前验证 DSL 和 VM 的一致性。
4. **加载渲染**：`dsl.Load(fsys, files, dsl.WithViewModel(视图名, &VM{}))`，每帧 `doc.Render(c, 视图名)`。
5. **验证**：
   - 基础验证：`go build ./...` + `go test ./...`
   - DSL 语法验证：`go run ./cmd/mygo-dsl validate <file.mgv>`
   - DSL + ViewModel 验证：`go run ./cmd/mygo-dsl validate --vm <file.vm.json> <file.mgv>`（推荐）
   - 预览：`go run ./cmd/mygo-dsl-preview <目录>`（变量显示 `⟨name⟩` 占位）

### ViewModel 描述文件

ViewModel 描述文件（`.vm.json`）用于描述 ViewModel 结构，使检测程序可以在不运行 Go 代码的情况下验证 DSL 和 VM 的一致性：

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

使用 `--vm` 参数验证时，会检查：
- DSL 中引用的变量/动作/函数是否在 ViewModel 中声明
- v-model 字段类型是否与组件期望类型匹配
- v-model 是否绑定到只读字段
- ViewModel 中未使用的字段（警告）

生成 VM 描述文件模板：`go run ./cmd/mygo-dsl generate-vm --output <file.vm.json> --view <viewName>`

详细格式见 [docs/vm-descriptor-spec.md](docs/vm-descriptor-spec.md)。

## .mgv 硬性规则

- 顶层**只允许** `<template name="..." [theme="onevra"]>` 和 `<shortcuts>`；`<script>` 会报错，逻辑一律放 Go 侧。
- 视图 `name` 跨文件唯一；`Render` 用模板 name（不是文件名）选择视图。
- 注释 `<!-- ... -->`；自闭合 `<divider />` 合法。
- 属性四形态：静态 `gap="12"`、动态 `:gap="expr"`、事件 `@click="action"`、无值 `fill`（= true）。
- 指令：`v-if` / `v-else-if` / `v-else`（相邻兄弟构成条件链）、`v-for`、`v-model`。
- 插值 `{{ expr }}` 用于文本内容。
- 建议每个 template 都写 `theme="onevra"` 以启用主题 token。

### v-for 陷阱

```vue
<row v-for="n in range(3)">{{ n }}</row>          <!-- n 是元素值 0/1/2，不是下标 -->
<row v-for="(item, i) in items">{{ i }} {{ item }}</row>  <!-- 需要下标用双变量 -->
```

- 右侧必须求值为切片/数组；`range(n)` 需宿主调用 `host.RegisterBuiltinFunctions()`。
- 循环变量只在子树内有效；事件触发时自动恢复捕获的作用域。

### v-model 类型对应

| 组件 | Go 字段类型 |
| --- | --- |
| switch | bool |
| tabs | int |
| text-input | string |
| number-input | float64 |

## 内置组件速查

布局：`column` `row`（`align="start|center|end"`）`scroll` `divider`
内容：`text`（`font-size` `color` `single-line` `bold` `cursor="pointer"`）`icon`（`src` 文件路径 / `name` 命名图标、`size` `color`）`image`（`src` `width` `height`，位图加载暂为占位实现）
交互：`button`（`variant="primary|outline|secondary|ghost"`，文本内容即按钮文字，`@click`）`switch`（`label` `hide-label`）`tabs`（`:labels="['a','b']"` `segmented`，内容用 `v-if="tab == 0"` 自行切换）`text-input`（`placeholder` `label` `bare` `bind`，`@change` `@submit`）`number-input`（`min` `max` `step` `width`）
列表：`list`（`state`→ui.ListState 字段名、`count`、`selected`→int 字段名、`keep-accent`、`key`、`label`，`@submit` `@change`）+ `<item>`（行模板，作用域变量 `i` 为行号）+ `<empty>`（空态）。list 是虚拟化的，只渲染可见行。

通用布局属性：`padding="12 18"`（1~4 个数字）、`gap`、`grow`、`fill`、`width`、`height`、`radius`、`background`、`border`。

颜色三种写法：`#rrggbb`/`#rgb`、`transparent`、主题色名（`text-muted` `surface` `accent` `danger` 等，kebab/camel 均可）；动态用 `:color="theme.accent.alpha(0.85)"`、`:gap="theme.space(2)"`。

资源路径：必须 `./` 或 `../` 开头的相对路径（相对 .mgv 文件），扩展名限 svg/png/jpg/jpeg，Load 时校验存在性；命名图标用 `name` 属性（`host.Icon` 注册），`src` 只接受文件路径。

完整属性表见 [references/components.md](references/components.md)。

## 表达式要点

- 数字统一 float64；字符串单双引号；数组字面量 `[1, 2]`；三元 `a ? b : c`。
- `==`/`!=` 按字符串化比较；`+` 两侧都是字符串时拼接；`&&`/`||` 短路返回布尔。
- 真值：非零数字、非空字符串为真；nil 为假。
- 变量解析顺序：作用域变量 → `theme` → ViewModel 字段 → Host 变量。
- 函数：ViewModel 带返回值方法 → Host 函数（`t()` 翻译、`range`、`len`）。
- **不支持**：普通结构体的 `.字段` 访问（除非实现访问器接口）、下标取值 `list[0]`、事件参数嵌套括号 `save(f(1))`。
- 需要嵌套数据时，在 ViewModel 上提供带返回值的方法，如 `func (vm *T) ItemName(i int) string`。

## ViewModel 约定

```go
type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`        // 显式命名
    Query     string                          // 默认名 = 首字母小写 query
    Token     string `mgv:"-"`                // 不暴露
    Version   string `mgv:"version,readonly"` // 只读，v-model 写回会报错
}

func (vm *SettingsVM) Save()               {} // 无返回值/仅 error → 动作，@click="save"
func (vm *SettingsVM) Remove(i int) error  { return nil } // 动作可带参
func (vm *SettingsVM) Title() string       { return "设置" } // 有返回值 → 函数 {{ title() }}
func (vm *SettingsVM) OnQueryChanged()     {} // query 变化后帧末自动回调
```

- 命名：首字母小写；连续大写整体小写（URL→url），混合保留（HTTPServer→httpServer）。
- 方法名同样首字母小写后供模板调用；float64 实参按方法签名自动收窄为 int 等。
- 特殊字段类型：`ui.ListState`（list state）、`ui.Handle`（text-input bind）、`func(int) any`（list key）、`func(int) string`（list label）。
- 变更回调名：`On` + 字段名首字母大写 + `Changed`（P0-7 修复：按方法名反向推导匹配，支持 `URL`→`OnURLChanged` 等惯用 Go 命名）。
- 非宽松模式下绑定了任意 ViewModel 时，所有视图都必须绑定；预览/免绑定场景用 `dsl.WithLenient()`。

## Host 与自定义组件

```go
host := dsl.NewHost()
host.Translate(i18n.T)              // 模板中 t('key', args...)
host.RegisterBuiltinFunctions()     // range(n) / len(x)
host.Icon("search", svg)            // <icon name="search" />
host.Bind("appVersion", &ver)       // 全局变量
host.Action("quit", fn)             // 全局动作
host.Func("formatSize", fn)         // 全局函数
// 解析顺序：ViewModel 优先，Host 兜底；提供 Host 后可用 toggle('boolField')
```

自定义组件：结构体原型，导出字段=属性（kebab/camel→PascalCase 映射），`On<Event> func()` 字段=事件出口，`Render(c *ui.Context)` 方法=渲染逻辑；接口/指针字段可由 `dsl.WithProvide(...)` 注入依赖。

```go
dsl.Register(&Badge{})                 // 标签名 = 类型名 kebab-case；出错 panic
dsl.TryRegister(&Badge{}, dsl.As("tag")) // 返回 error 版本
```

## 快捷键

```vue
<shortcuts>
  <shortcut mod="Cmd+Shift" key="P" global @press="openPalette" />
  <shortcut key="Escape" :when="hasSelection" @press="clearSelection" />
</shortcuts>
```

`key` 与 `@press` 必填；mod：Cmd/Ctrl/Alt/Shift/Super(Win/Meta)；键名：字母/数字/F1-F12/Enter/Escape/Delete/Backspace/Tab/Space/方向键/Home/End/PageUp/PageDown/Insert；`global`=窗口级；`:when` 每帧求值决定是否生效。

## 常见错误对照

| 错误 | 修复 |
| --- | --- |
| 未知组件 "xxx" | 拼写检查；自定义组件先 Register |
| 属性 gap: 期望数字 | 静态值类型不符，改 `:gap="expr"` |
| 视图 "x" 未绑定 ViewModel | 补 WithViewModel 或 WithLenient |
| 未定义变量 "xxx"（渲染日志） | 字段未导出/命名不匹配/mgv tag 写错 |
| 资源路径必须以 ./ 或 ../ 开头 | src 用相对路径 |
| 预览窗口空白 | Render 用模板 name 而非文件名 |
| 变量 "xxx" 不在 ViewModel 中 | 检查拼写或在 VM 描述文件中声明该字段 |
| 动作 "xxx" 不在 ViewModel 中 | 检查拼写或在 VM 描述文件中声明该动作 |
| v-model 字段 "xxx" 是只读的 | 移除 readonly 标记或使用其他可写字段 |

## 验证清单

- [ ] `go build ./...` 通过
- [ ] `go test ./...` 通过（涉及库代码改动时）
- [ ] `go run ./cmd/mygo-dsl validate <file.mgv>` 校验通过（含自定义组件时在宿主项目内校验）
- [ ] `go run ./cmd/mygo-dsl validate --vm <file.vm.json> <file.mgv>` 校验通过（推荐：验证 DSL 和 ViewModel 一致性）
- [ ] Load 无错误（错误带 文件:行:列，逐条修复）
- [ ] 模板中每个变量/动作都能在 ViewModel 或 Host 中找到对应
- [ ] v-model 字段类型与组件匹配，且非 readonly
- [ ] ViewModel 描述文件（`.vm.json`）与 Go ViewModel 结构保持一致
