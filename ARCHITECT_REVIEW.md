# mygo-dsl 架构师审查报告

> 审查方式：直接审查源码，未参考仓库内已有的审查、修复、验证报告。
> 审查范围：`dsl/`、`dsl/ext/`、`internal/{parser,expr,render,viewmodel,schema,assets,mygoui,reflectmeta,display,preview}`、`cmd/*`、CI、文档、示例。
> 基线：Go 1.27.4，mygo v0.11.1，工作区有 41 项未提交变更。
> 验证手段：`go vet`、`go test`、`go test -cover`、`gofmt -l`。另写了临时探针测试复现缺陷，探针已删除，未留在仓库中。
> 证据等级：**[已复现]** 用探针测试跑出了现象；**[代码确认]** 由代码阅读得出，未动态复现。

---

## 1. 总体结论

**评级：B-。适合内部项目使用，不建议作为对外稳定库发布。**

设计思路是对的：`.mgv` 模板由 parser 解析成 AST，`dsl` 加载器把它编译成 `render.Node`，再由声明式的 `ext.Spec` 同时驱动加载期校验和渲染。"加载期一次性校验，渲染期不再解析"的方向值得保留。

问题集中在四类：

1. 线程模型的实现与文档承诺相反。
2. 渲染器持有"当前视图"的可变状态，事件执行时再读取它，多视图场景有串数据风险。
3. 表达式与 v-for 有已复现的功能缺陷，其中一个会让整帧画面丢失，一个会让文档示例跑不通。
4. 多个公开 API 是空实现或半实现，调用方无法察觉。

工程化方面，核心渲染器覆盖率只有 25.8%，46 个文件未通过 gofmt，CI 的 Go 版本与 `go.mod` 不一致。

### 1.1 维度评分（5 分制）

| 维度 | 评分 | 简评 |
|---|---|---|
| 架构分层 | 3.5 | 分层合理，但 `load.go`（约 1800 行）、`render.go`（约 2250 行）职责过重 |
| 代码实现逻辑 | 3.0 | 有已复现的功能缺陷，也有语义陷阱 |
| 并发与线程安全 | 2.0 | 实现与文档矛盾，存在数据竞争 |
| 功能完整度 | 3.0 | 组件覆盖广，但多个公开 API 为占位 |
| 可扩展性 | 3.5 | `ext.Spec` 设计好，但全局可变状态限制了多实例与测试隔离 |
| 错误处理与可诊断性 | 3.5 | 错误带 `文件:行:列`，体验好；"警告"与"错误"的边界不一致 |
| 测试与质量保障 | 2.5 | 测试全绿，但覆盖不均，下文复现的缺陷均无对应用例 |
| 工程化 | 2.5 | CI 版本错配，格式不统一，缺少静态检查 |
| 文档一致性 | 3.0 | 文档完整，但有与实现不符的承诺 |

### 1.2 实测数据

| 项目 | 结果 |
|---|---|
| `go vet ./...` | 通过 |
| `go test ./...` | 全部通过 |
| 覆盖率 | `render` 25.8%、`mygoui` 8.7%、`viewmodel` 48.0%、`ext` 52.0%、`schema` 56.0%、`dsl` 60.2%、`expr` 72.4%、`parser` 81.0%；`cmd/mygo-dsl`、`internal/preview`、`internal/strutil` 为 0%；`cmd/mygo-dsl-gen` 30.2% |
| `gofmt -l .` | 46 个文件不合规，含 `load.go`、`render.go`、`viewmodel.go`、`parser.go`、`expr.go`、`host.go` |
| `go test -race` | 本机 `CGO_ENABLED=0`，无法运行，未做动态竞态验证 |
| 源码规模 | 非测试 Go 代码约 1.39 万行 |

---

## 2. 架构评估

### 2.1 现有结构

```
.mgv 文件 → internal/parser（AST）
          → dsl.Load（校验 + 编译为 render.Node，依赖 schema.Registry / ext.Spec）
          → internal/render.Renderer（每帧渲染，表达式由 internal/expr 求值）
          → internal/viewmodel.Binding（反射绑定 Go 结构体：字段、方法、变更回调）
```

组件通过 `ext.Define` 声明 Spec；`internal/mygoui` 声明核心组件，扩展库声明带命名空间的组件，宿主通过 `dsl.Register` 注册 Go 结构体组件。

### 2.2 优点

- Spec 同时驱动校验、渲染、`components` 清单和预览，避免了"校验表与渲染代码两处维护"。
- 错误信息带位置和"是否想用 xxx"的近似提示，体验好。
- 表达式在加载期预编译，事件参数也预编译；`range` 有上限，表达式递归深度有上限（100）。
- 资源路径有越界和扩展名白名单校验（`internal/assets`）。
- 渲染期有 `recover`，单个组件出错不会拖垮进程。

### 2.3 结构性问题

