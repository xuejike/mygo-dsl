## Context

mygo 的线程模型（`loop.go` / `content.go`）：

- 主线程（UI 线程）跑事件循环与 Content 重建（渲染）；
- `mygo.RunOnMain(fn)`：同步把 fn 提交到主线程执行（已在主线程则立即执行）；
- `Window.Update(fn)`：异步在主线程执行 fn 并强制重建一帧；
- `Window.Invalidate()`：任意协程安全调用，合帧请求重绘（下一帧前的多次调用只产生一帧）。

mygo-dsl 现状（f7af7f0 之后）：

- `renderSpec` 的 `en.Emit` 与自定义组件事件闭包：UI 线程恢复捕获作用域 → `prepareActionArgs` 求值参数 → `go executeAction` 协程执行 `resolver.CallAction`；快捷键走同一 `callAction` 路径；
- 缺陷：
  1. `executeAction` 在协程里调 `r.logError`，写 `errSeen` map 与 UI 线程渲染期读写竞争（并发 map 读写可致 fatal）；
  2. 内置 `toggle`（compositeResolver）与宿主动作在协程中直接改 ViewModel 字段，UI 线程渲染读同一字段，数据竞争；
  3. 动作完成后无自动重绘，依赖宿主记得 `Window.Update()`；
  4. `prepareActionArgs` 每次事件都 `parseActionCall` + `expr.Compile`，UI 线程重复开销；
  5. 渲染器其余状态（scope 栈、idRegistry、overrides、translateCache 等）按"仅 UI 线程访问"设计，协程路径必须守住这条边界。

约束：`internal/render` 必须保持无头可测（`ui.NewTester`，无应用事件循环），不能直接依赖运行中的 mygo 后端；公开 API 向后兼容。

## Goals / Non-Goals

**Goals:**

- 线程分工契约落地：UI 线程 = 渲染 + 作用域 + 参数求值 + 状态提交 + 重绘；协程 = 动作体执行；
- 动作完成后自动回到 UI 线程刷新（宿主零负担）；
- DSL 自有的状态写回（内置 toggle）经主线程钩子提交；
- 渲染器被协程触碰的共享状态（errSeen）线程安全；
- 事件参数加载期预编译，事件触发路径零解析零编译；
- 全量 `go test -race` 通过，新增线程行为确定性测试。

**Non-Goals:**

- 不拦截/包装宿主动作内部的状态修改——宿主遵循 mygo 标准模型（经 `Window.Update`/`RunOnMain` 改状态），DSL 只负责提供便捷接线与文档契约；
- 不做动作串行化/排队/取消/超时（多事件并发执行是既有语义，保持）；
- 不改 `CallAction` 签名、不引入"动作返回 diff 再提交"的新协议（破坏性 API 变更）；
- 不处理 v-model 回写路径（本就在 UI 线程渲染期执行，无需改动）。

## Decisions

### D1：主线程能力以函数钩子注入，而非 render 直连 mygo 根包

`render.HostAccess` 新增两个字段：

```go
RunOnMain func(fn func()) // 同步提交到 UI 线程执行；nil 时原地执行（无头/测试退化）
Refresh   func()          // 线程安全请求重绘；nil 时忽略
```

dsl 层新增 LoadOption：

- `WithWindow(w *mygo.Window)`：一键接线 `RunOnMain = mygo.RunOnMain`、`Refresh = w.Invalidate`（生产推荐）；
- `WithRunOnMain(fn func(func()))` / `WithRefresh(fn func())`：函数式注入，供测试与自定义宿主；后应用者覆盖先应用者。

**备选与否决**：render 直接 import mygo 根包调 `RunOnMain` —— 无头测试无后端可运行，且把渲染器耦合到应用层；否决。钩子为 nil 时退化为现状（直写/不刷新），保证向后兼容与测试可用。

### D2：自动刷新用 Invalidate 语义，动作结束（含出错）必调

