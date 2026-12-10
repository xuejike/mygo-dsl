# mygo-dsl 示例集合

这个目录包含了 mygo-dsl 的各种使用示例。

## 示例列表

### 1. showcase - 完整组件展示

展示所有组件和功能的完整示例。

```bash
cd showcase
go run .
```

**包含内容：**
- 所有布局组件（column, row, grid, split, scroll 等）
- 所有交互组件（button, input, select, switch 等）
- 所有数据展示组件（list, table, tree 等）
- 所有浮层组件（modal, dialog, popover 等）
- 所有指令（v-model, v-if, v-for 等）
- 表达式和函数调用
- 事件处理
- 快捷键

### 2. settings - 设置页面

简单的设置页面示例。

```bash
cd settings
go run .
```

**包含内容：**
- 基础表单组件
- 开关和选择器
- 保存和取消操作

### 3. todo - 待办事项

经典的待办事项应用。

```bash
cd todo
go run .
```

**包含内容：**
- 列表渲染（v-for）
- 条件渲染（v-if）
- 双向绑定（v-model）
- 事件处理
- 动态样式

## 运行要求

- Go 1.27+
- mygo 框架
- Windows/macOS/Linux（需要 GUI 支持）

## 学习路径

1. 先运行 `settings` 示例，了解基础用法
2. 运行 `todo` 示例，学习指令和事件
3. 运行 `showcase` 示例，查看所有组件

## 文档

完整文档请访问：https://xuejike.github.io/mygo-dsl/