| 编号 | 问题 | 说明 |
|---|---|---|
| A1 | 渲染器是"有状态单例" | `Renderer` 同时保存当前视图、当前 resolver、作用域栈、ID 注册表、主题、指纹等帧内状态。它只能在一个线程里使用，但对外没有任何说明，事件回调还会跨 goroutine 读取其中的字段（见 P0-1、P0-2）。 |
| A2 | 职责过重的大文件 | `dsl/load.go` 同时包含 Option、`Document`、窗口动画、模板编译、组件递归检测、错误提示、compositeResolver、反射调用。`render.go` 混合了渲染、ID 注册、v-model、i18n、内置函数、事件分发。 |
| A3 | 进程级全局可变状态 | `ext` 的 specs/overrides、`dsl` 的 `globalRegistry`、`globalPrototypes`、主题表都是全局变量。多文档、多测试之间会相互影响，且无法清理。 |
| A4 | 内部实现重复 | 见 P2-1。 |
| A5 | 抽象边界泄漏 | `HostAccess.Catalog` 声明为 `interface{}`，渲染期再做类型断言；`Render(c interface{}, ...)` 也用 `interface{}` 接收 `*ui.Context`。 |
| A6 | 日志直接写标准库 `log` | 约 15 处 `log.Printf`，调用方无法接管、静默或按级别过滤。 |

---

## 3. 缺陷与风险清单

严重度：**P0** 会导致错误行为或崩溃，必须先修；**P1** 影响正确性或稳定性，近期修复；**P2** 设计或可维护性问题；**P3** 优化项。

### P0-1 事件动作线程模型与文档相反 [代码确认]

- **位置**：`internal/render/render.go` 的 `dispatchAction`；README"线程约定"一节。
- **现象**：`HostAccess.RunOnMain == nil` 时执行 `go r.executeAction(...)`，动作在新 goroutine 中读写 ViewModel，而主线程同时在渲染并读取同一批字段。README 写的是"动作默认在主线程同步执行，可直接读写 ViewModel 字段"。
- **影响**：只要调用方没有使用 `WithWindow` 或 `WithRunOnMain`，就存在数据竞争，map 或 slice 并发读写可能直接 panic。README 的快速开始示例恰好没有使用 `WithWindow`，会把新用户带进这个陷阱。
- **背景**：mygo 的 `RunOnMain` 在主线程上调用时会直接执行，在其他线程调用时会投递并等待，所以在 UI 事件回调里调用它是安全的。

### P0-2 动作执行时读取"当前帧 resolver"，多视图可能串数据 [代码确认]

- **位置**：`Render` 中的 `r.resolver = res`；`executeAction` 中的 `r.resolver.CallAction(...)`。
- **现象**：`r.resolver` 在每次 `Render(view)` 时被改写。动作被投递到主线程执行时，才读取 `r.resolver`。同一个 `Document` 渲染多个视图（例如主窗口加设置面板）时，点击视图 A 的按钮，执行时 `r.resolver` 可能已指向最后渲染的视图 B，动作会作用到 B 的 ViewModel 上。`SetField` 回写（`renderSpec` 末尾）读取 `r.resolver` 的时机在渲染期内，相对安全；事件路径风险更大。
- **说明**：此项由代码推断，未做点击模拟，请在整改时先补一个两视图的回归用例确认。

### P0-3 取模运算对 `|除数| < 1` 触发运行时 panic，整帧画面丢失 [已复现]

- **位置**：`internal/expr/expr.go` 的 `evalBinary`，`%` 分支。
- **现象**：先判断 `rf == 0`，再执行 `int(lf) % int(rf)`。当 `rf = 0.5` 时 `int(rf) == 0`，Go 抛出 `integer divide by zero`。探针中 `{{ 7 % 0.5 }}` 导致日志出现 `渲染视图 "p" panic: runtime error: integer divide by zero`。
- **影响**：panic 被 `Render` 顶层 `recover` 吞掉，但该帧剩余内容不再绘制，界面表现为"整页空白"或残缺。另外，`recover` 之后作用域栈没有复位（见 P1-6）。
- **附带问题**：`int(lf)` 对 NaN 和超大值行为未定义。

### P0-4 `v-for` 遍历结构体切片时无法用 `item.Field` 取字段 [已复现]

- **位置**：`internal/render/render.go` 的 `renderVFor` 和 `GetVar`；`internal/viewmodel` 的 `structAccessor`。
- **现象**：`<text v-for="it in items">{{ it.Text }}</text>`，其中 `Items []struct{Text string}`，渲染日志报 `类型不支持成员访问 .Text`。原因是只有 ViewModel 的顶层字段会被包成 `structAccessor`，作用域变量（v-for 的元素）以原始 `struct` 值存入作用域，`memberExpr` 要求 `MemberAccessor` 接口。
- **影响**：`docs/guide/components.md` 中大量示例使用 `item.Name`、`item.Icon`，对结构体切片不可用。示例 todo 通过 `getFilteredItems()` 之类方法绕开，所以测试没有暴露。
- **整改要点**：在写入作用域时、在 `memberExpr` 求值时，统一对 struct、`*struct`、`map[string]any` 做访问器包装。

### P1-1 内置名称遮蔽用户字段和变量 [已复现]

- **位置**：`Renderer.GetVar` 开头的 `switch name { case "t","len","range","icon" }`，以及 `CallFunc` 先查内置函数表。
- **现象**：ViewModel 有字段 `Icon string`（绑定名为 `icon`）时，`{{ icon }}` 返回的是一个函数，类型为 `func(...interface{}) (interface{}, error)`，而不是字段值。v-for 变量取名 `icon`、ViewModel 方法取名 `Len` 或 `T` 同样被静默遮蔽。
- **补充**：`GetVar` 与 `initBuiltinFuncs` 各实现了一份 `len`、`range`、`icon`，两份行为不一致（`GetVar` 版 `len` 对类型化切片返回 0，`initBuiltinFuncs` 版用反射返回正确长度）。
- **整改要点**：作用域和 ViewModel 优先于内置；内置函数只走函数调用路径；删除重复实现；加载期对"用户标识符与内置名冲突"给出警告。

