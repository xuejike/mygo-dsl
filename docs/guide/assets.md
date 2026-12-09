# 静态资源

`icon` 与 `image` 组件通过 `src` 引用静态资源。资源路径在 `Load` 阶段解析并校验存在性。

## 路径规则

```vue
<icon src="./icons/search.svg" size="16" />
<image src="../assets/cover.png" width="120" />
```

- **只允许相对路径**，且必须以 `./` 或 `../` 开头；
- 相对于**引用它的 `.mgv` 文件**所在目录解析；
- 不允许绝对路径、协议 URL（`https://` 等）；
- 不允许越出 `Load` 传入的 `fs.FS` 根目录（`../` 解析后越界会报错）；
- 支持的扩展名：`.svg`、`.png`、`.jpg`、`.jpeg`；
- 文件必须存在，否则 `Load` 报错。

## 与 fs.FS 配合

`Load` 的第一个参数是 `fs.FS`，资源与模板一起从该文件系统读取，天然支持 `embed`：

```go
//go:embed ui
var uiFS embed.FS

doc, err := dsl.Load(uiFS, []string{"ui/settings.mgv"}, ...)
```

目录结构示例：

```
ui/
├── settings.mgv        <!-- src="./icons/search.svg" -->
├── icons/
│   └── search.svg
└── assets/
    └── cover.png
```

## 命名图标

除文件路径外，`icon` 还可通过 `name` 属性使用宿主注册的图标：

```go
host := dsl.NewHost()
host.Icon("search", searchSVG) // *ui.SVG
```

```vue
<icon name="search" size="16" color="text-muted" />
```

注意：`src` 只接受相对文件路径；命名图标用 `name` 属性（渲染期解析）。

详见 [Host 宿主注册表](/guide/host)。

## 缓存与热重载

- SVG 内容按路径缓存，重复引用不重复解码；
- 预览器监听 `.svg` / `.png` / `.jpg` / `.jpeg` 变化，保存即重新加载。
