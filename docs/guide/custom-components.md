# 自定义组件

内置组件不够用时，用 Go 结构体定义自己的组件，`dsl.Register` 全局注册后即可在模板中使用。

## 定义组件

组件是一个结构体原型：**导出字段 = 属性，`On<事件>` 函数字段 = 事件出口，`Render` 方法 = 渲染逻辑**。

```go
// Badge 组件：一个带颜色的小标签
type Badge struct {
    Text  string   // 属性 text
    Color ui.Color // 属性 color（支持主题色表达式）
    Size  float32  // 属性 size

    OnTap func() // 事件出口：@tap="..." 时由渲染器注入
}

// Render 每帧调用，用 mygo ui 绘制
func (b *Badge) Render(c *ui.Context) {
    el := ui.Text(c, b.Text).FontSize(b.Size).TextColor(b.Color)
    if b.OnTap != nil {
        el.OnClick(b.OnTap)
    }
}
```

## 注册

```go
func init() {
    dsl.Register(&Badge{})            // 标签名自动推导：badge
    dsl.Register(&Badge{}, dsl.As("tag")) // 或指定别名
}
```

- 标签名由类型名转 kebab-case：`Thumbnail` → `thumbnail`、`ClipId` → `clip-id`；
- `Register` 出错 panic（适合 `init`）；`TryRegister` 返回 error；
- 重复注册同名组件报错；
- `WithoutGlobals()` 可让某次 `Load` 忽略全局注册（测试隔离）。

## 在模板中使用

```vue
<badge text="NEW" color="accent" size="11" @tap="openDetail" />
<badge :text="statusLabel" :color="ok ? theme.success : theme.danger" />
```

属性映射规则：

- 属性名 kebab-case / camelCase → PascalCase 字段名（`clip-id` / `clipId` → `ClipId`）；
- 静态值按 schema 类型转换后，再按字段类型收窄（`float64` → `float32` / `int` 等）；
- `ui.Color` 字段自动解包主题色表达式（`theme.accent.alpha(0.5)`）；
- 函数字段不参与属性映射。

事件映射规则：

- `@tap="openDetail"` → 查找 `OnTap func()` 字段，注入一个闭包，触发时执行模板动作；
- 事件字段必须是**无参无返回值**的 `func()`；
- 触发时恢复声明处的作用域（`v-for` 变量可用）。

::: tip 事件分发与线程契约
事件触发时，参数求值（包括 `v-for` 变量）在 **UI 线程**中完成。动作的执行线程取决于配置：

- **配置了 `WithWindow`**：动作在**主线程**执行（通过 `RunOnMain`），可直接修改 UI 状态。
- **未配置 `WithWindow`**：动作在**独立协程**中执行，避免阻塞 UI 主线程。

动作完成（无论成功或出错）后自动请求 UI 重绘，宿主无需手动调用 `Window.Invalidate()`。

**线程分工**：
- **UI 线程**：渲染、作用域恢复、参数求值、状态提交、重绘
- **动作协程**（仅未配置 `WithWindow` 时）：数据处理（网络、IO、计算等）

**状态修改规则**：
- 配置 `WithWindow` 时，动作可直接修改 ViewModel 字段
- 未配置 `WithWindow` 时，动作中修改 UI 可见状态须经 `Window.Update(func())` 或 `mygo.RunOnMain(func())` 回到主线程
- DSL 内置动作（如 `toggle`）在配置了 `WithWindow` 时自动通过主线程钩子提交
- **禁止**在 UI 线程同步等待动作结果（可能死锁）

```go
// 配置 WithWindow 时：动作在主线程执行
func (vm *VM) SaveData() {
    // 可直接修改 ViewModel
    vm.Result = "saved"
}

// 未配置 WithWindow 时：动作在协程中执行
func (vm *VM) SaveData() {
    result := slowNetworkCall()  // 耗时操作
    
    // 更新 UI 需要回到主线程
    window.Update(func() {
        vm.Result = result
    })
}
```

**接线主线程钩子**：生产环境推荐在加载时传入 `dsl.WithWindow(w)`：

```go
doc, err := dsl.Load(fsys, files,
    dsl.WithHost(host),
    dsl.WithViewModel("main", &vm),
    dsl.WithWindow(w),  // 自动接线 RunOnMain 与 Invalidate
)
```

