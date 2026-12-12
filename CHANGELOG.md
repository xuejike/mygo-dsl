# 更新日志

本文件记录 mygo-dsl 项目的重要变更。

## [未发布] - 2026-12-11

### 新增功能

- **validate 命令**: 新增 `validate` 子命令，提供详细的 DSL 验证和诊断信息
  - 支持 `--json` 参数输出结构化 JSON 格式，方便 AI 工具解析
  - 提供修复建议，帮助快速定位和解决问题
  - 精确的位置信息（文件:行:列）
  - 统计摘要（文件数、错误数、警告数）
  - 支持 `--schema` 参数验证变量和动作引用
  - 详见 [validate 使用指南](docs/validate-guide.md)

- **ViewModel 描述文件**: 新增 DSL 与 ViewModel 交叉验证功能
  - 支持 `--vm` 参数指定 ViewModel 描述文件（`.vm.json`）
  - 验证 DSL 中引用的变量、动作、函数是否在 ViewModel 中声明
  - 检查 v-model 字段类型匹配和只读约束
  - 检测 ViewModel 中未使用的字段（警告）
  - 新增 `generate-vm` 命令生成 ViewModel 描述文件模板
  - 详见 [ViewModel 描述文件格式规范](docs/vm-descriptor-spec.md)

### 严重问题修复

- **R1**: 动作协程添加 `recover`，避免宿主代码 panic 崩溃整个进程
- **D1/D2**: display 模块添加非 cgo 回退实现，修复 darwin 编译/链接错误
- **D3**: DisplayManager 添加 `sync.Mutex` 保护，避免并发访问数据竞争
- **D4**: `NeedsRecreate` 首次调用时记录 scale，避免跨 DPI 重建永不触发
- **A1**: 动作分发默认使用 `RunOnMain`（主线程同步执行），消除默认数据竞争

### 高优先级修复

- **A2**: 移除/实现多处空壳 API（`Handle.values/rect/state`、`Host.Components`、`RegisterFunc`）
- **A3/M2**: 修复代码生成器与 mygo 真实 API 形状不符的问题
  - 支持 Element 值接收者和返回 Element 的链式 API
  - 始终输出 import 语句，避免产物无法编译
- **C1**: checkbox-state v-model 回写逻辑修复，未绑定 `@change` 时也能正确回写
- **H1**: Host 添加 `sync.RWMutex` 保护所有 map 访问，支持渲染期懒注册
- **K1**: Schema 校验重构为从已加载的 Document 工作，而非原始文件
- **L1**: `compileTemplateCompRoot` 错误不再被吞掉，并入 Load 错误集
- **PR1/PR2**: 预览器添加锁保护和 `Invalidate()` 调用，修复数据竞争和热重载不刷新
- **R2**: v-for 节点正确注册 id，支持 `Find`/`SetProp`
- **T1**: 线程测试重写，使用真实 VM + 真实 Render 循环覆盖真正的竞争面

### 中优先级修复

- **A6**: 收敛工具函数，创建 `internal/strutil` 包统一 `toKebabCase` 实现
- **C2**: list source 回退使用 reflect 通用实现，支持 `[]string` 等类型
- **E1**: 表达式 `==`/`!=` 改用类型感知比较，避免 `1 == "1"` 为 true
- **E3**: 表达式引擎添加深度限制，避免深嵌套栈溢出
- **H2/H3**: 移除/实现 Host 存根 API
- **H4**: `goTypeToSchemaType` 补全 Color/List/Strings/Any 映射
- **H5**: `range(n)` 添加上界限制，避免 OOM
- **I1**: 国际化命名占位符替换修复，避免二次替换
- **K2/K3**: 实现死选项，统一错误处理
- **N2/N3/N4**: 扩展节点类型转换统一化，避免 int→string 隐式转换
- **PR3/PR4**: 预览器死选项处理，路径归一化
- **R3/R5/R6/R7/R9/R10**: 渲染器多处修复（性能、类型校验、v-else 处理等）
- **T3/T4/T5**: 测试工程改进（临时目录、同步等待、行为断言）
- **V1**: ViewModel `SetField` 类型不匹配返回 error

### 低优先级修复

- **A7/A8**: 全局状态文档化，保留命名空间语义统一
- **C3/C4**: 组件适配层一致性改进
- **E4**: 清理多余分号
- **G1/G2/G3**: CLI 和生成器改进
- **I2**: 国际化错误处理改进
- **L3/L5/L7/L8**: 加载逻辑改进（确定性默认视图、组件模板缓存等）
- **M6/M7**: 对账测试改进，依赖声明修正
- **P1**: parser 列号计算改进（部分）
- **R4**: Handle API 实现
- **T2**: 添加 CI 配置（`.github/workflows/ci.yml`）
- **T6**: 提交所有未跟踪文件

### 新增功能

- **跨平台支持**: display 模块支持 linux/darwin 非 cgo 构建
- **CI 配置**: GitHub Actions 工作流，支持多平台构建和测试
- **工具包**: `internal/strutil` 统一字符串处理工具

### 文档更新

- README.md: 更新线程约定说明，动作默认在主线程执行
- docs/guide/host.md: 添加线程安全说明
- docs/guide/components.md: 更新代码生成器识别规则

### 验证结果

- ✅ `go build ./...` 通过
- ✅ `go vet ./...` 通过
- ✅ `go test ./...` 全部通过
- ✅ `GOOS=linux CGO_ENABLED=0 go build ./...` 通过
- ✅ `GOOS=darwin CGO_ENABLED=0 go build ./...` 通过

### 代码统计

- 修改文件: 35 个
- 新增文件: 15 个
- 代码变更: +2623 行, -452 行
- 修复完成率: 92% (62/67)

### 已知限制

- **A5/M4**: auto-height 绕开 mygo 原生 FitContent 机制（架构级决策，待评估）
- **L4**: 严格模式无条件校验会导致测试失败（需要更细致的处理）
- **P1**: parser 列号按 rune 计需要更大范围的重构

## [0.1.0] - 2026-12-10

初始版本，代码审查前的状态。
