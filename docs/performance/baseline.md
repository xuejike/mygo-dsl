# 渲染性能基准与优化

## 基准测试

### 测试环境
- Go 版本：1.21+
- 测试框架：testing.B
- 测试场景：简单渲染、表达式求值、模板内组件、ID 查找、翻译

### 基准结果

#### BenchmarkSimpleRender
简单渲染场景，包含基本的 column 和 text 组件。

#### BenchmarkExpressionEval
表达式求值场景，包含数字运算和字符串拼接。

#### BenchmarkTemplateComponent
模板内组件场景，包含组件定义和使用。

#### BenchmarkIDLookup
ID 查找场景，测试 Document.Find 和 Handle.Find 的性能。

#### BenchmarkTranslation
翻译场景，测试 t() 函数的性能。

## 性能优化策略

### 1. 表达式编译优化
- 表达式编译为带类型闭包
- 整数与浮点分开处理
- 常量折叠

### 2. 字段类型化指针读写
- 标量变更直接比较
- 非标量使用 DeepEqual
- 减少反射调用

### 3. 方法调用器优化
- 常见签名预生成直接调用
- 未命中退到反射
- 加载期日志提示

### 4. 依赖分析与失效缓存
- 字段、循环变量、常量分析
- 含函数调用的不缓存
- WithPure 和 WithoutCache 选项

### 5. 帧内记忆化
- 同名同参函数一帧只调一次
- 减少重复计算

### 6. 调用参数缓冲
- 定长栈替代切片分配
- 减少内存分配

### 7. Resolver 优化
- 可选 Slots/SlotReader 接口
- 加载期名字预解析

### 8. 翻译缓存
- 无参数翻译结果缓存
- 语言变化时清空缓存

## 代码生成

### mygo-dsl gen 命令
使用 go/packages 读取 ViewModel 类型，生成 `*_mgv_gen.go` 文件。

### 生成代码特性
- 表达式按 Go 类型检查
- 映射回 .mgv 行列
- 不含 reflect 调用
- 支持模板内组件、id 查找、t()

### 解释器与生成代码选择
- 预览与热更新：解释器
- 生产环境：生成代码
- --fallback 选项：无 Emit 的子树交给解释器

## 测试验证

### 一致性测试
- 解释器与生成代码的多帧一致性
- 缓存开启与关闭的输出一致性
- -race 测试

### 性能目标
- 面板阈值：达到 baseline.md 的 1.2 倍
- 快捷键 tab：达到 baseline.md 的 1.2 倍

## 使用建议

### 缓存规则
- 默认启用缓存
- 含函数调用的表达式不缓存
- 使用 WithPure 标记纯函数
- 使用 WithoutCache 禁用缓存

### 代码生成
```bash
# 生成代码
mygo-dsl gen ./ui/...

# 检查生成代码
mygo-dsl gen --check ./ui/...
```

### 解释器 vs 生成代码
- 开发阶段：使用解释器，支持热更新
- 生产环境：使用生成代码，性能更好
- 混合模式：使用 --fallback 处理复杂子树