### P1-2 变更快照别名导致原地修改不被检测 [已复现]

- **位置**：`internal/viewmodel/viewmodel.go` 的 `CheckChanges`。
- **现象**：`TakeSnapshot` 对 slice 和 map 做了浅拷贝，但 `CheckChanges` 在检测到变化后把快照设为 `f.Value.Interface()`，没有拷贝，快照与 ViewModel 共享底层数组。此后 `vm.Tags[0] = "z"` 这类原地修改不会再被检测，`OnTagsChanged` 不会触发。探针中第一次追加元素被检测到，随后原地修改未被检测到。
- **补充性能问题**：每帧对所有导出字段做 `Interface()` 装箱，struct、slice、map 类字段走 `reflect.DeepEqual`，字段多或切片大时每帧成本是 O(数据量)。

### P1-3 `On<Field>Changed` 回调后快照仍用回调前的值 [代码确认]

- `CheckChanges` 先调用回调，再把快照设为调用前取得的 `newVal`。若回调内部修改了同一字段（例如规整化输入），下一帧又会检测到变化并再次触发回调，可能形成逐帧循环。应在回调返回后重新读取字段值作为新快照，并设置单帧触发上限。

### P1-4 `Check` 的 Schema 校验是空实现，多个公开 API 为占位 [代码确认]

| API | 现状 |
|---|---|
| `dsl.WithSchema` + `Check` | `checkSchemaRefsFromDoc` 只检查 Schema 是否为空，不检查模板里引用的变量和动作是否在 Schema 中 |
| `dsl.WithStrictNs` | 只设置标志，`TODO` |
| `dsl.WithCheckLocales` | 只保存参数，`TODO` |
| `dsl.WithCheckLenient` | 无实际作用（`Check` 总是宽松） |
| `dsl.RegisterFunc` | 空函数体 |
| `(*Host).Components` | 空函数体 |
| CLI `--repeat` | 仅打印"尚未实现" |
| i18n 复数 `{n, plural, ...}` | `TODO`，当前原样输出 |

这些 API 编译通过、调用不报错，却不做事。调用方以为已经校验，实际没有。

### P1-5 未声明属性被降级为"警告"，且"反射回退透传"对 Spec 组件不生效 [代码确认]

- **位置**：`dsl/load.go` 的 `compileNodeWithDepth`；`render.go` 的 `renderSpec` 内 `P1-2 TODO` 注释。
- **现象**：对已注册组件写了未声明的属性（含拼写错误，例如 `paddign="8"`），加载器只记一条警告，文案是"将通过反射回退透传"。但 `renderSpec` 中，只有 `spec.Render == nil` 时才执行 `ApplyFallback`；有 `Render` 函数的组件，补充属性"仅通过校验，未在渲染期应用"（代码注释自述）。
- **影响**：拼写错误被静默吞掉，界面不报错也不生效；与 README"加载期一次性暴露错误"的卖点相悖。
- **整改要点**：二选一。要么 Spec 组件的未知属性回到报错；要么在 Spec 渲染路径里真正应用 fallback，并把"拼写近似提示"加到警告里。

### P1-6 渲染期 panic 后作用域栈未复位 [代码确认]

- `Render` 的 `recover` 只记录日志。`scope.push()` 之后若发生 panic，`pop()` 不会执行，`r.scope.spans`、`r.scope.data` 残留到下一帧，之后所有变量查找都可能命中陈旧的作用域。应在每帧开头重置作用域栈，或用 `defer` 配对 pop。

### P1-7 动作参数解析过于简陋 [代码确认]

- `ParseActionCall` 用 `strings.Split(rest, ",")` 切分参数，没有考虑字符串字面量中的逗号、嵌套括号和数组字面量。`@click="say('a,b')"`、`@click="pick([1,2], 3)"`、`@click="f(g(1,2))"` 会被切碎，随后在加载期编译出错或得到错误参数。
- 应复用 `expr` 的词法分析器解析调用表达式，不要另写一套字符串切分。

### P1-8 反射调用缺少类型兜底 [代码确认]

- `callMethod`（`dsl/load.go` 与 `internal/viewmodel` 各一份）只处理 `float64` 到整型的收窄。表达式给出 `string` 而方法要 `int`，或给出 `[]any` 而方法要 `[]string`，会走到 `reflect.Call` 并 panic。虽然 `executeAction` 有 `recover`，但错误信息是反射内部文案，用户看不懂。`float64` 收窄也没有范围检查和 NaN 检查。
- 应在调用前用 `AssignableTo` 和 `ConvertibleTo` 校验，并输出"方法 X 第 N 个参数期望 T，得到 U"。

### P1-9 动画取消标记存在数据竞争，`Document` 的动画状态没有同步 [代码确认]

- `FitWindowAnimated` 里 `cancelled *bool` 被 goroutine 读取，`CancelAnimations` 可能在另一线程写入，没有原子或锁。`animatingViews`、`animCancelFlags` 两个 map 也没有保护。需改为 `atomic.Bool` 或 `context.Context`，并明确文档中"只允许在 UI 线程调用"。

### P1-10 默认 resolver 依赖视图名排序 [代码确认]

