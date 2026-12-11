# mygo-dsl 示例集合

统一入口，通过命令行参数选择运行不同示例。

## 运行示例

```bash
# 运行组件展示（默认）
go run .

# 运行设置页面
go run . -example=settings

# 运行待办事项
go run . -example=todo
```

## 包含的示例

### 🎨 组件展示 (showcase)

展示所有组件和功能的完整示例：
- 所有布局组件（column, row, grid, split, scroll 等）
- 所有交互组件（button, input, select, switch 等）
- 所有数据展示组件（list, table, tree 等）
- 所有浮层组件（modal, dialog, popover 等）
- 所有指令（v-model, v-if, v-for 等）
- 表达式和函数调用
- 事件处理

### ⚙️ 设置页面 (settings)

简单的设置页面示例：
- 基础表单组件
- 开关和选择器
- 保存和取消操作

### ✅ 待办事项 (todo)

经典的待办事项应用：
- 列表渲染（v-for）
- 条件渲染（v-if）
- 双向绑定（v-model）
- 事件处理
- 动态样式

## 代码结构

```
examples/
├── main.go              # 统一入口，通过 -example 参数选择示例
├── example_test.go      # 合并的测试文件
├── views/
│   ├── settings.mgv     # 设置页面模板
│   ├── showcase.mgv     # 组件展示模板
│   └── todo.mgv         # 待办事项模板
└── README.md            # 说明文档
```

## 运行要求

- Go 1.27+
- mygo 框架
- Windows/macOS/Linux（需要 GUI 支持）

## 文档

完整文档请访问：https://xuejike.github.io/mygo-dsl/
