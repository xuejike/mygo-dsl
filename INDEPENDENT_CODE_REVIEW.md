# mygo-dsl 独立代码审查报告

- **审查日期**：2026-12-11
- **审查对象**：`D:\project\mygo\mygo-dsl` 整个仓库（main 分支，HEAD `3c9c2d5`，领先 origin/main 1 个提交）
- **审查方式**：独立全量审查。逐文件精读核心源码（约 1.2 万行 Go 代码含测试）、编写临时探针测试实证疑点（跑完即删）、直接核对 GOMODCACHE 中上游 `github.com/egoist/mygo@v0.11.1` 实际源码、逐篇核对文档与示例。
- **独立性声明**：本报告未参考仓库中已有的 `CODE_REVIEW_REPORT.md`，全部结论来自本次独立审查。
- **环境**：Windows / Go 1.27.4；依赖仅 `mygo v0.11.1`、`fsnotify v1.10.1`、`golang.org/x/sys`（**无 onevra 依赖**）。
- **基线验证**：`go test ./... -count=1` 全部通过；`go vet ./...` 无告警。`go test -race` 因本机无 gcc（CGO 不可用）无法执行，**凡涉及数据竞争的结论均基于静态分析 + 探针实证**，文中已注明。

## 严重度定义

| 级别 | 含义 |
| --- | --- |
| **P0 致命** | 核心功能不可用、渲染错误数据、崩溃或数据竞争 |
| **P1 高** | 重要机制失效 / 静默错误，用户难以察觉 |
| **P2 中** | 边界缺陷、语义陷阱、可维护性问题 |
| **P3 低** | 工程化、死代码、注释失真等 |

## 总体评价

项目分层清晰（parser → expr/schema → viewmodel/render → dsl 公开 API），"只加 DSL 不加组件"的定位合理，Load 期集中报错、渲染期容错日志的设计方向正确，`go test`/`go vet` 基线干净。

但审查发现**核心渲染链路存在多处架构级缺陷**：多视图共用单一 resolver 导致渲染串数据、i18n 目录完全不参与渲染、变更回调命名约定与 Go 方法名系统性错位、三个官方示例全部无法加载。更值得警惕的是，大量标注"XX 修复"（R2/R3/R9/R10/H3/C2/C3/A3/K2/V1/D1…）的注释**名不副实**——有的修复只改了注释、有的修复本身是死代码、有的"简化处理"直接放弃了修复目标。测试体系只验证"渲染不报错"，不验证渲染输出，导致上述缺陷全部漏检。文档站存在整篇虚构内容（`docs/performance/baseline.md`）。

**结论：当前状态不具备发布条件。** 建议按文末路线图先修复 P0，再重建"输出断言 + 示例加载"测试防线。

---

## 一、P0 致命问题

### P0-1 三个官方示例全部 Load 失败

**探针实证**：对 `examples/settings`、`examples/todo`、`examples/showcase` 的模板逐一调用 `dsl.Load`（按各示例 main.go 的绑定方式），**全部返回错误**：

| 示例 | 主要错误 |
| --- | --- |
| settings | `option` 未知组件（select/segmented 实际用 `options`/`labels` 属性，不存在 `<option>` 子标签） |
| todo | `option`/`shortcuts`/`shortcut` 未知组件（`<shortcuts>` 嵌在 `<template>` 内，而解析器只允许顶层 shortcuts 块）；modal 无 `@close` 事件 |
| showcase | `button-group`/`toolbar-separator`/`progress-bar`/`table-view`/`option`/`shortcuts`/`shortcut` 未知组件；`list` 与 `accordion` 不支持 v-model；modal/alert-dialog 无 `@close` 事件 |

组件 Spec 事实核对（`internal/mygoui/components.go`，90 个组件）：

- `list`：属性为 `state/count/selected/key/label/source`（L2581-2593），**无 `items` 属性**；行模板是 `<item>` 槽，作用域变量只有行号 `i`（L2647-2653）。
- `tree`：纯容器，无 items 属性。
- `select`/`segmented`/`combobox`：用 `options`/`labels` 属性，无 `<option>` 子标签。
- `modal`/`alert-dialog`：Spec 未声明任何事件，`@close` 无效。
- `accordion`：不支持 v-model；`collapsible` 用 `label` 而非 `title`。
- `tabs`：只渲染标签栏，**tab 内容子节点被丢弃**（内容需 `v-if="tab == N"` 自行切换）。
- `number-input`/`slider`：v-model 仅接受 `ModelFloat`（float64 字段），showcase 绑 int 字段在带 VM 加载时报类型错。
- 不存在 `progress-bar`、`table-view`、`button-group`、`toolbar-separator` 组件。

**连带后果**：`examples/README.md` 与 `docs/guide/getting-started.md` 指引用户 `go run ./examples/settings` 等，实际全部失败。示例是用户学习的第一入口，此问题直接摧毁项目可信度。