- `Load` 里 `defaultResolution` 取"按视图名排序后的第一个 resolver"，仅用于 logic 组件检查和兜底。它让行为取决于视图命名，属于隐式耦合。应改为显式检查每个 logic 组件所在视图的 resolver。

### P1-11 CI 配置与 `go.mod` 不一致 [代码确认]

- `go.mod` 声明 `go 1.27.4`，CI 矩阵是 Go 1.21 和 1.22。低版本无法满足 `go.mod` 要求，要么构建失败，要么依赖自动下载 toolchain，结果不可预测。
- `test-race` 作业只在 Ubuntu 的 1.22 上运行，且没有启用 cgo 所需环境；本机因 `CGO_ENABLED=0` 无法运行 `-race`。线程安全问题没有任何自动化保障。
- 没有 `gofmt` 检查和 `staticcheck`/`golangci-lint`。

### P2-1 重复实现

| 重复项 | 位置 |
|---|---|
| `callMethod` | `dsl/load.go`、`internal/viewmodel/viewmodel.go` |
| `MockResolver` | `dsl/resolver.go`、`internal/viewmodel/viewmodel.go` |
| `display` 平台代码 | `dsl/display*.go`、`internal/display/*` |
| `upperFirst` | `internal/render`、`internal/viewmodel` |
| `splitTag` | `dsl/load.go` 与 `ext.SplitTag` |
| 内置函数 `len/range/icon` | `GetVar` 与 `initBuiltinFuncs` |
| `toBool/toFloat` | `internal/expr`、`internal/render` |

重复项会逐步漂移，P1-1 就是其中一个实例。

### P2-2 `Bind` 对嵌入结构体和导出方法过于宽松 [代码确认]

- 所有导出方法都被绑定为动作或函数，包括嵌入 `sync.Mutex` 带来的 `Lock`、`Unlock`，模板里可以直接调用。
- 嵌入（匿名）结构体字段按单个字段 `Base` 绑定，不展开。
- 建议：支持 `mgv:"-"` 之外的方法过滤（例如白名单接口或命名约定），并展开匿名嵌入字段。

### P2-3 "已声明但未使用的模板内组件"直接判为错误 [代码确认]

- 这会阻止"先放一个组件库文件、按需使用"的组织方式。建议降为警告，或提供 `WithStrictUnused` 开关。

### P2-4 `assets.AllSVGs()` 在 `Load` 时遍历并读取整个文件系统里的所有 SVG [代码确认]

- 传入的 `fs.FS` 根很大时（例如 `os.DirFS(".")`），`Load` 会读取全部 SVG 进内存。应改为只加载模板引用的 SVG，或惰性加载。

### P2-5 `Document` 的并发契约没有文档 [代码确认]

- `Document` 内含大量帧内状态，不是并发安全的，也不能在多个窗口之间共享。应在 `doc.go` 和 API 文档里写明，并在 `Render` 里加一个仅调试模式启用的"同线程"断言。

### P2-6 其他

- `checkLiteralType` 的 `color` 分支恒为真（`HasPrefix("#") || len>0`），形同虚设。
- `list` 类型字面量只检查 `[` 开头。
- `i18n.formatMessage` 在格式串中遇到 `{` 无匹配 `}` 时保留原样，但不支持转义 `{{`。
- `Load` 对每个 `v-for` 缺少 `:key` 直接 `log.Printf`，应进入 `Document.Warnings`，与其他警告一致。
- 仓库目录中有 25MB 级别的示例 `.exe` 与根目录 `mygo-dsl*.exe`；它们被 `.gitignore` 忽略、未入库，但会影响打包和扫描，建议输出到 `bin/` 并清理。
- `loadConfig` 中 `namespace` 等字段的行尾注释对齐混乱，gofmt 可一次性修复。

### P3 优化项

- `GetVar` 每次调用都为 `t`、`len` 等分配闭包，可改为预建表。
- `logError` 每次拼接 `fmt.Sprintf` 作为去重键，可改为结构化键。
- `renderSpec` 每帧为每个节点构造 `ext.Node` 并创建多个闭包，可对静态节点做对象复用。
- 对 `reflectmeta` 缓存增加并发读写测试。

---

## 4. 功能完整度对照

| 能力 | 状态 | 备注 |
|---|---|---|
| 模板语法（`v-if`、`v-for`、`v-model`、插值、事件） | 基本完成 | `v-for` 对结构体切片取字段失败（P0-4）；不支持对 map、整数范围（如 `n in 5`）的遍历 |
| 约 90 个 mygo 基础组件 | 完成 | `mygoui` 覆盖率 8.7%，渲染正确性主要靠 `all_components_test` 的冒烟用例 |
| 模板内组件（props / emits / slot / logic） | 基本完成 | 有深度、节点数、数量上限和递归检测；"未使用即报错"过严 |
| ViewModel 反射绑定 | 基本完成 | 快照别名（P1-2）；嵌入结构体不展开（P2-2） |
| 表达式引擎 | 可用 | 取模缺陷（P0-3）；不支持字符串与数字混合 `+`；无自定义函数注册入口（`RegisterFunc` 为空） |
| 校验（`Check`） | 部分完成 | 语法、组件、资源可校验；Schema、严格命名空间、多语言均未实现 |
| 多语言 | 部分完成 | 基本占位符可用；复数未实现 |
| 主题 | 完成 | 依赖全局注册 |
| 自动高度与窗口动画 | 完成 | 有竞争风险（P1-9） |
| 预览与热重载 | 完成 | `preview` 包 0% 覆盖 |
| CLI | 部分完成 | `check`、`components`、`inspect` 可用；`--repeat` 未实现 |
| 事件线程化 | 完成但与文档矛盾 | P0-1、P0-2 |

