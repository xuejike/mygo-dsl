## Why

上一提交（f7af7f0）已把事件动作改为协程执行，但线程模型不完整、不安全：动作协程里 `logError` 直接写渲染器的 `errSeen` map，与 UI 线程的渲染读取构成并发 map 读写（可致 fatal crash）；内置 `toggle` 与宿主动作在协程中直接改 ViewModel 状态，而渲染在 UI 线程读同一状态，存在数据竞争；动作完成后没有任何自动刷新机制，宿主忘记调 `Window.Update()` 界面就不更新；事件参数表达式每次触发都重新解析编译，白白占用 UI 线程。需要把"UI 更新全部在 UI 线程、事件数据处理全部在协程"的分工落实为完整、可验证的机制。

## What Changes

- 确立线程分工契约：UI 线程负责渲染、作用域恢复、事件参数求值、状态提交与重绘；协程只负责动作体（数据处理）执行
- 新增主线程钩子：`render.HostAccess` 增加 `RunOnMain`（同步回主线程）与 `Refresh`（线程安全请求重绘）两个宿主钩子；DSL 层新增 `WithWindow(w)` 便捷选项（自动接 `mygo.RunOnMain` 与 `Window.Invalidate`）及对应的函数式选项，供无窗口/测试环境注入假实现
- 动作完成后自动请求重绘：协程中动作执行结束（无论成功或失败）即调用 `Refresh` 钩子，宿主不再需要手动补一次刷新
- DSL 自有状态写回走主线程：内置 `toggle` 等直接改 ViewModel 的动作，其写状态阶段经 `RunOnMain` 钩子提交到 UI 线程；宿主动作的状态修改遵循 mygo 标准模型（经 `Window.Update`/`RunOnMain`），文档给出明确契约与示例
- 错误日志线程安全：`logError` 的 `errSeen` 去重 map 加锁保护，允许 UI 线程与动作协程并发调用
- 事件参数加载期预编译：`@tap="remove(i)"` 的动作名与参数表达式在 `compileAttr`/快捷键编译期一次性解析编译，事件触发时只在 UI 线程求值，不再每次 `parseActionCall` + `expr.Compile`；非法参数表达式改为加载期报错（与其他表达式一致）
- 文档更新：syntax.md / custom-components.md / getting-started.md 明确线程模型、`WithWindow` 接线方式与"动作内改状态须回主线程"的契约
- 新增线程行为测试：参数求值同步性与作用域正确性、动作异步执行、完成后自动刷新、并发错误日志、toggle 主线程提交；`go test -race ./...` 全绿

## Capabilities

### New Capabilities

- `event-threading`: 事件分发的线程模型——UI 线程求值参数并分发动作到协程执行，动作完成后自动回到 UI 线程刷新；DSL 自有状态写回经主线程钩子提交，渲染器共享状态线程安全，事件参数加载期预编译

### Modified Capabilities

（无现有 spec 需要修改）

## Impact

- **修改代码**：`internal/render/render.go`（HostAccess 钩子、executeAction 自动刷新、logError 加锁、Attr 预编译字段与求值路径）、`internal/render/shortcuts.go`（快捷键动作预编译）、`dsl/load.go`（compileAttr 预编译事件参数、WithWindow/函数式选项、compositeResolver.toggle 主线程提交）、`dsl/host.go`（如需承载钩子配置）
- **新增 API**：`dsl.WithWindow(w *mygo.Window)`、`dsl.WithRunOnMain(fn)`、`dsl.WithRefresh(fn)`（均为 LoadOption，向后兼容，不配置时行为退化为现状直写/无自动刷新）
- **依赖**：`dsl` 包新增对 `github.com/egoist/mygo` 根包的导入（WithWindow 用），同一模块依赖，无新外部模块
- **行为变化**：非法事件参数表达式由"触发时日志报错"提前为"加载期报错"；动作完成自动触发一次重绘（Invalidate 合帧，无额外帧开销）
- **文档**：docs/guide/syntax.md、custom-components.md、getting-started.md
- **测试**：internal/render 与 dsl 包新增线程行为用例；全量 `-race` 验证