**深层缺陷**（即使修好标签也无法工作）：
- showcase 的 `OnTabChanged`/`OnUserSelected`/`OnAccordionChanged` 永不触发（字段名 `currentTab`/`selectedIdx`/`accordionIdx` 与回调计算名不匹配，见 P0-7）。
- todo 使用赋值/多语句事件与结构体成员访问（见 P0-5、P0-6）。
- 三个示例均未使用 `dsl.WithWindow`，动作走协程执行与渲染并发（见 P0-8）。

### P0-2 多视图渲染串数据：单 resolver 架构缺陷

- `internal/render/render.go` L144：`Renderer` 只有**一个** `resolver` 字段。
- `dsl/load.go` L472-486：`render.New` 只接收 `defaultResolution`——取**字母序第一个**视图的 resolver；没有任何按视图切换 resolver 的机制。
- **探针实证**：绑定 aview/bview 两个 ViewModel 后渲染 bview，插值显示的是 **aview 的数据**（探针输出 "FROM-A"）。
- `dsl/load.go` L562-569：logic 组件的 `ScopedResolver` 能力检查也用 `defaultResolution`，检查对象与实际渲染对象错位。

这是架构级缺陷：`WithViewModel(view, ptr)` 的公开 API 承诺按视图绑定，实现却只保留一个。多视图是文档明示支持的核心能力（api.md 示例即加载两个视图）。

**修复方向**：`Renderer.Render(view)` 时按视图名选择 resolver（`map[string]Resolver`），Scope/指纹/ID 注册表随之按视图隔离。

### P0-3 i18n 消息目录完全不参与渲染期 t()

调用链根因（已逐行确认）：

1. `internal/expr/expr.go` `callExpr.Eval` → `Renderer.CallFunc`（render.go L1722）→ 直通 `resolver.CallFunc`。
2. `render.go` L1591-1648：`GetVar` 中返回内置函数值（含 t/len/range 闭包）的分支是**死代码**——表达式函数调用根本不经过 GetVar。
3. `render.go` L1662-1720：`r.translate`（目录优先 + 缓存 + 语言切换清缓存）同样是**死代码**，无任何调用点。
4. `Host.Translate` 注册的 `functions["t"]` 直调宿主翻译函数，**绕过 Catalog**。

**探针实证**：`WithLocales`/`WithCatalog` 配置后，渲染期 `t()` 完全不查消息目录。`dsl/i18n.go` 的 LoadLocales/Catalog/Format 整条链路在渲染期无效（仅 `Check` 的 locales 选项引用，而该选项也是 no-op，见 P2）。

**连带**：`docs/performance/baseline.md` 宣称的"翻译缓存：无参数翻译结果缓存、语言变化时清空缓存"描述的正是这段死代码。

### P0-4 无 Host 时 t()/len()/range() 全部不可用

**探针实证**：不传 `WithHost` 时，`{{ t('key') }}`、`len(x)`、`range(n)` 均报"未定义的函数"，插值渲染原文/空。内置函数只存在于 `Host.RegisterBuiltinFunctions()` 与 `Host.Translate` 注册路径，渲染器自身不提供任何兜底。

问题在于：
- `docs/guide/expressions.md` L73 把 `len` 列为可用函数，未注明需 Host 注册（host.md L61 有注明，两处不一致）；
- `v-for="i in range(10)"` 是 parser.go L697 注释与多处文档的标准示例，无 Host 时直接失效；
- 与 P0-3 叠加：即使配置了 Host，若只配 `WithLocales` 不配 `Translate`，`t()` 依然不可用。

### P0-5 普通结构体成员访问不支持，文档/示例却广泛使用

- `internal/viewmodel/viewmodel.go` L216-222：`GetVar` 返回 `f.Value.Interface()` 裸值，无 `MemberAccessor` 包装、无反射回退。
- `internal/expr/expr.go` 成员访问仅支持 `MemberAccessor` 接口（theme/color 访问器实现了它）。
- **探针实证**：VM 含 `User struct{ Name string }` 字段时，`{{ user.Name }}` 报"类型不支持成员访问"。

违反此限制的官方内容：
- `docs/guide/components.md` outline 示例使用 `item.Name`；
- `examples/todo/views/todo.mgv` L46 `:value="item.done"`（item 为普通结构体）；
- `docs/guide/expressions.md` 自身明示了该限制——文档内部自相矛盾。

SKILL.md L70-71 诚实记录了限制并给出替代方案（VM 提供 `ItemName(i int) string` 方法），但文档站与示例没有遵循。

### P0-6 赋值/多语句事件不支持，todo 示例核心交互全部依赖它

- `internal/expr/expr_test.go` L172-173：表达式**明确拒绝赋值**（`a = 1` → 编译错误）。
- 事件动作走 `ParseActionCall`（render.go L1807-1827）：把整串文本当动作名。`@click="filter = 'all'"` → `CallAction("filter = 'all'")` → viewmodel.go L238-241 返回 `未定义的动作 "filter = 'all'"`。
- `@change="editIndex = index; toggleTodo()"`：`ParseActionCall` 取第一个 `(` 之前的全部文本为动作名 → `"editIndex = index; toggleTodo"`，同样未定义。分号多语句无任何解析支持。