`executeAction` 以 `defer` 方式在动作返回后调用 `r.host.Refresh()`。选 Invalidate（合帧）而非 `Update(nil)`（每次强制重建）：多个动作密集完成时只产生一帧。出错也刷新——宿主可能需要在界面呈现错误状态，且 Invalidate 开销可忽略。

### D3：状态写回契约——DSL 自有写回走钩子，宿主写回遵循 mygo 模型

- 内置 `toggle`：整个"读当前值→取反→写回"包进 `RunOnMain` 钩子（compositeResolver 持有钩子引用，由 Load 注入）；
- 宿主 ViewModel 方法 / Host.Action：在协程中执行，修改 UI 可见状态须自行经 `Window.Update`/`RunOnMain`（mygo 官方模型）。DSL 无法在不破坏 API 的前提下拦截任意宿主写操作；用文档契约 + `WithWindow` 便捷接线 + 宿主侧 `-race` 检查兜底。

**备选与否决**：给 ViewModel 全部读写加锁——渲染路径每个字段访问都要包锁，侵入大、性能差，且宿主直接持有 VM 指针仍可绕过；否决。动作整体回主线程执行——违背"数据处理不占 UI 线程"的目标；否决。

### D4：logError 用互斥锁保护 errSeen

错误是低频路径，`sync.Mutex` 保护 `errSeen` 的查/写即可，UI 线程与协程均可安全调用，去重语义不变。**备选**：把错误 post 到主线程再记——依赖钩子、延迟日志、复杂化；否决。

### D5：事件参数加载期预编译

- `render.Attr` 增加 `EventName string` 与 `EventArgExprs []expr.Expr`；`compileAttr` 对事件属性一次性 `parseActionCall` + `expr.Compile`，非法表达式计入 Load 错误（与 v-if/插值等一致）；
- `render.Shortcut` 同样增加预编译字段，`compileShortcut` 期编译；
- 触发路径：UI 线程恢复作用域 → 对预编译表达式求值 → `go executeAction(name, values, pos)`；`callActionWithArgs` 语义保持（动作自带参数表达式时忽略运行时参数）；
- 保留 `parseActionCall` 供加载期使用；删除触发路径上的字符串解析与编译。

**行为变化**：非法参数表达式从"触发时日志"提前为"加载期报错"。合理且与其他表达式一致，proposal 已标注。

### D6：协程边界不变量

动作协程只允许触碰：resolver（宿主所有）、线程安全的 logError、Refresh/RunOnMain 钩子。禁止访问渲染器渲染态（scope、idRegistry、overrides、translateCache、theme、svgCache 等）。`executeAction` 加注释固化该不变量；参数一律以值形式传入协程。

## Risks / Trade-offs

- [宿主动作仍在协程里直改状态] → 契约文档 + WithWindow 示例 + 建议宿主开 `-race`；DSL 层面无法强制，属 mygo 模型固有边界
- [非法参数表达式提前到加载期报错，可能使旧模板 Load 失败] → 与其他表达式校验一致，属修正而非回归；文档注明
- [RunOnMain 从协程同步等待主线程，若宿主在 UI 线程阻塞等待该动作会死锁] → 文档明确禁止"UI 线程同步等动作结果"；钩子语义与 mygo.RunOnMain 一致
- [dsl 包新增 import mygo 根包] → 同模块依赖，无新外部模块；实现时验证无头测试（ui.NewTester）不受导入副作用影响
- [每次动作完成多一次 Invalidate] → 合帧机制保证至多一帧，开销可忽略
- [多动作并发写同一宿主状态] → 保持既有并发语义，文档提示需要顺序性时宿主自行串行化

## Migration Plan

1. 纯增量：新 LoadOption 均可选，不配置时行为与现状一致（除参数预编译的报错时机）；
2. 宿主升级路径：`dsl.Load(..., dsl.WithWindow(w))` 一行接线即获得自动刷新与主线程提交；
3. 回滚：revert 即可，无数据/格式迁移。

## Open Questions

（无——钩子 nil 退化语义、刷新时机、预编译报错时机均已在上文定案）