# Go API

公开 API 全部在 `github.com/xuejike/mygo-dsl/dsl` 包。

## 加载与渲染

### Load

```go
func Load(fsys fs.FS, files []string, opts ...LoadOption) (*Document, error)
```

解析并校验 `files`（相对 `fsys` 的路径），返回可渲染文档。任一阶段出错即返回聚合错误（`多个错误:` 列表），不产出部分结果。

```go
doc, err := dsl.Load(os.DirFS("ui"), []string{"settings.mgv", "about.mgv"},
    dsl.WithViewModel("settings", &SettingsVM{}),
    dsl.WithHost(host),
)
```

### Document.Render

```go
func (d *Document) Render(c *ui.Context, view string)
```

渲染指定视图到当前帧（在 `ui.View` 回调中每帧调用）。渲染后自动对比 ViewModel 字段快照并触发 `On<字段>Changed` 回调。视图名不存在时静默返回。

## LoadOption

| 选项 | 说明 |
| --- | --- |
| `WithViewModel(view string, ptr any)` | 绑定结构体指针到视图，可多次调用 |
| `WithHost(h *Host)` | 设置宿主注册表 |
| `WithProvide(objs ...any)` | 自定义组件依赖注入对象 |
| `WithLenient()` | 宽松模式：未绑定视图用 mock resolver |
| `WithoutGlobals()` | 本次 Load 忽略全局注册的自定义组件 |

## 自定义组件注册

```go
func Register(prototype any, opts ...RegisterOption)      // 出错 panic
func TryRegister(prototype any, opts ...RegisterOption) error
func As(name string) RegisterOption                       // 指定标签名
```

```go
dsl.Register(&Badge{})             // 标签 badge
dsl.Register(&Badge{}, dsl.As("tag"))
```

原型结构体约定见 [自定义组件](/guide/custom-components)。

## Host

```go
func NewHost() *Host
```

| 方法 | 说明 |
| --- | --- |
| `Translate(fn func(key string, args ...any) string)` | 注册翻译函数，模板中为 `t()` |
| `RegisterBuiltinFunctions()` | 注册 `range(n)` / `len(x)` |
| `Theme(name string, fn func(*ui.Context))` | 注册主题应用函数 |
| `Icon(name string, svg any)` | 注册命名图标（`*ui.SVG`） |
| `Image(name string, fn any)` | 注册命名位图源 |
| `Bind(name string, ptr any) error` | 注册全局变量 |
| `Action(name string, fn func(args []any) error) error` | 注册全局动作 |
| `Func(name string, fn func(args []any) (any, error)) error` | 注册全局函数 |

重复注册返回 error。表达式解析顺序：ViewModel 优先，Host 兜底。

## 类型

### ComponentInfo / PropInfo

```go
type ComponentInfo struct {
    Tag         string
    Props       []PropInfo
    Events      []string
    IsContainer bool
}
```

`ListComponents()` 按标签升序列出已注册的全部组件（含属性类型与事件），供 `mygo-dsl components` 命令使用。

## 内部包

`internal/*` 不对外承诺兼容性：

| 包 | 职责 |
| --- | --- |
| `internal/parser` | `.mgv` 解析，`Parse(filename, src)` 返回模板/快捷键/错误 |
| `internal/expr` | 表达式编译求值，`Compile(src)` / `Expr.Eval(ctx)` |
| `internal/schema` | 组件属性表与静态值转换 |
| `internal/viewmodel` | 反射绑定、快照与变更回调 |
| `internal/render` | 渲染翻译、主题访问器、快捷键 |
| `internal/assets` | 资源路径解析与缓存 |
| `internal/preview` | 预览窗口，`Run(opts...)` |