`examples/todo/views/todo.mgv` L27-29、L46、L62-63 共 6 处使用这类写法——**todo 的过滤、勾选、编辑、删除交互全部失效**。模板语言不支持赋值是合理设计（逻辑在 Go 侧），但官方示例必须遵守自己的规则。

### P0-7 ViewModel 变更回调命名系统性错位，回调永不触发

`internal/viewmodel/viewmodel.go` L175-177：

```go
callbackName := "on" + upperFirst(name) + "Changed"
if act, ok := b.Actions[callbackName]; ok {
    act.Method.Call(nil)
}
```

`b.Actions` 的键是方法名经 `lowerFirst` 的结果。两套命名规则对不上：

| 场景 | 计算出的回调名 | Actions 实际键 | 结果 |
| --- | --- | --- | --- |
| 字段 `URL`，方法 `OnURLChanged` | `onUrlChanged` | `onURLChanged` | **永不触发** |
| mgv tag `page-size`，方法 `OnPageSizeChanged` | `onPage-sizeChanged` | `onPageSizeChanged` | **永不触发**（含连字符，不可能匹配任何 Go 方法） |
| showcase 字段 `currentTab`，方法 `OnTabChanged` | `onCurrentTabChanged` | `onTabChanged` | **永不触发** |

只有字段名与方法名恰好"模板名首字母大写 == 方法中段"的简单场景（如 `query`/`OnQueryChanged`）能工作。`skills/mygo-dsl/SKILL.md` L92 把同一套错误约定写成规范（"On + 模板字段名首字母大写 + Changed"），用户照做会写出 `OnUrlChanged` 这种非惯用 Go 命名才能勉强匹配。

**修复方向**：回调名应基于**方法名**反向匹配（遍历 `On*Changed` 方法，lowerFirst 后与字段名比对），而不是用模板名正向构造。

### P0-8 数据竞争：动作协程与渲染并发（静态分析 + 探针佐证）

- `render.go` L1794-1803 `dispatchAction`：有 `RunOnMain` 钩子时投递主线程；**否则 `go r.executeAction(...)`**。
- 三个官方示例均未使用 `dsl.WithWindow`/`WithRunOnMain` → 所有点击动作在独立协程中读写 ViewModel 字段，与 UI 线程每帧渲染读取同一内存**无同步**。
- `internal/preview/preview.go` `renderWithSnapshot`：无锁读 `s.errs`/`s.events`/`s.theme`，与 fsnotify watcher 协程的写并发。
- `dsl/display.go`：`Toggle` 存在解锁窗口期竞态、`Activate` 不持锁、`OnShow` 写 hook 无锁。

注：本机无 gcc，`-race` 无法执行；以上为代码路径静态分析结论，竞争双方（渲染读 / 动作写）均已在源码中定位。`docs/guide/syntax.md` L140 与 `custom-components.md` L63 宣称"动作在独立协程执行"是默认行为，但同文档 L71 又说 WithWindow 时走主线程——文档自相矛盾，且示例恰好都落在竞争路径上。

### P0-9 SetField 类型转换缺陷：乱码与回绕

`internal/viewmodel/viewmodel.go` L274-286：

```go
if v.Type().ConvertibleTo(f.Value.Type()) {
    f.Value.Set(v.Convert(f.Value.Type()))
    ...
case reflect.Uint, ...:
    f.Value.Set(reflect.ValueOf(uint64(val.(float64))).Convert(...))
```

- **float64/int → string**：Go 的 `ConvertibleTo` 对数值→string 为 true，`Convert` 执行的是 **rune 转换**。表达式算出 `65` 写回 string 字段得到 `"A"`，`20013` 得到 `"中"`——静默乱码，无任何报错。
- **float64 → uint**：负数（如 `-1`）经 `uint64(-1)` 回绕为 `18411111111111551615`。
- float64 → int 截断无范围检查（超出 int64 范围时行为未定义式回绕）。

v-model 写回（render.go L978）与 `toggle` 等内置动作都经过 SetField，属高频路径。

### P0-10 未防护的 panic 路径

1. **变更回调带参数即崩溃**：viewmodel.go L177 `act.Method.Call(nil)` 对带参回调（如 `OnQueryChanged(old, new string)`）直接 panic；调用方 `dsl/load.go` L769-779 `checkChanges` **无 recover**，panic 发生在 UI 主线程 → 整个应用崩溃。
2. **渲染期函数调用类型不匹配**：viewmodel.go L332 `callMethod` 只对 float64 实参做收窄，其他类型不匹配（如 string 传给 int 参数）→ `reflect.Call` panic。动作路径 `executeAction` 有 recover（render.go L1756-1760），但**渲染期 `CallFunc` 路径（evalExpr，render.go L1587 附近）无 recover** → 插值中一个类型不匹配的函数调用即可崩溃。
3. `expr.Compile` 有 recover，但 `parseUnary`/`Eval` 无递归深度防护，恶意/畸形深嵌套表达式可栈溢出。

