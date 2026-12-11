# Host 宿主注册表

`Host` 承载**不属于某个 ViewModel** 的全局能力：翻译、主题、图标、全局变量/动作/函数。通过 `dsl.WithHost(h)` 传入。

```go
host := dsl.NewHost()
host.Translate(i18n.T)
host.RegisterBuiltinFunctions()
host.Icon("search", searchSVG)

doc, err := dsl.Load(fsys, files,
    dsl.WithHost(host),
    dsl.WithViewModel("settings", &SettingsVM{}),
)
```

表达式解析顺序：**ViewModel 优先，Host 兜底**（变量、函数、动作均如此）。

## 线程安全

`Host` 内部使用 `RWMutex` 保护所有注册表，支持**渲染期懒注册**。你可以在后台 goroutine 中注册图标、位图等资源，渲染器会安全地读取：

```go
// 后台加载图标
go func() {
    svg := loadIconFromNetwork()
    host.Icon("network-icon", svg)  // 线程安全
    w.Invalidate()                   // 请求重绘
}()
```

## 翻译：Translate

```go
host.Translate(func(key string, args ...any) string {
    return i18n.T(key, args...)
})
```

注册后模板中可用 `t()` 函数：

```vue
<text>{{ t('settings.title') }}</text>
<text>{{ t('items.count', len(items)) }}</text>
```

整数参数自动从 `float64` 转为 `int`，方便 `%d` 格式化。

## 内置函数：RegisterBuiltinFunctions

```go
host.RegisterBuiltinFunctions()
```

| 函数 | 说明 |
| --- | --- |
| `range(n)` | 生成 `[0, 1, ..., n-1]`，常用于 `v-for` |
| `len(x)` | 切片/数组/映射/字符串长度 |

::: tip P0-4 修复
`range` / `len` / `t` / `icon` 现在是**内置函数**，无需 Host 注册即可使用。
`RegisterBuiltinFunctions()` 仍可用于显式注册（兼容旧代码）。
:::

## 图标与图片

```go
host.Icon("search", searchSVG)      // *ui.SVG
host.Image("avatar", avatarBitmapFn) // *ui.Bitmap、func() *ui.Bitmap 或 func(int) *ui.Bitmap
```

```vue
<icon name="search" size="16" />
<image :handle="iconHandle(i)" width="28" height="28" />
<avatar name="用户" handle="avatar" size="28" />
```

`handle` 位图在渲染期**实时查找**宿主注册表，支持懒注册（如按需提取应用图标，
加载完成后注册并请求重绘即可）。静态 `handle="..."` 须用 `dsl.WithImageHandles(...)`
声明；动态 `:handle="..."` 不做加载期校验。

## 全局变量 / 动作 / 函数

```go
host.Bind("appVersion", &version)              // 变量：表达式中可用 appVersion
host.Action("quit", func(args []any) error {   // 动作：@press="quit"
    return requestQuit() // 宿主自己的退出逻辑
})
host.Func("formatSize", func(args []any) (any, error) { // 函数：{{ formatSize(n) }}
    return humanize.Bytes(uint64(args[0].(float64))), nil
})
```

重复注册同名项返回 error。

## 特殊动作 toggle

提供 Host 后，事件可直接翻转布尔字段：

```vue
<button @click="toggle('autoStart')">切换自启</button>
```

目标字段不存在或不是 `bool` 时报错。

## 主题注册

```go
host.Theme("dark", func(c *ui.Context) { /* 应用深色主题 */ })
```

::: tip 当前状态
主题注册接口已实现，模板 `theme` 属性通过 `theme` 变量访问当前主题 token。
主题需要扩展库注册（核心库不内置第三方主题）。
:::

## 依赖注入：WithProvide

`WithProvide` 提供宿主依赖对象，注入到**自定义组件**的接口/指针字段：

```go
doc, err := dsl.Load(fsys, files,
    dsl.WithProvide(db, logger),
)
```

详见 [自定义组件](/guide/custom-components)。

## 其他 Load 选项

| 选项 | 作用 |
| --- | --- |
| `WithLenient()` | 宽松模式：未绑定视图用 mock 值占位 |
| `WithoutGlobals()` | 忽略全局注册的自定义组件（测试隔离） |
