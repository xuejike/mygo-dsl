# mygo-dsl 整体代码与架构设计审查报告

- **审查对象**：`D:\project\mygo\mygo-dsl`（main 分支工作区当前状态，含 20 个未提交修改与新增未跟踪文件 `dsl/display*.go`、`internal/display/`、线程测试、`openspec/changes/ui-thread-event-dispatch/` 等）
- **审查范围**：整体代码与架构设计（非增量变更审查），覆盖架构设计、代码逻辑、mygo 适配度三个维度
- **审查日期**：2026-12-10
- **审查方式**：逐文件人工阅读 + 上游 mygo v0.11.1 源码语义核对 + 实证构建/生成器重跑/组件计数
- **行号基准**：以阅读工具显示的行号为准

## 0. 验证基线与限制

| 验证项 | 结果 |
|---|---|
| `go build ./...` | ✅ 通过 |
| `go vet ./...` | ✅ 通过 |
| `go test ./...` | ✅ 全部通过 |
| `go test -race ./...` | ❌ **无法执行**：本机 `CGO_ENABLED=0` 且无 gcc，`-race requires cgo`。openspec tasks.md 中「-race 全绿」的声称无法本地复现 |
| `GOOS=linux CGO_ENABLED=0 go build ./dsl` | ❌ 失败：`internal/display/display.go:70: undefined: Monitor`（cgo 文件被排除后无回退实现） |
| `GOOS=darwin CGO_ENABLED=0 go build ./dsl` | ❌ 失败：同上 |
| `go run ./cmd/mygo-dsl-gen`（输出到临时文件） | ⚠️ 产出与已提交的 `generated_specs.go` 不一致，且产物缺少 `ext` 包 import（无法编译，详见 A3） |
| `go run ./cmd/mygo-dsl components` 计数 | 90 个标签，与 README「90 个组件」一致；README 列举的 radio/outline/back-button/toast/checkbox-state 等均实际注册 |

**限制说明**：darwin/linux 原生路径无法在本机实测（无对应工具链），相关结论基于 cgo 语义与 CoreGraphics 公开 API 知识推断，已在文中标注。

## 1. 总体评价

项目定位清晰——「只加 DSL，不加组件」，分层合理：手写解析器 → 加载期编译/校验（schema + expr 预编译）→ 即时模式渲染器 → `ext.Spec` 声明式组件适配层 → mygo ui。`ext` 扩展机制（命名空间、基础/覆盖双层、互斥锁保护）与 `reflectmeta` 注册期反射缓存是设计亮点；线程模型有正式设计文档（openspec design.md D1–D6）。

但审查发现**架构承诺与实现之间存在系统性落差**，主要表现为四类问题：

1. **线程安全仅靠文档契约，且契约自相矛盾**：动作体默认在协程执行，而 README 要求宿主「一切 VM 读写在主线程」，两者叠加构成默认数据竞争（A1）；动作协程无 recover，宿主代码 panic 直接崩掉整个应用（R1）。
2. **公开 API 表面大于实现**：多处公开能力是空壳/TODO（Handle 状态查询、Schema 校验、画廊模式、函数式组件注册等），使用者得到「校验通过/注册成功」的假象（A2、K1）。
3. **「mygo 升级自动适配」机制实际不可用**：代码生成器的 API 形状假设与 mygo 真实的 Element 链式 API 不符，实测提取不到任何属性/事件，产物甚至无法编译（A3）。
4. **跨平台构建被 display 模块破坏**：mygo 本体基于 purego 可交叉编译，本库 linux/darwin 路径强依赖 cgo 且无回退，实测交叉构建失败；darwin 实现还存在编译/链接级错误（D1、D2）。

以下按维度列出全部发现，每条附严重度、证据位置与修复建议。严重度定义：**严重**＝崩溃/构建失败/默认数据竞争；**高**＝核心功能失效或严重误导；**中**＝边界行为错误/性能/可维护性风险；**低**＝代码卫生。

---

## 2. 架构设计审查

