## ADDED Requirements

### Requirement: 注册期构建组件反射元数据缓存

宿主组件通过 `dsl.Register` / `dsl.TryRegister` 注册时，系统 SHALL 一次性构建 `ComponentMeta` 缓存，包含：属性名到字段索引的映射、事件名到字段索引及函数类型的映射、依赖注入字段列表、Render 方法索引。缓存 MUST 以 `reflect.Type` 为键存储，渲染期只读访问。

#### Scenario: 注册时构建属性索引

- **WHEN** 宿主注册 `&Badge{Text: "", Size: 12}`，结构体有导出字段 `Text string`（索引 0）、`Size float32`（索引 1）
- **THEN** 缓存中 `Props["text"] = {FieldIndex: 0, Kind: String}`，`Props["size"] = {FieldIndex: 1, Kind: Float32}`

#### Scenario: 注册时构建事件索引

- **WHEN** 结构体有字段 `OnTap func()`（索引 2）
- **THEN** 缓存中 `Events["tap"] = {FieldIndex: 2, FuncType: func()}`

#### Scenario: 注册时识别依赖注入字段

- **WHEN** 结构体有 nil 接口字段 `Logger Logger`（索引 3）和 nil 指针字段 `DB *sql.DB`（索引 4）
- **THEN** 缓存 `Deps` 列表包含索引 3（接口）和索引 4（指针），值类型字段 MUST NOT 出现在 Deps 中

#### Scenario: 重复注册同类型不重复构建

- **WHEN** 同一结构体类型以不同别名注册两次
- **THEN** 元数据缓存 MUST 复用已构建的 `ComponentMeta`（按 reflect.Type 去重）

### Requirement: 渲染期使用缓存索引赋值

`renderCustomComponent` SHALL 使用缓存的字段索引进行属性赋值、事件注入、依赖注入和 Render 方法调用，MUST NOT 在渲染期调用 `FieldByName` 或 `MethodByName` 进行字符串查找。

#### Scenario: 属性按索引赋值

- **WHEN** 模板写 `<badge text="NEW" size="11" />`，缓存中 text→索引 0、size→索引 1
- **THEN** 渲染器执行 `instVal.Field(0).Set(...)` 和 `instVal.Field(1).Set(...)`，不执行 FieldByName

#### Scenario: 事件按缓存类型注入

- **WHEN** 模板写 `@tap="openDetail"`，缓存中 tap→索引 2、FuncType 为 `func()`
- **THEN** 渲染器使用 `reflect.MakeFunc(cachedFuncType, ...)` 创建闭包并 `Field(2).Set(...)`，不重新推导函数类型

#### Scenario: 数值类型收窄保持正确

- **WHEN** 属性 `size` 静态转换结果为 `float64(11)`，目标字段类型为 `float32`
- **THEN** 渲染器按缓存的 ConvertRule 执行 `vv.Convert(fieldType)` 后赋值，结果为 `float32(11)`

#### Scenario: 颜色字段解包

- **WHEN** 属性 `color` 求值结果为 colorAccessor 或 ui.Color，目标字段类型为 `ui.Color`
- **THEN** 渲染器按缓存规则解包为 `ui.Color` 后赋值

#### Scenario: Render 方法按索引调用

- **WHEN** 缓存中 RenderIdx 为有效方法索引
- **THEN** 渲染器执行 `instance.Method(RenderIdx).Call(...)`，不执行 MethodByName

### Requirement: 宿主组件新增字段自动支持

宿主组件结构体新增导出字段或 On* 函数字段后，重新注册即 SHALL 自动支持对应属性/事件，无需修改 DSL 模块代码。

#### Scenario: 新增属性字段

- **WHEN** 宿主在 Badge 结构体新增 `Author string` 字段并重新编译注册
- **THEN** 模板中 `<badge author="Alice" />` 可正常渲染，DSL 模块代码无需改动

#### Scenario: 新增事件字段

- **WHEN** 宿主在 Badge 结构体新增 `OnLongPress func()` 字段并重新编译注册
- **THEN** 模板中 `<badge @long-press="showMenu" />` 可正常触发，DSL 模块代码无需改动

### Requirement: Spec 组件未知属性反射兜底

当 Spec 组件遇到未在 `Spec.Props` 中声明的属性时，系统 SHALL 尝试通过缓存的方法反射将属性透传到底层 `ui.Element` 的对应链式方法。透传失败时 MUST 静默跳过（不中断渲染）。

#### Scenario: 未知属性透传成功

- **WHEN** mygo 升级后 `*Button` 新增 `Loading(bool)` 方法，DSL Spec 尚未声明 `loading` 属性，模板写 `<button loading />`
- **THEN** 渲染器通过方法缓存找到 `Loading` 方法，调用 `el.Loading(true)`，组件正常渲染

#### Scenario: 未知属性无对应方法

- **WHEN** 模板写 `<button foo="bar" />`，底层 Element 无 `Foo` 方法
- **THEN** 渲染器静默跳过该属性，不报错，组件其余部分正常渲染

#### Scenario: 方法参数类型不匹配

- **WHEN** 模板写 `<button loading="yes" />`，`Loading` 方法参数为 bool 但属性值为 string
- **THEN** 渲染器 MUST 跳过该属性（类型不匹配），不 panic

#### Scenario: 方法缓存按 Element 类型复用

- **WHEN** 同一帧内多个 button 组件均触发未知属性兜底
- **THEN** 方法查找缓存 MUST 复用（按 `reflect.Type` 键），不重复扫描方法列表

### Requirement: 加载期校验降级为警告

对 Spec 组件未声明的属性，加载期校验 SHALL 从报错降级为警告（warning），允许模板通过加载。`mygo-dsl check` 命令 SHALL 输出警告信息提示属性未声明。

#### Scenario: 未声明属性通过加载

- **WHEN** 模板写 `<button loading />`，Spec 未声明 `loading` 属性
- **THEN** `dsl.Load` 成功返回 Document，不报错；日志输出 warning "组件 button 属性 loading 未声明，将尝试反射兜底"

#### Scenario: check 命令输出警告

- **WHEN** 执行 `mygo-dsl check ui/settings.mgv`，模板含未声明属性
- **THEN** 命令输出包含 warning 信息，退出码为 0（警告不阻断）

### Requirement: 渲染性能基准验证

系统 SHALL 提供基准测试对比缓存前后的宿主组件渲染性能。缓存后渲染期 MUST NOT 包含 `FieldByName` / `MethodByName` 调用。

#### Scenario: 基准测试验证提升

- **WHEN** 运行 `go test -bench=BenchmarkCustomComponentRender ./internal/render/`
- **THEN** 缓存版本的 ns/op MUST 低于无缓存版本（目标：属性赋值路径提升 ≥30%）

#### Scenario: 渲染期无字符串查找

- **WHEN** 对缓存版本执行渲染路径代码审查或 profiling
- **THEN** 热路径中 MUST NOT 出现 `reflect.Value.FieldByName` 或 `reflect.Value.MethodByName` 调用