---

## 5. 整改方案

### 5.1 原则

- 先修会让结果出错的缺陷（P0），再清理会误导用户的空实现和文档矛盾，最后做结构性重构。
- 每个缺陷先写失败用例，再改代码，用例保留在仓库中。
- 结构性重构（拆文件、去重）与功能修复分开提交，便于回滚。

### 5.2 第一阶段：止血（预计 2 至 3 天）

| 编号 | 整改动作 | 验收标准 |
|---|---|---|
| R1（P0-1） | 方案 A：`RunOnMain == nil` 时同步执行并在 `Render` 中检测到跨线程调用时给出日志；方案 B：保持异步，但改文档并在 `Load` 时对缺少 `WithWindow`/`WithRunOnMain` 的情况给出明确警告。**推荐方案 A**，因为它与 README 一致，且对无头测试最友好。 | 新增用例：不设置 `RunOnMain`，点击按钮后动作在调用线程内完成；README 与实现一致 |
| R2（P0-2） | 动作在 `prepareActionArgs` 阶段就捕获当前 resolver，随 `executeAction` 参数传入，执行时不再读 `r.resolver`。 | 新增用例：两个视图绑定两个 ViewModel，交替渲染后分别点击，只修改各自的 ViewModel |
| R3（P0-3） | 取模改用 `math.Mod`，除数为 0、NaN、Inf 时返回错误而不是 panic；同时在 `evalBinary` 外层加 `recover` 兜底，只丢失当前表达式而非整帧。 | `{{ 7 % 0.5 }}` 得到 `0.0`（或明确错误），其余内容正常绘制 |
| R4（P0-4） | 新增 `internal/expr` 内的通用访问器 `WrapValue(v any) any`：对 `struct`、`*struct`、`map[string]any` 返回 `MemberAccessor`。在 `renderVFor` 写入作用域、`memberExpr` 求值、`GetVar` 三处统一调用。同时让字段查找兼容"首字母大小写"与 `mgv` tag。 | `it.Text` 用例通过；`docs/guide/components.md` 中的示例全部能在测试里加载并渲染 |

### 5.3 第二阶段：正确性与一致性（预计 1 周）

| 编号 | 整改动作 | 验收标准 |
|---|---|---|
| R5（P1-1） | 查找顺序改为：作用域 → ViewModel/Host → 内置；删除 `GetVar` 内的重复内置实现；加载期对"字段名与内置名冲突"给出警告 | `Icon` 字段用例返回字段值 |
| R6（P1-2、P1-3） | `CheckChanges` 更新快照时调用 `deepCopyValue`；回调返回后重新读取字段值；对每个字段设置单帧回调次数上限；评估改用"脏标记"（由 `SetField` 和 `v-model` 写入时标脏）减少每帧 DeepEqual | 原地修改切片元素也能触发回调；回调内改同一字段不会逐帧循环 |
| R7（P1-4） | 对每个占位 API 三选一：实现、删除、或标记 `// Deprecated` 并在调用时返回错误。其中 `Check` 的 Schema 校验需要遍历 `render.Node` 收集标识符（可复用 `expr` 的 AST 访问）。 | 不再有"调用成功但什么都没做"的公开 API；`go doc` 中无 TODO |
| R8（P1-5） | 统一策略：有 `Spec` 的组件，未声明属性按错误处理并带近似提示（可通过 `WithLenient` 降级为警告）；无 Spec 的反射组件才使用 fallback | 拼写错误属性在加载期报错，错误信息带"是否想用 xxx" |
| R9（P1-6） | `Render` 开头重置 `scope`；`push/pop` 改为 `defer` 配对 | 构造渲染中 panic 的用例，下一帧变量解析正常 |
| R10（P1-7） | `ParseActionCall` 改为复用 `expr` 词法器解析 `name(args...)`，返回参数表达式 | 含逗号字符串、数组、嵌套调用的用例通过 |
| R11（P1-8） | 抽取 `internal/reflectcall`，统一 `callMethod`，调用前做类型校验并输出可读错误，数值收窄做范围与 NaN 检查 | 传入类型不匹配时，错误信息包含方法名、参数序号、期望与实际类型 |
| R12（P1-9、P1-10） | 取消标记改为 `atomic.Bool`；动画状态加锁或限定 UI 线程并文档化；移除"按视图名排序取第一个 resolver"的隐式逻辑 | `-race` 下相关测试通过 |
| R13（P1-11） | CI 矩阵与 `go.mod` 对齐（使用 `go-version-file: go.mod`）；增加 `gofmt -l` 检查、`staticcheck`；在 Linux 上启用 `CGO_ENABLED=1` 运行 `go test -race ./...`；对 `render`、`viewmodel`、`dsl` 设置最低覆盖率门槛 | PR 上这些检查全部必过 |

### 5.4 第三阶段：结构治理（预计 1 至 2 周）

