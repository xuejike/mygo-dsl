## 1. 渲染器钩子与线程安全基础（internal/render）

- [x] 1.1 `HostAccess` 新增 `RunOnMain func(fn func())` 与 `Refresh func()` 字段，注释写明线程语义与 nil 退化行为（D1）
- [x] 1.2 `Renderer` 增加 `errMu sync.Mutex`，`logError` 对 `errSeen` 的查/写加锁，保持去重语义（D4）
- [x] 1.3 `executeAction` 以 `defer` 在动作结束（含出错）后调用 `r.host.Refresh()`（nil 安全）；补注释固化协程边界不变量：只允许触碰 resolver、logError、钩子（D2/D6）

## 2. 事件参数加载期预编译

- [x] 2.1 `render.Attr` 新增 `EventName string`、`EventArgExprs []expr.Expr`；`render.Shortcut` 新增同名预编译字段（D5）
- [x] 2.2 `dsl/load.go` `compileAttr` 事件分支：`parseActionCall` 拆分后逐个 `expr.Compile`，非法表达式计入 Load 错误（带源位置）；`compileShortcut` 同样预编译动作参数
- [x] 2.3 `prepareActionArgs` 改为对预编译表达式求值（删除触发路径的 `parseActionCall`/`expr.Compile`）；`callAction`/`callActionWithArgs` 保持"自带参数优先、否则透传运行时参数"语义；`PrepareShortcuts` 闭包改用预编译字段

## 3. DSL 自有状态写回主线程提交

- [x] 3.1 `compositeResolver` 持有 `runOnMain func(func())`（Load 期注入），`toggle` 的读改写整体包进钩子；钩子为 nil 时原地执行（D3）

## 4. dsl 接线选项

- [x] 4.1 新增 `WithRunOnMain(fn func(func()))`、`WithRefresh(fn func())` LoadOption，写入 `loadConfig` 并透传到 `render.HostAccess`；后应用者覆盖先应用者
- [x] 4.2 新增 `WithWindow(w *mygo.Window)`：接线 `mygo.RunOnMain` 与 `w.Invalidate`；dsl 包引入 mygo 根包导入，验证无头测试不受导入副作用影响

## 5. 测试与验证

- [x] 5.1 render 层线程行为测试（假钩子 + channel 同步）：参数在调用线程同步求值且 v-for 作用域正确、动作异步执行（分发立即返回）、成功/出错后 Refresh 各调用一次、nil 钩子不 panic、运行时参数透传与自带参数优先
- [x] 5.2 `logError` 并发安全测试：渲染同时多协程报错误，`-race` 干净且唯一错误只记录一次
- [x] 5.3 `toggle` 主线程提交测试：配置假 RunOnMain 时读改写发生在钩子内；未配置时原地取反
- [x] 5.4 预编译测试：非法参数表达式 Load 报错带位置；合法事件反复触发不重复编译；快捷键带参动作同样预编译
- [x] 5.5 渲染与动作并发 `-race` 测试：UI 线程持续渲染 + 多动作协程执行，无数据竞争
- [x] 5.6 全量验证：`go build ./...` 与 `go test ./...` 全部通过

## 6. 文档更新

- [x] 6.1 `docs/guide/syntax.md` 事件与动作章节：线程分工契约（UI 线程求值/协程执行/自动刷新）、参数表达式加载期校验说明
- [x] 6.2 `docs/guide/custom-components.md` 事件异步分发章节：改为 `WithWindow` 接线示例，明确"动作内改 UI 可见状态须经 Window.Update/RunOnMain"契约与"禁止 UI 线程同步等动作结果"提示
- [x] 6.3 `docs/guide/getting-started.md`：加载示例补 `dsl.WithWindow(w)` 一行接线