---

## 二、P1 高风险问题

### P1-1 代码生成器实质失效（探针实证）

`cmd/mygo-dsl-gen` 是"mygo 升级后自动补齐组件 Spec"的核心机制，实际**产不出任何有效内容**：

- **根因**：`scanPackage`（main.go L263）按 `methods[构造函数名]` 查方法。上游 mygo 的构造函数返回 `Element`（如 `func Column(c *Context) Element`），全部属性/事件方法挂在 **`Element` 值接收者**上（`func (_handle Element) FontSize(...) Element`，api_gen.go L5551 等）。`methods["Column"]` 永远为空。
- **探针实证**：`scanPackage` 扫出 13 个组件（Box/Column/Grid/Row/Scroll/…），**全部 props=0 events=0**；运行生成器输出空 `SupplementProps`。
- `isPropMethod` 注释"A3 修复：支持 mygo 真实 API 形状（Element 值接收者，返回 Element）"（L351）——判断函数本身确实接受 Element 返回值，但**方法查找键根本没指向 Element**，修复无效。
- `hasRequiredParams`（L335-348）把**任何额外参数**（含变参）视为必需而跳过 → `Text(c, s)`、`Button(c, label)`、`Input(c, placeholder)` 等绝大多数组件永远不会被扫描。
- 输出统计误导：main.go L163-175 的 `suppCount` 统计的是"已存在组件数"，打印却是"N 个补充属性"（探针运行时打印"10 个补充属性"，产物 map 为空）。
- `parser.ParseDir`（L208）不过滤 `_test.go`，把 `ui_test` 包（22 个文件）一并扫描。
- `locateModule` 假设包路径前 3 段是模块路径（L201 `parts[3:]`），对非 github.com 域名的模块直接错位。
- getter 类型映射缺陷：`ui.Color`/`[]string` 落到 `Prop(any)`，生成的代码类型不匹配无法编译；kebab 事件名会生成 `OnValue-change` 这类非法 Go 标识符；`existingTags` 手工维护，与 components.go 已漂移。

### P1-2 SupplementProps 只进校验表、不进渲染

`internal/schema/schema.go` L227-242：生成器补充属性合并进 `comp.Props`（Load 期校验用），但手写 `Spec.Render` 并不读取这些属性。后果：**mygo 升级新增的属性"校验通过、渲染静默忽略"**——比报错更危险。与 P1-1 叠加，整个"上游升级自动适配"机制形同虚设。

### P1-3 组件前向引用不支持

**探针实证**：`<component name="aaa">` 中引用其后定义的 `<component name="bbb">`（含 `ns:bbb`）→ Load 报"未知组件"。模板内组件按声明顺序单遍编译，无两遍解析/拓扑排序。文档未声明此限制。

### P1-4 Find 跨视图串扰 + 条件节点句柄空壳

- `render.go` L489-495：注释"R10 修复：运行时注册表查找时限定视图，避免跨视图串扰"，代码却是"当前简化处理：如果 ID 存在就返回，但记录警告"——**既未限定视图，也未记录警告**。`idRegistry` 全视图共享。
- **探针实证**：`Find("不存在的视图", "plain")` 返回 `true`。
- 条件节点（v-if/v-else-if/v-else 为真的分支）经 `renderNodeSkipCond`（L1322-1334）渲染，**跳过 RegisterID 与标签指纹**（对比 renderNode L739-748）→ 运行时注册表无此 ID，Find 回退静态树查找，返回的 Handle **props 全空**（探针实证空壳句柄）。
- 动态 ID 句柄的 props 永不更新：renderSpec L848-851 是空注释占位（"这里简化处理"）。
- `RegisterID`（L550-560）中 Handle 的 values/rect/state 均为 TODO 空壳。

### P1-5 auto-height 指纹漏检条件节点

指纹唯一消费点是 `renderRootAutoHeight`（render.go L611-650）：指纹变化才更新内容尺寸测量。由于 P1-4 所述 `renderNodeSkipCond` 不累加标签指纹，**无文本/子节点的条件节点**（如 `<spacer v-if="x"/>`）切换时指纹不变 → auto-height 窗口高度不更新。有文本的节点靠 `collectText` 的文本指纹部分掩盖了此问题。

### P1-6 严格模式漏洞与静默 mock

`dsl/load.go`：
- L449：未绑定视图检查**仅在 `len(cfg.viewModels) > 0` 时执行**。一个 VM 都不传时，非宽松模式也静默给所有视图注入 mock resolver（L485）——`errors.md` L44 "非宽松模式下所有视图都要绑定"与实现不符。
- 未使用的组件声明判错，但未知属性只降级警告；`unknownPropError`（L1496-1498）是死代码。
- `checkLiteralType` 对 color/list 类型形同虚设（L1358-1363 直接放行）。