| 编号 | 整改动作 | 验收标准 |
|---|---|---|
| R14（A2） | 拆分 `load.go`：`options.go`、`document.go`、`window_fit.go`、`compile.go`、`diagnostics.go`（未知组件提示）、`resolver_composite.go`。拆分 `render.go`：`render_node.go`、`render_vmodel.go`、`render_action.go`、`render_builtin.go`、`render_id.go`。只搬代码，不改行为。 | 每个文件小于 600 行；测试全绿；diff 仅为移动 |
| R15（A1、A4、P2-1） | 合并重复实现，保留 `internal/` 下唯一一份；`dsl/display*.go` 改为薄封装 | `grep` 不再出现重复函数 |
| R16（A3） | 引入 `ext.Registry` 实例（默认全局实例保持兼容），`Load` 增加 `WithRegistry`，让测试和多文档场景可以隔离 | 并行测试无需共享全局 specs |
| R17（A5、A6） | `Render` 的参数改为 `*ui.Context`；`Catalog` 用具名接口；增加 `WithLogger(func(level, msg string))`，默认仍写标准库 | 调用方可以接管日志 |
| R18（P2-2 至 P2-5） | `Bind` 展开嵌入字段并过滤 `sync.Locker` 等方法；"未使用组件"改为警告；资源改为按引用惰性加载；在 `doc.go` 写明并发契约 | 对应用例通过 |

### 5.5 第四阶段：质量与文档

1. 渲染器覆盖率提升到 60% 以上，重点覆盖事件分发、v-model 回写、v-for 作用域、动态 ID、主题切换；对 `mygoui` 的每个组件至少有一个"属性生效"的断言，而不只是"能渲染不崩"。
2. 表达式引擎增加模糊测试（`go test -fuzz`），覆盖词法、语法与求值，目标是"任意输入不 panic"。
3. 文档中的所有代码示例用自动化方式抽取并加载校验，避免"示例跑不通"再次出现。
4. 更新 README"线程约定"、`docs/reference/api.md`，与整改后行为一致；未实现的功能放入"路线图"而不是正文。
5. 用 `gofmt -w .` 一次性格式化，单独提交，避免与功能修改混在一起。

---

## 6. 建议的执行顺序与里程碑

| 里程碑 | 内容 | 退出条件 |
|---|---|---|
| M1 | R1 至 R4 | 4 个 P0 全部有回归用例且通过 |
| M2 | R5 至 R13 | `go vet`、`gofmt`、`staticcheck`、`go test -race` 在 CI 全绿；公开 API 无占位 |
| M3 | R14 至 R18 | 大文件拆分完成，重复代码清零，全局状态可隔离 |
| M4 | 第四阶段 | 覆盖率与文档目标达成，打 `v0.x` 稳定标签 |

---

## 7. 本次审查的局限

- `-race` 无法在本机运行，线程安全相关结论（P0-1、P0-2、P1-9）来自代码阅读，建议整改时在启用 cgo 的环境里补做动态验证。
- P0-2 没有做点击模拟，未在两视图场景下动态复现。
- 未审查扩展库 `mygo-dsl-onevra` 与 mygo 上游源码。
- 未对 `internal/mygoui/components.go`（约 6.3 万字符）逐个组件审查，只确认了声明与注册机制，以及它的测试覆盖偏低。
- 未评估渲染性能的实测数据，P3 项仅依据代码结构推断。



---

## 8. 整改落实情况（修复后追加）

验证结果：`go build`、`go vet`、`go test ./...` 全部通过，`gofmt -l .` 为 0 个文件。新增回归用例覆盖 P0 与主要 P1。`-race` 仍未在本机运行（`CGO_ENABLED=0`），已在 CI 中启用。

### 8.1 已完成

| 报告编号 | 处理结果 | 关键改动 |
|---|---|---|
| P0-1 | 已修复 | `dispatchAction` 在未注入 `RunOnMain` 时改为调用线程同步执行，与 README 一致；旧测试 `TestCallActionAsync` 固化的是旧行为，改为 `TestCallActionSyncWithoutRunOnMain` |
| P0-2 | 已修复 | 分发时捕获当前视图的 resolver，经新增的 `executeActionWith` 执行；新增 `TestDispatchCapturesResolver` |
| P0-3 | 已修复 | `%` 改用 `math.Mod`，除数为 0、NaN、Inf 返回错误 |
| P0-4 | 已修复 | `expr` 新增 `reflectMember`，对 struct、`*struct`、`map[string]T` 做成员访问；字段按精确名、`mgv` tag、忽略大小写顺序查找 |
| P1-1 | 已修复（部分） | `GetVar` 优先级改为：作用域，`theme`，ViewModel/Host，内置；删除 `GetVar` 内重复的内置实现。函数调用路径仍是内置优先（`t/len/range/icon` 视为保留名），同名 ViewModel 方法在加载期给出警告 |
| P1-2、P1-3 | 已修复 | `CheckChanges` 更新快照时做浅拷贝，并在回调返回后重新读取字段值 |
| P1-4 | 已处理 | `Check` 的 Schema 校验已真正实现（新增 `expr.Refs`，遍历视图、v-for 作用域、模板内组件、快捷键）；`WithCheckLocales` 现在会加载并校验消息目录；`WithStrictNs`、`WithCheckLenient`、`RegisterFunc`、`Host.Components` 标记 `Deprecated` 并说明无效果，后两者调用时打印提示 |
| P1-5 | 已处理（部分） | 保持"警告"策略，但带 `Render` 的组件的警告文案改为"该属性不会生效"，并附近似属性提示；`v-for` 缺 `:key` 的提示进入 `Document.Warnings` |
| P1-6 | 已修复 | 每帧 `Render` 开头复位作用域栈 |
| P1-7 | 已修复 | `ParseActionCall` 改为按顶层逗号切分，忽略字符串字面量和括号内的逗号 |
| P1-8 | 已修复 | 新增 `internal/reflectcall`，统一反射调用：参数个数与类型校验、数值收窄带范围与小数检查、禁止 int 到 string 的 rune 转换；`dsl` 与 `viewmodel` 两处 `callMethod` 合并为它的薄封装 |
| P1-9 | 已修复 | 动画取消标记改为 `atomic.Bool`，两个动画状态 map 加互斥锁 |
| P1-11 | 已修复 | CI 改用 `go-version-file: go.mod`，增加 gofmt 检查、`staticcheck`、cgo 下的 `-race` 作业 |
| P2-2 | 已修复（部分） | `Bind` 不再把嵌入 `sync.Mutex` 带来的 `Lock/Unlock` 等方法暴露为动作；匿名嵌入字段仍不展开 |
| 格式化 | 已完成 | 全仓 `gofmt -w`，46 个文件 |

