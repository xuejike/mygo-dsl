# mygo-dsl 完整示例

这个示例展示了 mygo-dsl 的所有组件和功能。

## 运行示例

```bash
cd examples/showcase
go run .
```

## 包含的组件

### 布局组件
- `column` - 纵向容器
- `row` - 横向容器
- `scroll` - 滚动容器
- `grid` - 网格布局
- `split` - 分割布局
- `divider` - 分隔线
- `spacer` - 弹性间距
- `toolbar` - 工具栏

### 内容组件
- `text` - 文本
- `icon` - 图标
- `badge` - 徽章
- `progress-bar` - 进度条

### 交互组件
- `button` - 按钮（primary/outline/secondary/ghost）
- `split-button` - 分割按钮
- `primary-split-button` - 主要分割按钮
- `menu-button` - 菜单按钮
- `button-group` - 按钮组

### 表单组件
- `text-input` - 文本输入
- `number-input` - 数字输入
- `slider` - 滑块
- `checkbox` - 复选框
- `checkbox-state` - 三态复选框
- `radio` - 单选框
- `switch` - 开关
- `select` - 下拉选择
- `segmented` - 分段选择
- `combobox` - 组合框（可搜索）

### 数据展示
- `list` - 列表
- `table-view` - 表格
- `tree` - 树形视图
- `outline` - 大纲
- `accordion` - 手风琴
- `collapsible` - 可折叠区域

### 导航组件
- `breadcrumbs` - 面包屑
- `tabs` / `tab` - 标签页

### 浮层组件
- `popover` - 弹出框
- `modal` - 模态弹窗
- `alert-dialog` - 确认对话框

### 其他
- `shortcuts` / `shortcut` - 快捷键

## 展示的功能

### 指令
- `v-model` - 双向绑定
- `v-if` / `v-else-if` / `v-else` - 条件渲染
- `v-for` - 列表循环

### 事件
- `@click` - 点击事件
- `@submit` - 提交事件
- `@close` - 关闭事件
- `@change` - 变化事件

### 表达式
- 算术运算：`+`, `-`, `*`, `/`
- 比较运算：`>`, `<`, `>=`, `<=`, `==`, `!=`
- 逻辑运算：`&&`, `||`, `!`
- 三元运算：`condition ? trueValue : falseValue`
- 函数调用：`formatPrice(price)`, `len(items)`

### 动态属性
- `:prop` - 动态绑定属性
- `:class` - 动态类名
- `:style` - 动态样式

### 主题
- 内置 onevra 主题
- 颜色引用
- 间距系统

## ViewModel 结构

示例中的 ViewModel 展示了：
- 基础类型绑定（string, int, float64, bool）
- 列表数据绑定（[]string, []int, []struct）
- 树形数据绑定
- 动作方法（无返回值）
- 函数方法（有返回值）
- 变更回调（OnXxxChanged）

## 代码结构

```
examples/showcase/
├── main.go              # 入口文件，创建窗口和绑定 ViewModel
├── views/
│   └── showcase.mgv     # 模板文件，展示所有组件
└── README.md            # 说明文档
```