### A1【严重】动作分发线程模型与宿主契约自相矛盾，构成默认数据竞争
- **证据**：`internal/render/render.go` L1667 附近 `executeAction` 以 `go` 协程执行动作体；`openspec/changes/ui-thread-event-dispatch/design.md` D3 明确「不拦截」宿主动作内的 VM 访问；`README.md` L118 却要求「视图构建与 ViewModel 读写都在主线程……切勿在 goroutine 里直接改字段」。
- **分析**：模板 `@click="save"` 的语义是 UI 事件，宿主最自然的写法是在动作里直接改 VM 字段。但 DSL 把动作体放进协程，与 UI 线程的渲染读取并发——README 契约与 DSL 自身行为冲突，遵守 README 的宿主反而必然踩坑。`internal/viewmodel` 全程无锁，没有任何运行时防护。
- **建议**：默认将动作体经 `RunOnMain` 钩子投递到主线程执行（慢操作由宿主自行在动作内开协程 + `Window.Update` 回发布），或至少提供 `WithSyncActions` 选项并在文档首屏警示；无论哪种，动作协程必须加 recover（见 R1）。

### A2【高】公开 API 存在多处空壳/存根，API 表面大于实现
- **证据**：
  - `internal/render/render.go` L515-517：`Handle.values/rect/state` 全是 TODO 空壳 → 公开 `Value()/Rect()/State()` 永远返回空；
  - `dsl/check.go` L106-149：`checkSchemaRefs` 构建集合后 `_ = content; _ = builtinVars; _ = schemaVars; _ = schemaActions`，变量/动作校验完全未实现（详见 K1）；
  - `dsl/host.go` L147-149 `Host.Components`、L340-342 `RegisterFunc`：no-op 存根；L47-51 `ThemeAccessor.GetMember` 恒返回 `nil, nil` 且从未被消费（渲染器用的是 internal 的真实 themeAccessor）；
  - `internal/preview/preview.go` L242-263：画廊模式 TODO；`cmd/mygo-dsl-preview/main.go` L38-48、L58-61：`--theme`/`--repeat`/`--components` 均为 TODO。
- **建议**：未实现的公开 API 要么补齐，要么显式移除/标注 Experimental 并返回明确错误，避免「静默成功」的假象。

### A3【高】代码生成器与 mygo 实际 API 形状不符，「升级自动适配」不可用（实证）
- **证据**：
  - mygo 真实 API：构造函数返回 `Element`（`ui/api_gen.go` L2680 `func Switch(c *Context, on *bool) Element`），链式方法挂在 `Element` 上（`ui/api_gen.go` L6169 `func (_handle Element) Label(s string) Element`，值接收者、返回 Element）。
  - 生成器假设：`cmd/mygo-dsl-gen/main.go` L351-380 `isPropMethod` 要求「接收者 `*T`、返回 `*T`、T＝构造函数名」。mygo 不存在 `Button`/`Switch` 等独立类型 → `methods[name]` 恒为空，**提取不到任何属性与事件**。
  - 实测：`go run ./cmd/mygo-dsl-gen -out 临时文件` 输出「生成 0 个新组件，10 个补充属性」，但产物 `SupplementProps` 为空 map（「10」实为 10 个已覆盖组件、0 条属性，计数口径误导）；且产物**缺少 `import "github.com/xuejike/mygo-dsl/dsl/ext"`**（模板仅在有新组件时输出 import，L513-517），引用 `ext.Prop` 无法编译。
  - 已提交的 `internal/mygoui/generated_specs.go` 含 import 与不同注释，说明被手工修补过——违反文件头「DO NOT EDIT」，重跑 `go generate` 会得到不同且编译失败的产物。
  - `README.md` L179/L185 与 `docs/guide/components.md` L11-22 宣称的「mygo 升级后 go generate 自动补全映射」工作流因此不可落地。
- **建议**：重写生成器以 Element 方法集为提取对象（按构造函数→Element 方法白名单映射），或放弃生成器改为「对账测试 + 手写 Spec」流程并同步修订文档；产物模板必须无条件输出 import；禁止手改生成文件。

### A4【中】DisplayManager 与 Document 窗口绑定脱节
- **证据**：`internal/display/display.go` L56-64 `Recreate` 销毁旧窗口并创建新窗口；`dsl/load.go` 的 `WithWindow`/`FitWindow` 仍引用旧窗口指针，无任何重绑定钩子。
- **分析**：跨 DPI 重建后，auto-height、Invalidate 刷新全部作用于已销毁的旧窗口；宿主必须在 recreate 回调里手动重新 Load/接线，API 未提供引导。
- **建议**：DisplayManager 提供 `OnRecreate(func(old, new *mygo.Window))` 钩子或与 Document 联动重绑定；文档明确重建后的接线责任。