### P1-7 number-input 渲染期写状态

`internal/mygoui/components.go` L2077-2079：number-input 每帧把钳制后的值写回 VM 字段。**渲染期修改状态**违反即时模式渲染的纯读契约，与变更检测（快照对比）相互干扰，可能引发回调风暴或帧间抖动。

### P1-8 图标"懒注册"名不副实（SVG 与 Bitmap 行为不一致）

- `dsl/host.go` L175 注释："支持渲染期懒注册（渲染器实时查找，不做加载期快照）"。
- 实际：`dsl/load.go` L508-515 在 Load 期把 `host.icons` 中的 `*ui.SVG` **快照**进 `hostAccess.Icons`；`render.go` L1922-1927 `loadNamedIcon` 读的正是这份快照。**Load 之后注册的 SVG 图标永远不可见**。
- 只有 Bitmap 走实时闭包查找（load.go L516-539，注释与实现一致）。
- `docs/guide/assets.md` L54 "命名图标用 name 属性（渲染期解析）"误导：查找发生在渲染期，数据却是加载期快照。

### P1-9 Host 公开 API 中的 no-op 与虚假修复注释

- `Host.Components`/`Host.RegisterFunc` 是 no-op，注释却谎称"H3 修复"。公开 API 静默无效比报错更糟。
- `TryRegister` 在校验失败前已写入 `globalPrototypes`，失败后全局注册表被污染。
- `Load` 路径无锁读 `host.components`（与并发注册竞争）。
- `toInt`：float64/float32 分支用 int32 边界，与 int64 分支不一致，大数静默截断。
- `dsl/resolver.go` MockResolver.CallAction（viewmodel.go L412-418 同族）注释声称告警，实际 no-op。

### P1-10 display 包死锁与竞态

- `internal/display/display.go` `Manager.Recreate` **持锁调用回调**，回调若再入 Manager 方法即死锁。
- `dsl/display.go`：`Toggle` 解锁窗口期竞态、`Activate` 不持锁、`OnShow` 写 hook 无锁（见 P0-8）。

### P1-11 动画 goroutine 泄漏风险

`dsl/load.go` L752-755 `animateWindowSize`：每帧 `go func(){ Sleep; w.Update(tick) }()`，动画期间持续产生协程；停止依赖宿主显式调用 `CancelAnimations(view)`（L703）。窗口关闭/视图切换后若未取消，动画继续向已销毁窗口投递 Update。

---

## 三、P2 中风险问题

### 表达式与求值

| 问题 | 位置 |
| --- | --- |
| `||`/`&&` 返回 bool 而非操作数值（探针：`{{ name || 'fallback' }}` 空 name 渲染 `"true"`）。与 Vue 语义不同；SKILL.md L66 诚实记录，但文档站示例风格易误导 | internal/expr/expr.go |
| 不支持下标 `list[0]`、科学计数法 | internal/expr/expr.go |
| `expr.toBool` 与 `render.toBool`（L1969+）真值规则不一致 | expr.go / render.go |
| `ParseActionCall` 逗号分割不处理嵌套括号（SKILL.md L70 已声明限制，但应 Load 期报错而非渲染期"未定义动作"） | render.go L1807-1827 |
| parser `lookAhead` 每次全量 string 分配，热路径性能浪费 | internal/parser/parser.go |

### 渲染器

| 问题 | 位置 |
| --- | --- |
| `loadSVG` 资源缺失静默返回空 `&ui.SVG{}`，不记日志 | render.go L1908-1910 |
| `handlePtr` 缺通用 `GetField(any)` 回退（`listStatePtr` L1951-1956 有），compositeResolver 下 ui.Handle 字段取不到 | render.go L1930-1942 |
| overrides 仅对静态 ID 生效，动态 ID 覆盖层失效 | render.go L1003 |
| `errSeen` 上限 1000 触发时驱逐 500，错误去重窗口抖动 | render.go L1880-1897 |
| `GetVar` 内置函数值分支、`r.translate` 目录优先逻辑为死代码（见 P0-3/P0-4） | render.go L1591-1648、L1662-1720 |

### ViewModel

| 问题 | 位置 |
| --- | --- |
| `TakeSnapshot` 用 `Interface()` 存 slice/map，共享底层数组；原地 append/改元素后 DeepEqual 检测不到变更 | viewmodel.go L140 |
| `callMethod` 与 dsl/load.go L1791 重复实现，收窄规则两处维护 | viewmodel.go L332 / load.go |

### 扩展机制（ext）

| 问题 | 位置 |
| --- | --- |
| `Define` 拒绝 nil Render → render.go L951-964 的反射回退路径对已注册组件**不可达**（死路径） | ext/node.go |
| `Layout` 零值 `ui.Color{}` 被跳过，无法显式设置透明色；border 宽度硬编码 1 | ext/node.go |
| `ApplyFallback` 静默跳过未知属性，扩展组件拼错属性无提示 | ext/node.go |
| `Bool()` 真值规则与 expr.toBool 不一致 | ext/node.go |

