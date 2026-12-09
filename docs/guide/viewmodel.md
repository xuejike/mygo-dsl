# ViewModel 绑定

ViewModel 是一个普通 Go 结构体指针：**字段即状态，方法即逻辑**。通过 `dsl.WithViewModel(视图名, 指针)` 绑定到视图。

```go
doc, err := dsl.Load(fsys, files,
    dsl.WithViewModel("settings", &SettingsVM{}),
    dsl.WithViewModel("about", &AboutVM{}),
)
```

## 字段 → 变量

导出字段自动成为模板中可用的变量，名字为**首字母小写**的字段名：

| Go 字段 | 模板名 |
| --- | --- |
| `Query` | `query` |
| `AutoStart` | `autoStart` |
| `URL` | `url` |
| `HTTPServer` | `httpServer` |

连续大写前缀整体小写（`URL` → `url`），混合时保留最后一个大写字母开头（`HTTPServer` → `httpServer`）。

### mgv tag

```go
type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`          // 显式命名
    PageSize  int    `mgv:"page-size"`          // 任意名字
    Token     string `mgv:"-"`                  // 忽略，不暴露给模板
    Version   string `mgv:"version,readonly"`   // 只读：可读不可写回
    internal  int                               // 非导出字段自动忽略
}
```

| tag | 作用 |
| --- | --- |
| `mgv:"name"` | 重命名 |
| `mgv:"-"` | 完全忽略 |
| `mgv:",readonly"` | 只读，`v-model` 写回时报错 |

字段名冲突（两个字段映射到同一名字）在 `Load` 阶段报错。

## 方法 → 动作 / 函数

导出方法按**首字母小写**命名，按返回值分类：

| 签名 | 分类 | 用途 |
| --- | --- | --- |
| `func (vm *T) Save()` | 动作 | `@click="save"`、`@press="save"` |
| `func (vm *T) Remove(i int) error` | 动作 | 返回的 error 会记录日志 |
| `func (vm *T) FileName(i int) string` | 函数 | <code v-pre>{{ fileName(i) }}</code>、`:count="len(files)"` |

```go
func (vm *FilesVM) Open()                  { /* 动作 */ }
func (vm *FilesVM) Remove(i int) error     { /* 动作，可返回错误 */ }
func (vm *FilesVM) FileName(i int) string  { return vm.Files[i] } // 函数
```

- 动作也可以当函数调用；函数解析时先查函数再查动作。
- 表达式算术产生 `float64`，调用时按方法参数类型自动收窄（`int`、`int64`、`float32` 等）。
- 最后一个返回值为 `error` 且非 nil 时，作为调用错误处理。

## v-model 写回

`v-model` 把组件值直接写回字段（通过反射取地址）：

| 组件 | 字段类型 |
| --- | --- |
| `switch` | `bool` |
| `tabs` | `int` |
| `text-input` | `string` |
| `number-input` | `float64` |

`list` 的 `state` / `selected` 等属性同样按名字取字段地址（`ui.ListState`、`int`）。

## 变更回调

`doc.Render` 每帧结束后对比字段快照，变化的字段自动调用对应回调方法：

```
字段 query 变化 → 调用 OnQueryChanged()
```

```go
func (vm *SettingsVM) OnQueryChanged() {
    vm.Results = search(vm.Query) // 联动更新其他字段
}
```

- 回调名规则：`On` + 模板字段名首字母大写 + `Changed`；
- 回调本身是无参动作，不存在时静默跳过；
- 比较对标量走快路径，切片等复合类型用 `reflect.DeepEqual`。

## 特殊字段类型

| 类型 | 用途 |
| --- | --- |
| `ui.ListState` | `list` 组件的滚动/选中状态 |
| `ui.Handle` | `text-input` 的 `bind` 属性，焦点控制 |
| `func(int) any` | `list` 的 `key` 属性 |
| `func(int) string` | `list` 的 `label` 属性 |

## 绑定检查

- 非宽松模式下，只要绑定了任意 ViewModel，**所有视图**都必须有绑定，否则 `Load` 报错；
- `WithLenient()` 宽松模式：未绑定视图用 mock resolver，变量显示为 `⟨name⟩` 占位（预览器默认使用）；
- 完全不提供 ViewModel 时，默认使用 mock resolver。