### A5【中】auto-height 绕开 mygo 原生 FitContent 机制，自研动画无取消
- **证据**：mygo 原生提供 `WindowOptions.FitContent`（`window.go` L92-99）与 `ui/fit.go` fitter（每帧布局测量、帧间通知窗口 resize）；DSL 在 `dsl/load.go` L674-714 用 goroutine + `time.Sleep` 逐帧 `SetContentSize` 自研动画。
- **分析**：`SetContentSize` 经 `w.do → onMain`（`window.go` L944、`loop.go` L96-109），在主线程内**同步内联**执行——在 Content 回调（布局进行中）调用存在帧内重入风险；mygo fitter 正是为「帧间通知」设计的。自研动画还没有窗口关闭取消机制（见 L2）。
- **建议**：优先评估直接使用 `FitContent: true`；若保留自研路径，动画帧应经 `w.Update`/`Invalidate` 驱动并监听窗口销毁取消。

### A6【中】同一语义多处重复实现，类型覆盖不一致（行为漂移根源）
- **证据**：
  - `callMethod`：`dsl/load.go` L1724-1758 与 `internal/viewmodel/viewmodel.go` 各一份；
  - 数值/真值转换：`expr.toFloat`（只认 float64/int）、`render.toFloat`、`ext.Node.Float/Int/Bool`（node.go L93-138）、`host.toInt`（host.go L112-125）覆盖的类型子集互不相同；
  - `len`/`range`：`render.GetVar`（render.go L1548 附近，len 只认 string/[]any/map）与 `host.RegisterBuiltinFunctions`（host.go L84-109，reflect 通用实现）并存且行为不同；
  - Element 方法缓存：`internal/reflectmeta` L229-264 与 `dsl/ext/node.go` L360-388 两份（后者注释称「避免循环依赖」，但 reflectmeta 并不依赖 ext，同模块 internal 可直接导入，理由不成立）；
  - `toKebabCase`：host.go L311、reflectmeta L170、gen main.go L456 三份。
- **建议**：收敛为单一内部工具包（转换、命名、方法缓存），各层统一引用；这是消除 E2/R6/R7/N3/C2 等一整族问题的根本手段。

### A7【低】进程级全局状态与测试隔离
- **证据**：`dsl/ext/ext.go` L135-140 全局 specs/overrides；`dsl/theme.go` L12-15 globalThemes；`dsl/host.go` L180-184 globalRegistry/globalPrototypes；Override 进程级生效（L201-218）。
- **分析**：已有 `WithoutGlobals` 与锁保护，设计可接受；但并行测试与多文档实例共享覆盖层，宿主若运行期 Override 会影响所有文档。建议在文档中明确「Override 是进程级、加载期使用」的约束。

### A8【低】保留命名空间语义不一致
- **证据**：`dsl/ext/ext.go` L130-133 reserved 表含 onevra/ot/mgv/host/official/plugin/app，但 `ClaimNamespace`（L154-171）只拦截 "ui"；reserved 仅对 `dsl.TryRegister`（host.go L233-238）生效。
- **分析**：扩展库仍可 Claim 表中「保留」的名字，保留语义名不副实。建议统一：要么 ClaimNamespace 也检查 reserved，要么把表改名为「Go 组件保留字」并注释清楚。

---

## 3. 代码逻辑审查

### 3.1 dsl/load.go（公开 API / 编译入口）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| L1 | 高 | L1104-1110（调用点 L327、L810） | `compileTemplateCompRoot` 中 `rn, _ :=` **吞掉组件模板的全部编译错误**：自定义组件模板内的非法表达式/未知组件静默通过，运行期行为未定义 | 错误必须并入 Load 错误集 |
| L2 | 高 | L674-714 | `animateWindowSize` goroutine+Sleep 逐帧驱动；窗口关闭无取消 → `animatingViews` 永久卡 true，后续 auto-height 失效；注释谎称「使用 mygo 动画系统」「ease-out cubic」（实为 quad） | 监听窗口销毁取消动画；修正注释；见 A5 |
| L3 | 中 | L458-467 | `defaultResolution` 用 map 迭代+break 选取默认视图 → 多视图时**非确定性** | 按视图名排序或取声明顺序首个 |
| L4 | 中 | L433-442 | 严格模式仅当 `len(viewModels)>0` 才查未绑定视图；全不绑 VM 时静默退回 MockResolver，而 `MockResolver.CallAction` 对未知动作返回 nil（resolver.go L54-59）→ 动作名拼错静默「成功」 | 严格模式无条件校验；MockResolver 未知动作至少告警 |
| L5 | 中 | L356-361 | 未使用组件注释称「警告」，实际计入 errs 致 Load 失败 | 语义与文档对齐（降级为 Warning 或改注释） |
| L6 | 中 | L1724-1758 | `callMethod`：实参多于形参时 `mt.In(i)` 越界 panic；不支持变参方法；`last.IsNil()` 对非指针 error 类型 panic | 参数个数校验、变参支持、error 判定用类型断言 |
| L7 | 低 | L810 | 每个使用处重复编译同一组件模板 | 按组件缓存编译结果 |
| L8 | 低 | L1303 等 | color 字面量校验恒真；`joinErrors` 拍平字符串丢失 `errors.Is/As`；警告渠道不一致（全局 `log.Printf` vs `Warnings`，v-for 缺 `:key` 警告不入 Warnings）；`WithWindow(nil)` panic | 统一错误/警告聚合；nil 选项防御 |