### i18n

| 问题 | 位置 |
| --- | --- |
| `formatMessage` 注释声称支持 `{name}` 占位，实际仅位置参数 | dsl/i18n.go |
| plural 分支 TODO，ICU 原文直接泄漏到界面 | dsl/i18n.go |
| `Format` 无 zh-CN→zh 回退链 | dsl/i18n.go |

### CLI 与预览器

| 问题 | 位置 |
| --- | --- |
| `WithStrictNs`/`WithCheckLocales` 为 TODO no-op（注释"K2 修复：添加未实现警告"，实际连警告都没有） | dsl/check.go L40-55 |
| `checkFiles` map 迭代顺序不定，多文件错误输出顺序不稳定 | cmd/mygo-dsl/main.go |
| preview 未知选项当文件路径处理；多文件参数仅 `files[0]` 生效 | cmd/mygo-dsl-preview/main.go |
| `renderGallery` TODO 占位 | internal/preview/preview.go L382-401 |
| `watchDir` 只监听启动时已存在的目录 + Create 事件，运行期新建子目录不监听 | internal/preview/preview.go |
| `config.repeat` 未使用（文档已标"预留"，一致，但 CLI 接受参数不提示） | internal/preview/preview.go |

### 工具函数

| 问题 | 位置 |
| --- | --- |
| `ToKebabCase` 缩写逐字母加杠：`URL`→`u-r-l`（影响生成器标签推导与自定义组件命名） | internal/strutil/strutil.go |
| reflectmeta 死代码 `toKebabCase`/`colorTypeName`、硬编码 PkgPath | internal/reflectmeta/meta.go |

---

## 四、文档与示例一致性（专项）

### 4.1 整篇虚构：docs/performance/baseline.md

逐项核对，以下内容**在代码库中不存在**：

| 文档宣称 | 核实结果 |
| --- | --- |
| `mygo-dsl gen` 命令：go/packages 读 ViewModel 生成 `*_mgv_gen.go`、`--check`、`--fallback` | cmd/mygo-dsl 只有 check/components/inspect；mygo-dsl-gen 生成的是组件 Spec，不是 ViewModel 代码。**命令不存在** |
| `WithPure` / `WithoutCache` 选项 | 全仓库 grep 无任何匹配 |
| 依赖分析与失效缓存、帧内记忆化（同名同参一帧一次）、调用参数定长栈缓冲 | 无对应实现 |
| 翻译缓存（无参缓存、语言切换清空） | 指向死代码 r.translate（P0-3） |
| "基准结果"小节 | 只列 benchmark 名字，**没有任何数值**；"达到 baseline.md 的 1.2 倍"无参照物 |
| 解释器与生成代码一致性测试、-race 测试 | 无此类测试 |

该文档会严重误导性能评估与生产选型（"生产环境用生成代码"根本不可行）。建议整篇重写或删除。

### 4.2 其余文档错误清单

| 文档 | 问题 |
| --- | --- |
| docs/guide/getting-started.md | ① `Window.SetContent` **上游不存在**（核对 mygo v0.11.1：正确方式是 `WindowOptions.Content`），示例代码无法编译；② 指引运行的 examples/settings 实际 Load 失败（P0-1）；③ "onevra 自动拉取"不实——go.mod 无 onevra 依赖 |
| docs/guide/host.md | ① L108 `Theme` 签名应为 `func(*ui.Context)`（theme.go L14），文档写 `func()`；② L112 "统一应用 onevra"与 render.go L588-594 矛盾——未注册的主题直接报错 |
| docs/guide/theming.md | L5 "自动应用**内置** onevra 主题"与 theme.go L10-11 注释"核心库不内置任何第三方主题"直接矛盾；onevra 需扩展库注册 |
| docs/guide/introduction.md | L6/L29/L43 宣称组件映射自"mygo ui 与 onevra 组件库"，核心实际只映射 mygo ui，onevra 仅出现在占位框提示文案（render.go L788-789） |
| docs/reference/api.md | L65 `Theme(name string, fn func())` 签名错误且标"（预留）"，实际已实现并参与渲染 |
| docs/guide/components.md | outline 示例 `item.Name` 违反自家成员访问限制（P0-5） |
| docs/guide/syntax.md L140、custom-components.md L62-72 | "动作在独立协程执行"与 WithWindow 时主线程执行矛盾；custom-components.md L63 与 L71 自相矛盾 |
| docs/guide/expressions.md | L73 `len` 未注明需 Host 注册（与 host.md L61 不一致） |
| docs/reference/errors.md | L44 "非宽松模式下所有视图都要绑定"与实现漏洞不符（P1-6） |
| examples/README.md | 学习路径指引的三个示例全部 Load 失败 |
| skills/mygo-dsl/references/components.md | L135 "source：schema 中声明（渲染期未使用）"与 components.go L2606-2616 矛盾——count==0 时 source 参与渲染 |
| docs/skill.md | 称 references/components.md 为"内置组件**完整**属性表"，实际仅覆盖约 15 个组件（共 90 个） |

