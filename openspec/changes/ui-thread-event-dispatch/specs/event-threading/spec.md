## ADDED Requirements

### Requirement: 事件参数在 UI 线程求值并恢复作用域
事件触发时，系统 SHALL 在调用线程（UI 线程）恢复声明处捕获的作用域，并对动作参数表达式求值；随后 SHALL 仅把求值后的值传入动作协程。动作协程 MUST NOT 访问渲染器作用域。

#### Scenario: v-for 变量作为动作参数
- **WHEN** `v-for` 循环内的组件触发 `@tap="remove(i)"`
- **THEN** 参数 `i` 在 UI 线程按捕获的循环变量求值，动作协程收到的是求值后的具体值

#### Scenario: 运行时事件参数透传
- **WHEN** 事件携带运行时参数（如 `@choose` 的按钮索引）且动作写法不带参数表达式
- **THEN** 运行时参数原样传入动作协程

#### Scenario: 动作自带参数优先
- **WHEN** 事件携带运行时参数但动作写法自带参数表达式（如 `@choose="pick(1)"`）
- **THEN** 按表达式在 UI 线程求值，忽略运行时参数

### Requirement: 动作体在独立协程中执行
事件分发 SHALL 在独立协程中执行动作体（`Resolver.CallAction`），分发调用 MUST 立即返回、不等待动作完成；多个事件的动作 MAY 并发执行，互不阻塞。

#### Scenario: 耗时动作不阻塞分发
- **WHEN** 动作体执行耗时操作（如睡眠或网络请求）
- **THEN** 事件分发调用立即返回，UI 线程不被占用

#### Scenario: 多事件并发
- **WHEN** 两个事件先后触发且各自的动作均在执行中
- **THEN** 两个动作协程并发运行，第二个不必等待第一个完成

### Requirement: 动作完成后自动请求重绘
动作协程结束时（无论成功或返回错误），系统 SHALL 调用宿主配置的 `Refresh` 钩子请求 UI 重绘；钩子 MUST 可被协程安全调用。未配置钩子时 SHALL 静默跳过。

#### Scenario: 动作成功后刷新
- **WHEN** 动作成功执行完毕且配置了 Refresh 钩子
- **THEN** Refresh 钩子被调用一次

#### Scenario: 动作出错后仍刷新
- **WHEN** 动作返回错误且配置了 Refresh 钩子
- **THEN** 错误被记录，且 Refresh 钩子仍被调用一次

#### Scenario: 未配置刷新钩子
- **WHEN** 动作执行完毕但未配置 Refresh 钩子
- **THEN** 不产生 panic，动作结果照常生效

### Requirement: DSL 自有状态写回经主线程钩子提交
DSL 内置的直接修改 ViewModel 状态的动作（如 `toggle`）SHALL 在配置了 `RunOnMain` 钩子时把读改写全过程提交到 UI 线程执行；未配置钩子时 SHALL 原地执行（无头/测试退化）。

#### Scenario: toggle 经钩子提交
- **WHEN** 配置了 RunOnMain 钩子且触发 `toggle("flag")`
- **THEN** 布尔字段的读取与取反写回发生在 RunOnMain 钩子内

#### Scenario: 无钩子时原地执行
- **WHEN** 未配置 RunOnMain 钩子且触发 `toggle("flag")`
- **THEN** 字段原地取反，行为与无头测试兼容

### Requirement: 宿主主线程接线选项
dsl SHALL 提供 `WithWindow(w *mygo.Window)` LoadOption，把 `RunOnMain` 接为 `mygo.RunOnMain`、`Refresh` 接为 `w.Invalidate`；并 SHALL 提供 `WithRunOnMain(fn)` 与 `WithRefresh(fn)` 函数式选项供测试与自定义宿主注入。选项 MUST 向后兼容：不配置时渲染与分发行为不变。

#### Scenario: WithWindow 一键接线
- **WHEN** 宿主以 `dsl.WithWindow(w)` 加载文档
- **THEN** 动作完成自动触发 `w.Invalidate()`，DSL 自有写回经 `mygo.RunOnMain` 提交

#### Scenario: 函数式选项注入假实现
- **WHEN** 测试以 `WithRunOnMain`/`WithRefresh` 注入记录用假钩子
- **THEN** 钩子按配置被调用，测试无需真实窗口与事件循环

### Requirement: 错误日志线程安全
渲染器的错误日志（`logError`）SHALL 支持 UI 线程与动作协程并发调用，去重 map 的访问 MUST 受锁保护；同一错误只记录一次的语义保持不变。

#### Scenario: 并发错误日志
- **WHEN** 渲染进行中多个动作协程同时报告错误
- **THEN** 无并发 map 读写崩溃（`-race` 干净），每个唯一错误恰好记录一次

### Requirement: 事件参数加载期预编译
动作名与参数表达式 SHALL 在加载期（事件属性与快捷键编译时）一次性解析并编译；非法参数表达式 MUST 使 Load 返回错误。事件触发路径 MUST NOT 再做字符串解析或表达式编译。

#### Scenario: 非法参数表达式加载期报错
- **WHEN** 模板写 `@tap="remove(i +)"` 等非法参数表达式
- **THEN** Load 返回错误并带源位置，而不是触发时才记日志

#### Scenario: 触发路径零编译
- **WHEN** 合法事件反复触发
- **THEN** 每次触发只对预编译表达式求值，不重复解析/编译

#### Scenario: 快捷键动作同样预编译
- **WHEN** `<shortcuts>` 声明带参数的动作
- **THEN** 参数表达式在加载期编译，触发时仅在 UI 线程求值后分发协程

### Requirement: 动作协程与渲染器状态隔离
动作协程 MUST NOT 访问渲染器的渲染态（作用域栈、ID 注册表、属性覆盖层、翻译缓存、主题、SVG 缓存等）；协程路径仅允许触碰 resolver、线程安全的错误日志与主线程钩子。

#### Scenario: 渲染与动作并发无竞争
- **WHEN** UI 线程持续渲染的同时多个动作协程在执行
- **THEN** `go test -race` 无数据竞争报告