### 3.2 internal/render/render.go（渲染器核心）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| R1 | 严重 | L1667 附近 | `executeAction` 的 `go` 协程**无 recover**：宿主动作/VM 方法 panic（L6 的越界、V1 的类型不匹配等都会触发）直接崩溃整个进程 | 协程内 recover + 经 logError 上报 |
| R2 | 高 | L1484、L506 | `renderVFor` 直接 `renderByTag` **绕过 RegisterID** → v-for 节点 id 永不注册，`Find`/`SetProp` 对其失效；结构指纹只计子节点长度、不含属性变化 → auto-height 测量可能陈旧 | v-for 路径同样注册 id（带索引消歧）；指纹纳入关键属性 |
| R3 | 中 | L506 | `RegisterID` 再次 `evalProps` → 带 id 节点每帧双重求值（性能损耗 + 表达式副作用翻倍） | 复用已求值属性 |
| R4 | 中 | L515-517 | `Handle.values/rect/state` TODO 空壳 → 公开 `Value()/Rect()/State()` 永远返回空（A2 的具体落点） | 实现或移除 API |
| R5 | 中 | L378、L940 | `SetProp` 无类型校验（TODO）；overrides 仅对静态 `n.ID` 生效 → 动态 `:id` 节点的 SetProp 静默无效 | 校验类型；overrides 按求值后 id 匹配 |
| R6 | 中 | L1548 附近 | `range(n)`：`make([]any, int(n))` 负数 panic、巨数 OOM，无上界；`len` 只认 string/[]any/map → VM 的 `[]string` 字段 len 恒 0（与 host.len 不一致，A6） | n 钳制上界；len 用 reflect 通用实现 |
| R7 | 中 | toBool | float32/int64/uint 零值返回 true（未识别类型一律 true） | 统一真值规则（A6） |
| R8 | 中 | L1795 | `ui.MustParseSVG`：坏 SVG → panic 崩溃；mygo 提供非 panic 版 `ui.ParseSVG`（ui/svg.go L58） | 改用 ParseSVG 并上报错误 |
| R9 | 中 | renderNode | 忽略 `IsElse` → 根节点 v-else 无条件渲染 | 根节点同样处理 v-if/v-else 链 |
| R10 | 低 | L522、L446 等 | `Render(c interface{})` 弱类型静默失败；`Find` 忽略 viewName 跨视图 id 串扰；`errSeen` 无界增长；自定义组件事件 MakeFunc 闭包丢弃运行时参数（与 en.Emit 路径不一致） | 类型断言失败显式报错；Find 加视图限定；errSeen 设上限 |

### 3.3 internal/expr/expr.go（表达式引擎）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| E1 | 高 | L824-827 | `==`/`!=` 用 `fmt.Sprintf("%v")` 比较 → `1 == "1"` 为 true，类型不安全且每帧字符串分配 | 数值归一后按类型比较；字符串仅与字符串比 |
| E2 | 中 | toFloat、"+" | `toFloat` 只认 float64/int → VM 的 int64/float32 字段算术报错（与 render.toFloat 不一致）；`+` 仅 string+string，字符串拼数字报错 | 统一数值转换（A6）；`+` 支持字符串化拼接或明确文档 |
| E3 | 中 | 解析器/Eval | 不支持下标 `items[0]`、科学计数法；解析无深度限制（深嵌套可栈溢出）；Eval 无 recover | 补下标；限制深度；Eval 兜底 |
| E4 | 低 | L309 | 多余分号 | 清理 |

### 3.4 internal/viewmodel/viewmodel.go（反射绑定）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| V1 | 中 | L258、L179 | `SetField` 类型不匹配/nil → panic；`CheckChanges` 用 `Call(nil)` 要求回调零参，带参回调 panic | 返回 error；注册期校验回调签名 |
| V2 | 中 | 命名映射 | 缩写字段命名不一致：`URL` → 属性 `url` → 回调期望 `onUrlChanged`，宿主按 Go 惯例写 `OnURLChanged` 找不到；`_ = numArgs` 死代码 | 统一缩写规则并文档化；清理死代码 |
| V3 | 低 | 整体 | 无锁，线程安全全靠宿主契约（A1 的组成部分） | 随 A1 一并解决 |