### 4.3 正面评价

- `skills/mygo-dsl/SKILL.md` 质量明显高于文档站：诚实记录 `||` 返回布尔、成员访问/下标/嵌套括号限制、range 需 Host 注册、image 位图为占位实现。**但 L92 回调命名约定与实现缺陷同源（P0-7），需随实现一起修正。**
- preview.md / cli.md 对 `--repeat` 标注"🚧 预留"，与实现一致。
- viewmodel.md、shortcuts.md、expressions.md 主体与实现基本一致。
- inspect.md 的 JSON schema 描述与 dsl/inspect.go 实现一致。

---

## 五、测试与工程化

### 5.1 测试防线失效（本报告多数 P0 漏检的根因）

- **dsl 包测试只用 `ui.NewTester` 渲染、不断言输出文本**。Tester 提供 Texts/Find 能力但未被使用——渲染串数据（P0-2）、t() 失效（P0-3）、`||` 渲染 "true" 等全部"测试通过"。
- **三个官方示例没有任何 Load 测试**，全部加载失败而 CI 全绿。
- `internal/mygoui/reconcile_test.go` 只对账构造函数、**不查属性漂移**；gen 与 test 的排除清单不一致；依赖 `ui/api_gen.go` 缺失时 `t.Skipf` 静默失效。
- 无测试文件的包：`internal/preview`、`internal/strutil`、`cmd/mygo-dsl`、`cmd/mygo-dsl-preview`。
- `-race` 未纳入可执行验证（本机缺 gcc；CI 应强制 Linux + CGO 跑 race）。

### 5.2 注释可信度问题

仓库中大量"修复编号"注释与实现脱节，抽样：

| 注释 | 实际 |
| --- | --- |
| R10 修复：Find 限定视图（render.go L490） | "简化处理"直接返回，未限定也未告警 |
| H3 修复（host.go Components/RegisterFunc） | no-op |
| A3 修复：支持 Element 值接收者（gen main.go L351） | 方法查找键错误，产出恒为空 |
| K2 修复：添加未实现警告（check.go L39/L48） | 连警告都没有 |
| V1 修复：类型不匹配返回错误而不是 panic（viewmodel.go L248） | ConvertibleTo 放行 rune 转换/uint 回绕（P0-9） |
| host.go Icon "实时查找不做快照"（L175） | SVG 走加载期快照（P1-8） |

这类注释比没有注释更危险：审查者与后续维护者会误以为风险已消除。建议全面清理，未实现的写 TODO 并链接 issue。

### 5.3 其他工程化观察

- 死代码清单：`unknownPropError`（load.go L1496-1498）、GetVar 内置函数值分支与 r.translate（render.go）、reflectmeta.toKebabCase/colorTypeName、ext 反射回退路径（对已注册组件不可达）。
- `.exe` 二进制与 `docs/.vitepress/dist` 存在于工作区但**已被 .gitignore 正确排除，未入库**（核实 `git ls-files`）。
- go.mod 依赖干净，无冗余依赖。
- 错误聚合（"多个错误:" + 文件:行:列）与渲染期错误去重日志的设计是好的，应保留。

---

## 六、上游兼容性（mygo v0.11.1）

**核对方式**：直接阅读 GOMODCACHE `github.com/egoist/mygo@v0.11.1` 源码。

### 6.1 当前兼容性：良好

- 所有被使用的上游 API 均存在且签名匹配：`ui.Context`、`Element` 链式方法、`ui.List/ListState`、`ui.ParseSVG`、`Window.Update/Invalidate/CapturePage/SetContentSize`、`mygo.RunOnMain` 等。
- 线程语义核对无误：`RunOnMain` 主线程内联/协程投递等待、`Window.Update` 异步、`Invalidate` 任意协程安全——dispatchAction 的主线程投递设计与之匹配。
- **唯一例外**：`Window.SetContent` 不存在（仅出现在 getting-started.md 示例，见 4.2）。

### 6.2 升级机制：失效

mygo 升级时的适配链路本应是"gen 扫描 → SupplementProps → schema 合并 → 渲染"，实际：

1. gen 扫不出任何属性（P1-1）；
2. 即使扫出，SupplementProps 只进校验不进渲染（P1-2）；
3. reconcile 测试不查属性漂移（5.1）。

**结论**：当前代码与 v0.11.1 兼容，但升级 mygo 后新增属性/组件会静默失效，无任何防线。

---

## 七、修复路线图（建议优先级）

### 第一阶段：止血（P0）

