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
| `--size WxH` | 窗口尺寸，默认 `680x480`；截图模式下为内容区尺寸 | ✅ |
| `--view <name>` | 初始视图名（模板 `name`） | ✅ |
| `--theme <light\|dark>` | 基础主题（模板自身 `theme` 优先） | ✅ |
| `--mock <file>` | 示例值文件（JSON 对象：变量名 → 值） | ✅ |
| `--capture <path>` | 渲染稳定后截图落盘 PNG（逻辑像素） | ✅ |
| `--exit` | 截图完成后退出 | ✅ |
| `--settle <ms>` | 截图前等待渲染稳定毫秒数，默认 500 | ✅ |
| `--repeat <n>` | 列表 mock 行数（默认 3） | ✅ |
| `--components` | 列出已注册组件 | ✅ |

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
mygo-dsl inspect <file.mgv...>  # 导出模板树 JSON（静态分析用）
```

### check

以宽松模式逐个调用 `dsl.Load` 校验：跳过 ViewModel 绑定检查，保留语法、组件、属性类型、表达式与资源校验。任一文件失败时退出码为 1。

```bash
mygo-dsl check ui/settings.mgv ui/about.mgv
# ui/settings.mgv: 校验通过
```

选项：

| 选项 | 说明 |
|---|---|
| `--schema <file.json>` | 按 JSON 里的 `vars`、`actions` 校验模板引用的变量、函数与动作 |
| `--strict-props` | 把"组件未声明的属性"（含拼写错误）从警告升级为错误，推荐在 CI 中使用 |
| `--lenient`、`--strict-ns` | 已废弃，无效果（保留以兼容旧脚本） |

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

### inspect

只做语法解析（不校验 ViewModel/组件注册，无需渲染环境），导出模板树 JSON 供静态分析工具消费。视图按名称字典序排列，输出确定。

```bash
mygo-dsl inspect [--out file.json] <file.mgv...>
# 不指定 --out 时输出到 stdout
```

JSON schema（`version = 1`）与字段说明见 [inspect：模板树只读导出](/guide/inspect)。
Go 侧对应 `dsl.Inspect(fsys, files)`，版本常量 `dsl.InspectSchemaVersion`。