### 3.5 internal/parser/parser.go（手写解析器）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| P1 | 低 | advance() 等 | 按字节计 col → 多字节字符列号不准；引号未闭合静默接受；重复属性无检测（编译期 last-wins）；单子节点直接作根、多子节点匿名根（Tag=""）；v-for 要求 " in " 两侧空格 | 按 rune 计列；未闭合引号报错；重复属性告警；放宽 in 两侧空白 |

### 3.6 internal/mygoui/components.go（组件适配层，2663 行）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| C1 | 高 | L2167-2182（checkboxStateSpec） | **v-model 回写逻辑只注册在 `@change` 回调内**：未绑定 `@change` 时 `OnChange` 根本不注册，用户切换三态框只改帧内局部 `state`，VM int 字段永不回写 → v-model 静默失效 | 回写与事件解耦：无条件注册 OnChange 做回写，Emit 仅在 HasEvent 时调用 |
| C2 | 中 | L2597-2630（listSpec） | source 回退只认 `[]any` → VM 的 `[]string` 数据源 count 恒 0；key/label 要求精确 `func(int) any`/`func(int) string` 签名，不符静默忽略 | 用 reflect 取长度；签名不符显式报错 |
| C3 | 中 | L2103-2113 vs L2204-2207 | text-input 未绑 v-model 时向 mygo 传 nil 指针，radio 则建临时变量——nil 处理策略不一致，依赖上游对 nil 的容忍度 | 统一「未绑定→帧内临时变量」策略 |
| C4 | 低 | L1976-1977 等 | `ApplyFallback` 透传未声明属性，与严格模式「未声明属性报错」的校验语义冲突（仅宽松模式可达），文档未说明 | 明确 fallback 的适用模式并文档化 |

### 3.7 dsl/ext/node.go（扩展渲染上下文）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| N1 | 中 | L315 | `ApplyFallback` 迭代 Props **map** → 多属性链式调用顺序非确定；每帧反射调用开销 | 按属性名排序；缓存转换结果 |
| N2 | 中 | L425-433 | `convertForMethod`：Go 中 int→string 可 Convert（**rune 转换**）→ 数值属性值传给 string 参数变成乱码字符（如 65→"A"） | 禁止 int→string 隐式转换，仅允许显式字符串化 |
| N3 | 中 | L93-138 | `Node.Bool` 对未识别类型（含 int64/float32/uint 零值）返回 true；`Float/Int` 不认 uint/int8/16/32 → 静默 0 | 统一转换（A6） |
| N4 | 低 | L248-286 | Layout 忽略 gap/width/height/radius 的 0/负值（无法显式清零）；border 宽度硬编码 1；透明黑 background 无法设置；getElementMethods 与 reflectmeta 重复 | 区分布尔「未设置」与零值；border 支持宽度参数 |

### 3.8 dsl/host.go（宿主注册表）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| H1 | 高 | L18-28、L54-176 | **Host 无任何锁**：Translate/Theme/Icon/Image/Bind/Action/Func 全部裸写 map，且 L134/L141 注释明确「支持渲染期懒注册（渲染器实时查找）」→ 宿主从协程注册图标/位图时与 UI 线程读取构成 concurrent map read/write，**fatal 不可 recover**。全局注册表有 globalMu，Host 反而没有 | Host 加 RWMutex；或明确「注册必须在主线程」并去掉懒注册承诺 |
| H2 | 中 | L43-51 | `ThemeAccessor.GetMember` 恒返回 nil,nil 的存根，且 Host.themeAccessor 从未被消费（渲染器用 internal 真实实现）→ 误导性死公开类型 | 移除或实现 |
| H3 | 中 | L147-149、L340-342 | `Host.Components`、`RegisterFunc` no-op 公开 API | 实现或移除（A2） |
| H4 | 中 | L323-337 | `goTypeToSchemaType` 把 slice/map/struct/ui.Color 全映射为 TypeString → 自定义组件的颜色/数组字段静态校验类型错误 | 补 Color/List/Strings/Any 映射 |
| H5 | 低 | L84-97、L112-125 | `range(n)` 负数 panic/巨数 OOM；toInt 截断无范围检查；TryRegister 事件列表来自 map 迭代顺序不稳 | 上界钳制；排序 |

