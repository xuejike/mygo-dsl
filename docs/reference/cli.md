# CLI 命令

## mygo-dsl-preview（预览器）

```bash
go install github.com/xuejike/mygo-dsl/cmd/mygo-dsl-preview@latest
```

```
mygo-dsl-preview [选项] [目录]
```

| 参数 | 说明 | 状态 |
| --- | --- | --- |
| `<目录>` | 模板目录，缺省优先 `./ui`，否则当前目录 | ✅ |
| `--size WxH` | 窗口尺寸，默认 `680x480` | ✅ |
| `--view <name>` | 初始视图名（模板 `name`） | ✅ |
| `--theme <name>` | 主题选择 | 🚧 预留 |
| `--mock <file>` | 示例值文件 | 🚧 预留 |
| `--repeat <n>` | 列表 mock 行数 | 🚧 预留 |
| `--components` | 列出已注册组件 | 🚧 预留 |

示例：

```bash
mygo-dsl-preview ./ui --size 800x600 --view settings
```

详见 [独立预览器](/guide/preview)。

## mygo-dsl（校验工具）

```bash
go install github.com/xuejike/mygo-dsl/cmd/mygo-dsl@latest
```

```
mygo-dsl check <file.mgv...>    # 校验模板（🚧 规划中）
mygo-dsl components             # 列出已注册组件（🚧 规划中）
```

::: warning
`mygo-dsl` 的两个子命令目前是占位实现。需要真实校验时，请在 Go 代码中调用 `dsl.Load`（配合 `WithLenient()` 可免 ViewModel 校验模板）。
:::