1. **重写三个官方示例**，使其与真实组件 Spec 一致，并加入 `TestExamplesLoad` 防回归（P0-1）。
2. **Renderer 按视图持有 resolver**，Render 时切换；logic 组件检查同步修正（P0-2）。
3. **打通 t() 调用链**：callExpr 求值时先查渲染器内置函数（复活 GetVar/translate 分支或改为 CallFunc 前置拦截），Catalog 优先、Host.Translate 兜底（P0-3/P0-4）。
4. **回调匹配改为方法名反向推导**；`Call(nil)` 前检查方法签名，带参回调跳过或传零值并记日志；checkChanges 加 recover（P0-7/P0-10）。
5. **SetField 禁止数值→string 的 Convert**，显式 strconv 格式化或报错；uint 负数、int 越界报错（P0-9）。
6. **渲染期 CallFunc 路径加 recover**；expr 求值加深度上限（P0-10）。
7. 示例统一接 `WithWindow`；preview/display 的共享状态加锁（P0-8）。
8. 成员访问：要么为普通结构体提供反射回退（GetVar 包装 MemberAccessor），要么在 Load 期对 `x.y` 表达式做类型检查报错，并修正文档示例（P0-5）。
9. 事件语法：Load 期检测赋值/分号写法并给出明确错误（"不支持赋值，请在 ViewModel 中定义方法"），杜绝渲染期才发现（P0-6）。

### 第二阶段：重建防线（P1 + 测试）

1. dsl 测试改用 Tester.Texts 断言渲染输出；为多视图、i18n、回调、v-model 写回补语义级测试。
2. 修复 gen：按构造函数**返回类型**查方法、支持 Element 值接收者、变参不算必需、过滤 _test.go；SupplementProps 落地到渲染（或明确废弃该机制并手写维护）。
3. Find 按视图隔离 idRegistry；renderNodeSkipCond 补齐 RegisterID 与指纹；动态 ID props 更新。
4. 严格模式覆盖"零 VM"场景；Icon 统一为实时查找（或修正注释与文档）。
5. CI 强制 `-race`（Linux + CGO）。

### 第三阶段：清理（P2/P3 + 文档）

1. 重写或删除 baseline.md；修正 4.2 清单全部文档错误；SKILL.md 回调约定随实现更新。
2. 清理死代码与失真"修复"注释；统一 toBool/Bool 真值规则；strutil 缩写处理。
3. number-input 钳制移出渲染期；display 锁序整改；动画协程生命周期管理。

---

## 附录 A：探针实证记录

探针为临时测试文件（`dsl/zz_review_probe_test.go`、`dsl/zz_review_examples_probe_test.go`、`cmd/mygo-dsl-gen/zz_probe_test.go`），审查结束后已删除，删除后 `go test ./... -count=1` 与 `go vet ./...` 复验通过、工作树干净。

| # | 探针 | 结果 |
| --- | --- | --- |
| 1 | 双视图双 VM，渲染字母序第二个视图 | 显示第一个视图的数据（"FROM-A"）→ P0-2 |
| 2 | 三个官方示例按各自 main.go 方式 Load | 全部失败，错误清单见 P0-1 |
| 3 | `{{ name || 'fallback' }}`，name 为空 | 渲染 `"true"` → P2 |
| 4 | 无 Host 时 t()/len()/range() | 均"未定义的函数" → P0-4 |
| 5 | WithLocales/WithCatalog 后渲染 t() | 目录不参与，走 Host.Translate 或失败 → P0-3 |
| 6 | `{{ user.Name }}`（普通结构体字段） | "类型不支持成员访问" → P0-5 |
| 7 | `Find("不存在的视图", "plain")` | 返回 true；条件节点句柄 Prop 全空 → P1-4 |
| 8 | 前向引用模板内组件 | "未知组件" Load 失败 → P1-3 |
| 9 | scanPackage 直调 | 13 组件全部 props=0 events=0；生成器输出空 map 但打印"10 个补充属性" → P1-1 |
| 10 | 上游源码核对 | Window.SetContent 不存在；Element 值接收者方法形状确认 → 4.2 / P1-1 |

## 附录 B：审查覆盖范围

- **精读**：dsl（load/host/theme/resolver/check/display/i18n/inspect/shortcuts/doc/strutil）、internal/render（render/theme）、internal/expr、internal/parser、internal/viewmodel、internal/schema、internal/mygoui（components/reconcile_test/generated_specs）、internal/preview、internal/assets、internal/display（含平台文件）、internal/reflectmeta、dsl/ext（ext/node）、cmd 全部四个命令、reflectmeta。
- **文档全量核对**：docs/guide 全部 14 篇、docs/reference 3 篇、docs/performance/baseline.md、docs/skill.md、skills/mygo-dsl（SKILL.md + references/components.md）、examples/README.md。
- **上游核对**：GOMODCACHE `github.com/egoist/mygo@v0.11.1`（ui/api_gen.go、ui/frame.go、ui/actions.go、window 相关）。
- **未覆盖/受限**：`-race` 动态验证（无 gcc）；examples 的 GUI 实际运行效果（无头环境，仅验证 Load 与代码路径）；docs/.vitepress 构建产物。

*报告完。本文件为独立审查产出，未修改仓库任何既有文件（探针已清理）。*