### 3.9 dsl/check.go（静态校验入口）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| K1 | 高 | L106-149 | `checkSchemaRefs` 是**空壳**：读文件后 `_ = content; _ = builtinVars; _ = schemaVars; _ = schemaActions`，注释自认「这里简化处理，实际应该用解析器」。`WithSchema`/CLI `--schema` 的变量动作校验完全不做，永远「校验通过」 | 基于已解析 AST 实现引用校验，或暂时移除该选项 |
| K2 | 中 | L21-23、L40-53 | `WithStrictNs`、`WithCheckLocales` 选项存入 config 后**从未被读取**（死选项） | 实现或移除 |
| K3 | 低 | L80-88 | Check 把 `err.Error()` 按行拆分重新包装为独立 error → 丢失错误链、多行消息碎片化 | 直接保留原始 error 列表 |

### 3.10 dsl/i18n.go（多语言）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| I1 | 中 | L238-258 | `formatMessage` 自称 ICU MessageFormat，实际 plural 是空 TODO（L244-246）、命名占位符替换是 TODO（L255）→ ARB 声明的 `{name}` 占位符**永不替换**；位置替换用顺序 ReplaceAll，参数值中含 `{1}` 会被后续轮次二次替换 | 实现命名占位符与基本 plural；一次性扫描替换避免二次替换 |
| I2 | 低 | L118-122、L125 | LoadLocales 把任何 ReadDir 错误（含权限错误）当「目录不存在」静默返回空目录；BCP47 正则拒绝小写 region 等合法变体；无 locale 回退链（zh-TW→zh） | 区分错误类型；放宽标签；加回退链 |

### 3.11 internal/preview/preview.go（预览器）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| PR1 | 高 | L126-132 | Content 回调中 `state.doc`/`state.view` **无锁读取**（render 内的 RLock 不覆盖这段），而 `load()` 在 fsnotify 防抖协程持写锁更新 → 数据竞争 | FitWindow 调用纳入同一读锁，或快照 doc/view |
| PR2 | 高 | L139-195、L134 | 热重载 `load()` 完成后**没有任何 Invalidate/Update** → 窗口不重绘，文件修改不可见；`state.win` 赋值后从未使用（grep 证实仅 L134 一处） | load 成功后 `w.Invalidate()`（协程安全） |
| PR3 | 中 | L27-31、L242-263、L265-275 | WithMock/cfg.repeat 死选项；画廊存根；新建子目录不加入监听；watcher 永不 Close | 补齐或移除；监听 Create 目录事件 |
| PR4 | 低 | L148-157 | `filepath.Rel` 在 Windows 产生反斜杠路径直接交给 fs.FS/path 运算 → 子目录模板的资源相对解析可能失败 | `filepath.ToSlash` 归一 |

### 3.12 display 模块（dsl/display*.go + internal/display/，新增未跟踪）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| D1 | 严重 | internal/display/display_linux.go、display_darwin.go | linux/darwin 实现依赖 cgo（X11/Xrandr、Cocoa），`CGO_ENABLED=0` 时 cgo 文件被排除 → `Monitor` 未定义，**实测 GOOS=linux/darwin 构建失败**；无纯 Go 回退。mygo 本体 purego 可交叉编译，本库破坏了这一能力 | 提供非 cgo 回退（如退回鼠标选屏 + Show），或用 build tag 显式隔离并文档化 |
| D2 | 严重 | internal/display/display_darwin.go L13-24、L53；dsl/display_darwin.go L31 | ① `CGDisplayForWindow` 并非 CoreGraphics 公开 API（官方头文件无此函数，正确做法是 `window.screen.deviceDescription[@"NSScreenNumber"]`），预计链接失败；② `C.activate_window(C.uintptr_t(hwnd))` 向 `void*`（cgo 映射 unsafe.Pointer）传整型 → cgo 编译错误；③ `NSApp keyWindow` 取的是**本应用**窗口，与 Windows `GetForegroundWindow`（系统前台）语义不一致——热键场景前台是别的应用，keyWindow 为 nil 永远回退鼠标选屏。（本机无 macOS 工具链，基于 cgo/API 语义推断） | 重写 darwin 路径：AppKit 取 screen number；传参改 unsafe.Pointer；前台窗口语义用 CGWindowListCopyWindowInfo 或明确文档差异 |
| D3 | 中 | internal/display/display.go L12-20；dsl/display.go L45-88 | Manager/DisplayManager 无锁；Show/Toggle/Hide 典型调用方是热键协程，与主线程 SetWindow/渲染并发 → currentWindow/currentScale 数据竞争；Toggle 的 IsVisible→Hide/Show check-then-act 非原子 | 加锁或约定全部经 RunOnMain 调用并文档化 |
| D4 | 中 | display.go L49-51、L56-64 | `NeedsRecreate` 在 currentScale==0（未调用 SetWindow）时恒 false，跨 DPI 重建永不触发；Recreate 后 Document 绑定不迁移（A4） | 首次 Show 记录 scale；提供重绑定钩子 |
| D5 | 低 | dsl/display_linux.go L12-23；dsl/display_test.go | Xlib 未 XInitThreads、独立连接操作他窗口；测试只验证注册不验证行为（`_ = called`） | 评估线程安全；补行为测试 |