### 8.2 未做或有意保留

| 项目 | 原因 |
|---|---|
| P1-10 默认 resolver 按视图名排序 | 与下面的新发现相关：目前没有任何 resolver 实现 `ScopedResolver`，该检查只用于报错，改动无收益，暂缓 |
| P1-5 升级为加载期错误 | 会让现有模板大量报错，属于行为破坏性变更，需要先和使用方确认 |
| P2-3 未使用组件改为警告 | 现有测试 `template_component_test.go` 明确断言为错误，属于既定设计，保留 |
| P2-4 资源惰性加载 | 未处理，影响面在大目录的 `os.DirFS` |
| i18n 复数、CLI `--repeat` | 功能未实现，保持现状，文档已说明 |
| 结构治理 R14 至 R17（拆分大文件、剩余重复实现、`Registry` 实例化、日志可注入） | 属于只搬代码的大改动，建议单独提交，避免与缺陷修复混在一起 |
| 覆盖率提升 | 渲染器 25.8% 升到 28.1%，`expr` 72.4% 升到 74.5%，`viewmodel` 48.0% 升到 49.6%，`dsl` 60.2% 升到 61.8%，仍低于目标 |

### 8.3 修复过程中的新发现

1. **`logic` 模板内组件目前无法使用。** `Load` 要求 resolver 实现 `render.ScopedResolver`，但仓库内没有任何类型实现该接口（`Binding`、`compositeResolver`、`MockResolver` 都没有），所以声明了 `logic` 的组件在加载期必然报错。需要决定：实现 `ScopedResolver`，或者从语法和文档中移除 `logic`。
2. 旧测试 `TestCallActionAsync` 把"异步分发"固化为预期行为，与 README 的线程约定矛盾。已按文档语义改写。

### 8.4 对使用方的行为变化

- 未使用 `WithWindow` 或 `WithRunOnMain` 时，事件动作现在在调用线程同步执行，不再开 goroutine。依赖旧异步行为的宿主，需要在动作方法里自行开 goroutine，或接入 `WithWindow`。
- 表达式 `%` 的结果保留小数部分（`7.5 % 2` 得 `1.5`），此前会先取整。
- 调用 ViewModel 方法时，类型不匹配的参数现在返回带参数序号的错误，不再触发反射 panic。

### 8.5 第二轮整改（继续实现）

| 项目 | 处理结果 | 关键改动 |
|---|---|---|
| 新发现：`logic` 组件无法使用（8.3 第 1 条） | 已实现 | 渲染器补上实例生命周期：首次出现调用 `Mount`，props 变化调用 `Props`（用 `DeepEqual` 去重），不再出现时调用 `Unmount`；组件内的变量、函数、动作、字段优先走 `Scope(id)` 返回的实例作用域，查不到再回退外层 resolver。实例 id 由视图名、源码位置和 v-for 下标路径组成。宿主钩子 panic 会被记录而不会拖垮渲染；整帧中途 panic 时不会误卸载实例 |
| `Load` 对 logic 的检查 | 已改为按视图检查 | 只要求"使用了 logic 组件的视图"的 resolver 实现 `ScopedResolver`，不再取"按视图名排序后的第一个 resolver"。这同时解决了 P1-10 在 logic 场景下的问题 |
| 可选接口 | 新增 | `render.ScopeActions`（`CallScopeAction`，实例自己的动作）与 `render.ScopeFields`（`SetScopeField`，实例自己的可写字段）。`Scope(id)` 返回的上下文可选实现它们 |
| P2-4 资源加载 | 已修复 | `Load` 只读取模板里引用过的 SVG（`assets.ReferencedSVGs`），不再遍历整个文件系统；动态 `:src` 在渲染期按需读取（`HostAccess.SVGLoader`，仅接受合法的 fs 路径和 `.svg` 扩展名） |
| i18n 复数 | 已实现 | `{n, plural, =0 {..} one {# ..} other {# ..}}` 与 `{k, select, ..}`，`#` 代表数值；支持按 `Placeholders` 声明名引用；复数类别按语言区分（中日韩越泰印尼恒为 other，法语 0 与 1 为 one，其余按英语规则）；仍是单次扫描，替换结果不会被再次解析 |

新增测试：`dsl/logic_component_test.go`（生命周期、渲染实例作用域变量、只检查使用视图）、`dsl/i18n_plural_test.go`、`internal/assets/assets_test.go` 中的按需加载用例。