测试或自定义宿主可使用函数式选项：`dsl.WithRunOnMain(fn)`、`dsl.WithRefresh(fn)`。
:::

## 依赖注入

组件可以声明接口/指针字段接收宿主依赖，由 `dsl.WithProvide` 注入：

```go
type FileList struct {
    DB     *sql.DB   // 依赖：指针字段
    Logger Logger    // 依赖：接口字段
    Count  int       // 属性：值字段不参与注入
}

func (f *FileList) Render(c *ui.Context) {
    // f.DB / f.Logger 已由 WithProvide 注入（未提供时保持零值，自行兜底）
}
```

```go
doc, err := dsl.Load(fsys, files, dsl.WithProvide(db, logger))
```

注入规则：只处理**可设置的 nil 接口/指针字段**，按类型可赋值匹配第一个提供的对象。

## 渲染机制

每次渲染该组件时：

1. 浅拷贝原型创建新实例（原型上的预设值成为默认值）；
2. 注入宿主依赖；
3. 写入模板属性与事件闭包；
4. 调用 `Render(c *ui.Context)`。

::: tip 原型即默认值
注册时传入的原型字段值就是组件默认值：

```go
dsl.Register(&Badge{Size: 12, Color: ui.RGB(128, 128, 128)})
```
:::

## 反射缓存机制

自定义组件的渲染路径使用反射元数据缓存优化性能：

**注册期**（一次性）：
- 扫描结构体字段，按 kebab-case 建立属性名→字段索引映射
- 识别 `On* func()` 字段建立事件索引
- 识别 nil 接口/指针字段建立依赖注入列表
- 查找 `Render` 方法索引
- 缓存按 `reflect.Type` 去重存储

**渲染期**（每帧）：
- 属性赋值：`instVal.Field(meta.FieldIndex).Set(...)` 直接按索引赋值，无 `FieldByName` 字符串查找
- 事件注入：使用缓存的 `FuncType` 执行 `reflect.MakeFunc`，按索引赋值
- 依赖注入：按缓存的 `Deps` 列表按索引赋值，无 `NumField` 遍历
- Render 调用：`instance.Method(meta.RenderIdx).Call(...)` 按索引调用，无 `MethodByName`

**性能特性**：
- 注册期构建缓存约 10-50μs/组件类型（取决于字段数量）
- 渲染期消除所有字符串查找，反射调用开销降低 30%+
- 缓存内存占用约 1KB/组件类型，组件数量有限（通常 <100），总开销可忽略

**自动支持新字段**：
- 结构体新增导出字段后，重新编译即可在模板中使用对应属性，无需修改 DSL 代码
- 新增 `On* func()` 字段后，重新编译即可在模板中绑定对应事件

## 子节点与具名子槽

容器组件（如 `split`、`menu-button`）支持具名子槽，子节点通过 `ext.Child` 结构体传递给组件：

```go
// ext.Child 结构体
type Child struct {
    Tag         string         // 子节点标签（如 "first"、"menu-item"）
    ID          string         // 子节点 id（模板 id="..." 或 :id="..."），未设置时为空
    Props       map[string]any // 已求值的属性
    Text        string         // 收集的文本内容（含插值）
    Render      func()         // 渲染该子节点的子树
    HasChildren bool           // 是否含元素子节点（文本不算）
}
```

**使用示例**：

```vue
<split>
  <first id="left-panel">
    <text>左侧内容</text>
  </first>
  <second id="right-panel">
    <text>右侧内容</text>
  </second>
</split>
```

**组件实现**：

```go
func splitRender(c *ui.Context, n *ext.Node) {
    children := n.SlotChildren("first")
    if len(children) > 0 {
        first := children[0]
        // 访问子节点 ID
        if first.ID != "" {
            // 使用 ID 进行特殊处理
        }
        // 判断是否有元素子节点（区分"自定义子树"与"仅属性/文本"）
        if first.HasChildren {
            first.Render() // 渲染子树
        }
    }
}
```

**字段说明**：
- `ID`：模板中通过 `id="..."` 或 `:id="..."` 设置的标识符，可用于组件内部特殊处理
- `HasChildren`：区分"仅包含属性/文本"与"包含元素子节点"两种用法，组件可用此字段决定是否调用 `Render()`
