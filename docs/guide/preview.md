# 独立预览器

`mygo-dsl-preview` 让你**不写一行 Go 代码**就能预览 `.mgv` 模板，适合界面设计、模板调试与快速迭代。

## 运行

```bash
# 仓库内直接运行
go run ./cmd/mygo-dsl-preview ./ui --size 680x480

# 或安装后使用
go install github.com/xuejike/mygo-dsl/cmd/mygo-dsl-preview@latest
mygo-dsl-preview ./ui
```

## 参数

| 参数 | 说明 |
| --- | --- |
| `<目录>` | 模板目录。缺省时优先 `./ui`，否则当前目录 |
| `--size WxH` | 窗口尺寸，默认 `680x480`。截图模式下为**内容区**尺寸（逻辑像素） |
| `--view <name>` | 初始视图名（模板 `name`）；缺省取字典序第一个视图 |
| `--theme <light\|dark>` | 基础主题，经 `Context.SetTheme` 应用；模板自身 `theme` 优先 |
| `--mock <file>` | 示例值文件（JSON 对象：变量名 → 值），注入 `MockResolver`；未提供的变量仍走占位 |
| `--capture <path>` | 渲染稳定后 `Window.CapturePage()` 截图落盘 PNG（逻辑像素，内容区精确等于 `--size`） |
| `--exit` | 截图完成后退出应用（配合 `--capture` 用于无头截图流水线） |
| `--settle <ms>` | 截图前等待渲染稳定的毫秒数，默认 500 |
| `--repeat <n>` | 列表 mock 行数（预留，暂未实现） |
| `--components` | 列出已注册组件 |

## 无头截图（UI 验证流水线）

```bash
mygo-dsl-preview ./ui --size 680x480 --theme dark --mock mock.json \
  --capture shot.png --exit
```

- 截图为**逻辑像素（DIP）**，不含窗口装饰；`--capture` 会用 `SetContentSize` 把内容区精确设为 `--size`，并关闭 auto-height 自适应，故输出尺寸即请求尺寸，无需 DPI 归一化。
- 需要交互式桌面（MyGo GUI），CI 用 `windows-latest`。
- 窗口在 `App.WhenReady` 内创建（mygo v0.11.1 约定）。

## 工作方式

1. **递归收集**目录下全部 `.mgv` 文件，一次 `Load`；
2. **宽松模式**加载：未绑定 ViewModel 的变量显示为 `⟨name⟩` 占位符，函数调用显示为 `⟨fn(...)⟩`，成员访问显示为 `⟨a.b⟩`；
3. **热重载**：监听 `.mgv` / `.svg` / `.png` / `.jpg` / `.jpeg` 文件变化，100ms 防抖后重新加载；
4. **错误展示**：加载失败时窗口顶部显示红色错误条（含行/列定位），并保留上一次成功的渲染结果。

## 典型工作流

```
编辑器改 .mgv ──保存──▶ 预览窗口自动重载 ──▶ 看效果
                          │
                     语法/校验错误 ──▶ 顶部红色错误条定位问题
```

::: tip
预览器使用 mock 值，`v-model` 写回与变更回调不会真正生效；交互逻辑请回到宿主程序验证。
:::