验证：`gofmt -l .` 为 0，`go vet`、`go test ./...` 全部通过。覆盖率：`dsl` 62.8%，`assets` 72.6%，`render` 26.8%（新增生命周期代码在 `dsl` 包的用例中覆盖，未计入 `render` 包自身）。

### 8.6 仍未处理

- 未声明属性升级为加载期错误：属于行为破坏性变更，需要先确认影响面。
- "未使用的模板内组件"仍为错误：现有测试明确断言如此。
- 匿名嵌入结构体字段不展开。
- 结构治理（拆分 `load.go` 与 `render.go`、合并剩余重复实现、`Registry` 实例化、日志可注入）：只搬代码的大改动，建议单独提交。
- CLI `--repeat` 仍未实现。
- `-race` 仍需在启用 cgo 的环境或 CI 中验证。

### 8.7 第三轮整改（继续处理）

| 项目 | 处理结果 | 说明 |
|---|---|---|
| 属性拼写错误 | 新增可选严格模式 | `dsl.WithStrictProps()`、`dsl.WithCheckStrictProps()`、CLI `mygo-dsl check --strict-props`：把"未声明属性"升级为加载错误，并附近似属性提示。默认仍是警告，不破坏现有模板。`:key` 不再被当作未声明属性告警 |
| `--repeat` | 已实现 | 新增 `dsl.WithMockRepeat(n)`；宽松模式下 mock 值作为 `v-for` 的列表按 n 行展开；`mygo-dsl-preview --repeat <n>` 生效，默认 3。CLI 文档状态已更新 |
| 匿名嵌入结构体 | 已展开 | `type VM struct{ Base; Count int }` 中 `Base` 的导出字段视为 VM 字段；排除 `time`、`sync`、mygo 的值类型；空指针嵌入跳过 |
| 嵌入 `sync.Mutex` 的方法 | 已修复 | **更正**：8.1 里写的"`Bind` 不再暴露 `Lock/Unlock`"，当时那次改动因匹配失败并没有真正写入，本轮才实际生效，并补了回归测试 |
| 结构治理（拆分大文件） | 已完成 | 只搬代码、不改行为，由 AST 工具按声明移动：`load.go` 1800 行拆为 `load.go`、`options.go`、`compile.go`、`diagnostics.go`、`resolver_composite.go`、`window_fit.go`；`render.go` 2250 行拆为 `render.go`、`render_types.go`、`render_handle.go`、`render_vmodel.go`、`render_action.go`、`render_eval.go`。`render_scoped.go` 此前已单独成文件 |
| 重复实现 | 部分处理 | 删除 `dsl` 里与 `ext.SplitTag` 重复的 `splitTag`。**更正**：原报告把 `dsl/display*.go` 与 `internal/display` 归为重复实现，复查后前者是对后者的封装，不是重复，不需要处理；两个 `MockResolver` 用途不同（一个供测试注册变量，一个供预览生成占位值），保留 |

验证：`gofmt -l .` 为 0，`go vet`、`go test ./...` 全部通过。新增用例：`TestMockRepeatExpandsVFor`、`TestStrictPropsRejectsTypo`、`TestKeyAttrNoWarning`、`TestBindFlattensEmbeddedStruct`、`TestBindSkipsLockerMethods`。

### 8.8 仍未处理

- 未声明属性默认仍是警告（需使用方先确认再改默认值）。
- "未使用的模板内组件"仍为错误（现有测试明确断言）。
- 剩余的次要重复（`render` 与 `viewmodel` 各有一个 `upperFirst`、`expr` 与 `render` 各有一份 `toBool/toFloat`）：两处语义是否完全一致需逐项核对后再合并。
- `ext` 全局注册表实例化（`WithRegistry`）与日志可注入：涉及公开 API 设计，建议先确定接口再动手。
- `compile.go` 724 行，略高于 600 行的目标，可再拆出组件递归检测部分。
- `-race` 仍需在启用 cgo 的环境或 CI 中验证。

### 8.9 第四轮：按评审意见收尾

对 8.8 中 5 项的处理决定：

| 编号 | 事项 | 决定 |
|---|---|---|
| 1 | 未声明属性默认仍是警告 | 保持默认警告；需要严格校验的场景用 `WithStrictProps` / `check --strict-props` |
| 2 | 未使用的模板内组件仍为错误 | 保持现状 |
| 3 | `render` 与 `viewmodel` 的剩余重复 | 已处理 |
| 4 | `ext` 注册表实例化、日志可注入 | 暂不做 |
| 5 | `-race` 验证 | 交给 CI（已配置 cgo 下的 `-race` 作业） |

第 3 项的具体改动：

- `expr.toBool`、`expr.toFloat` 导出为 `expr.ToBool`、`expr.ToFloat`。核对确认 `render` 里的两份与 `expr` 的函数体逐字一致，`render` 现改为一行转调。
- `viewmodel.toFloat64` 改为调用 `expr.ToFloat`。
- `upperFirst` 在 `render` 与 `viewmodel` 各有一份，合并为 `strutil.UpperFirst`。
- `render.kebabToPascal` 改为调用 `strutil.KebabToPascal`；两者对 `font-size`、`clipId`、`font-Size` 的结果相同。

验证：`gofmt -l .` 为 0，`go vet`、`go test ./...` 全部通过。