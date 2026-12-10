## Why

mygo UI 库升级新增属性/事件时，mygo-dsl 必须手动更新 `internal/mygoui/components.go` 中的 `ext.Spec` 才能支持，否则模板中写新属性会被加载期校验拒绝。同时宿主自定义组件的渲染路径每帧执行 `reflect.FieldByName` + `reflect.Set`，在高频渲染场景（列表、动画）下存在性能瓶颈。需要一套"编译期代码生成 + 反射兜底 + 反射缓存"机制，让组件升级自动适配且渲染性能可控。

## What Changes

- 新增 `cmd/mygo-dsl-gen` 代码生成器：扫描 mygo `ui` 包的公开 API（构造函数、链式属性方法、On* 事件方法），自动生成/增量补全 `ext.Spec` 声明代码
- 生成器复用现有 `reconcile_test.go` 的对账逻辑，将"检测未映射构造函数"升级为"自动生成映射代码"
- 新增反射元数据缓存层：宿主组件注册期一次性构建字段索引（属性名→字段偏移、事件名→字段偏移、类型转换规则），渲染期直接按索引赋值，消除每帧 `FieldByName` 查找
- 反射兜底扩展：Spec 组件遇到未声明的属性/事件时，若底层 ui.Element 支持对应方法，通过缓存的反射元数据自动透传（而非报错）
- 生成代码与手写 Spec 共存：手写 Spec 优先（保留复杂渲染逻辑），生成器仅补全缺失组件/属性，不覆盖手写内容
- 新增 `go:generate` 指令与 CI 对账检查，确保 mygo 升级后生成代码可一键更新

## Capabilities

### New Capabilities

- `spec-codegen`: 编译期代码生成——扫描 mygo ui API，按约定（链式方法=属性、On*=事件）自动推导并生成 ext.Spec 声明，支持增量补全与手写优先
- `reflect-fallback-cache`: 反射兜底与缓存——注册期构建组件元数据缓存（字段索引、类型规则），渲染期零查找赋值；Spec 未覆盖的属性/事件自动反射透传

### Modified Capabilities

（无现有 spec 需要修改）

## Impact

- **新增代码**：`cmd/mygo-dsl-gen/`（生成器）、`internal/reflectmeta/`（元数据缓存）
- **修改代码**：`internal/render/render.go`（renderCustomComponent 改用缓存索引；renderSpec 增加兜底路径）、`dsl/host.go`（TryRegister 构建缓存）、`internal/mygoui/`（生成代码与手写 Spec 合并）
- **依赖**：仅标准库 `go/ast`、`go/parser`、`reflect`，无新外部依赖
- **API 兼容**：公开 API（dsl.Register / dsl.Load / ext.Define）不变，纯内部优化与工具链新增
- **性能目标**：宿主组件渲染期反射调用从 O(属性数×FieldByName) 降为 O(属性数×索引赋值)；基准测试验证提升