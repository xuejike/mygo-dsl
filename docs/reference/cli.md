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
mygo-dsl check <file.mgv...>    # 校验模板
mygo-dsl components             # 列出已注册组件
```

### check

以宽松模式逐个调用 `dsl.Load` 校验：跳过 ViewModel 绑定检查，保留语法、组件、属性类型、表达式与资源校验。任一文件失败时退出码为 1。

```bash
mygo-dsl check ui/settings.mgv ui/about.mgv
# ui/settings.mgv: 校验通过
```

::: warning 自定义组件的限制
独立 CLI 进程只认识内置组件。宿主项目通过 `dsl.Register` 注册的自定义组件不在其中，含自定义组件的模板请在**宿主项目内**校验（例如写一个调用 `dsl.Load` 的测试，注册组件后再加载）。
:::

### components

按标签升序打印已注册组件及其属性类型、事件：

```bash
mygo-dsl components
# button (容器)
#   grow: float
#   label: string
#   variant: string
#   @click
# ...
```