### 3.13 cmd/（CLI 与生成器）

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| G1 | 中 | cmd/mygo-dsl/main.go L100-113 | check 假设所有文件同目录（`dir=Dir(files[0])`、`Base(f)`）→ 跨目录文件校验读错文件或误报 | 按目录分组或改用绝对路径 fs |
| G2 | 中 | cmd/mygo-dsl-preview/main.go L38-61 | `--theme`/`--repeat` TODO、`--components` 只打印标题、`--gallery` 存根；未知选项被当目录吞掉 | 补齐或报错退出 |
| G3 | 低 | cmd/mygo-dsl-gen/main.go L175-202、模板 L523 | locateModule 硬编码「模块路径＝前 3 段」；生成的 init() 忽略 ext.Define 错误（components.go init 则 panic，策略不一致） | 用 go list 精确解析；统一错误策略 |

---

## 4. mygo 适配度审查

### 4.1 适配良好之处
- **线程接线正确**：`WithWindow` 接 `mygo.RunOnMain` + `w.Invalidate`，与上游语义吻合——`RunOnMain` 主线程内联执行、协程投递等待（loop.go L96-109）；`Invalidate` 协程安全且合帧（content.go L157-168）。toggle 的读改写包进 RunOnMain 符合设计 D3。
- **v-model 指针语义**：mygo 控件直接持有 `*bool/*string` 并在 UI 回调内写回（api_gen.go L2680 等），DSL VM 模式直传字段指针，适配正确（checkbox-state 除外，C1）。
- **组件覆盖**：90 个标签与 README 一致，抽查的 button/switch/text-input/list/modal 等映射与上游构造函数签名吻合；`Constructor` 字段用于对账是好实践。
- **事件时机**：mygo `OnChange` 语义为「绑定值变更后、视图重建前」（ui/actions.go L37-39），DSL 的 Emit 在控件回调内触发，时机正确。

### 4.2 适配缺陷
| # | 严重度 | 问题 | 关联 |
|---|---|---|---|
| M1 | 严重 | 动作协程执行宿主代码与 mygo「主线程即时模式」契约冲突，README 自身契约也矛盾 | A1 |
| M2 | 高 | 生成器假设的 API 形状（*T 链式）与 mygo 真实 Element 值接收者链式不符，自动适配机制空转 | A3 |
| M3 | 严重 | display 模块引入 cgo 依赖，破坏 mygo purego 交叉编译能力；darwin 实现编译/链接级错误 | D1/D2 |
| M4 | 中 | auto-height 绕开原生 FitContent/fitter，帧内 SetContentSize 有重入风险，动画无取消 | A5/L2 |
| M5 | 中 | 坏 SVG 用 MustParseSVG 崩溃，上游有 ParseSVG 错误版 | R8 |
| M6 | 中 | 对账测试 `TestComponentReconciliation` 的 mapped 集合是**硬编码愿望清单**（reconcile_test.go L90-132），不反映真实注册——删掉某 Spec 测试照样绿；定位失败 `t.Skipf` 静默跳过；且它建议的修复手段（go generate）本身不可用 | A3 |
| M7 | 低 | `golang.org/x/sys` 在 go.mod 标 indirect，但 dsl/display_windows.go 直接 import → `go mod tidy` 应升为直接依赖 | go.mod L15 |

---

## 5. 测试与工程质量

| # | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| T1 | 高 | internal/render/thread_test.go L254-301 | `TestRenderAndActionConcurrent`（对应 tasks 5.5「渲染与动作并发 -race」）名不副实：「渲染」一侧只并发调用 `logError`，**从未调用 Render/renderNode**，mockResolver.GetVar 恒返回 nil——真正的竞争面（动作协程写 VM vs UI 线程渲染读 VM）完全未覆盖。tasks.md 勾选的「-race 全绿」既无法本地复现，其测试本身也无效 | 用真实 VM + 真实 Render 循环重写该测试；在具备 cgo 的环境跑 -race |
| T2 | 中 | 仓库根 | **无 CI**（无 .github/workflows，无任何 CI 配置）→ build/vet/test/对账全靠本地手工，「-race 全绿」类声称无持续验证 | 建 CI：多平台 build + vet + test（含 cgo 环境 -race）+ 对账测试 |
| T3 | 中 | dsl/auto_height_test.go、auto_height_change_test.go | 临时 .mgv 写入**包源码目录**（os.WriteFile + os.DirFS(".")），崩溃即残留、并行冲突；`t.Skip("测量值尚未就绪")` 可静默跳过核心断言；TestVMChangeButTreeUnchanged 末段只 t.Log 无断言 | 改 t.TempDir/fstest.MapFS；Skip 改 Fatal；补断言 |
| T4 | 中 | internal/render/thread_test.go L56、L63、L75 | `time.Sleep(10ms)` 等待协程完成 → 慢机器/CI 上 flaky | 用 channel/WaitGroup 同步 |
| T5 | 低 | dsl/display_test.go L27-39 等 | 只测注册不测行为（`_ = called`）；reconcile 定位失败静默 Skip | 补行为断言；Skip 改环境探测显式标记 |
| T6 | 低 | 仓库卫生 | 20 个文件长期未提交（+1376/-119），display 模块与线程测试处于未跟踪状态，openspec 任务已全勾选但代码未入库 | 尽快按规范提交，避免「任务完成」与仓库状态脱节 |

---

## 6. 问题汇总与修复优先级

**统计**：严重 5（A1、R1、D1、D2、M1/M3 与前述同源不重复计）；高 12（A2、A3、L1、L2、R2、E1、C1、H1、K1、PR1、PR2、T1）；中 30+；低 20+。

### 第一优先级（崩溃 / 构建 / 默认竞争）
1. **R1**：executeAction 协程加 recover（一行级修复，收益最大）。
2. **A1**：动作分发默认走 RunOnMain，或提供同步选项 + 文档首屏警示；同步修订 README 线程契约。
3. **D1/D2**：display 模块提供非 cgo 回退修复 linux/darwin 构建；重写 darwin Monitor/Activate（CGDisplayForWindow 不存在、void* 传参错误、前台语义不一致）。
4. **H1**：Host 加锁，保住「渲染期懒注册」承诺。
5. **PR1/PR2**：预览器热重载加锁 + Invalidate（否则预览核心功能失效）。

### 第二优先级（核心功能失效 / 严重误导）
6. **C1**：checkbox-state 回写与 @change 解耦。
7. **K1/A2**：Schema 校验、Handle 状态查询等空壳 API 实现或下线；清理死选项（K2、G2）。
8. **A3/M6**：生成器按 Element API 重写或下线；对账测试改用真实注册集。
9. **L1**：组件模板编译错误不得吞掉。
10. **R2**：v-for 节点 id 注册；**E1**：相等比较类型安全。
11. **T1/T2**：重写并发测试并建立 CI（含 -race）。

### 第三优先级（一致性 / 健壮性）
12. **A6**：收敛数值转换/真值/len/range/命名工具为单一实现，连带消除 E2、R6、R7、N3、C2、H5。
13. **L2/A5**：auto-height 动画取消机制，评估改用原生 FitContent。
14. **L3/L4/L6、V1/V2、N1/N2、R3/R5/R8/R9、I1、G1、D3/D4**：按表逐项修复。

### 第四优先级（卫生）
15. 低级别条目：注释与实现对齐（L2/L5）、错误链保留（K3/L8）、测试临时文件治理（T3）、go.mod tidy（M7）、未提交代码入库（T6）、死代码清理（H2、reflectmeta.colorTypeName、parser 分号等）。

---

## 7. 结语

mygo-dsl 的 DSL 管线设计（加载期编译校验 + 声明式 Spec + 即时模式渲染）方向正确，ext 扩展机制与反射缓存具备工程水准，90 个组件的映射覆盖与 README 宣称一致。当前主要风险不在「功能多少」，而在**承诺与实现的一致性**：线程契约、校验能力、自动适配、跨平台支持四处存在「文档说有、实际没有或相反」的落差，且缺乏 CI 与有效并发测试兜底。建议按第 6 节优先级收敛，先消除崩溃与默认竞争，再补齐或下线空壳 API，最后以单一实现收敛类型转换族问题。