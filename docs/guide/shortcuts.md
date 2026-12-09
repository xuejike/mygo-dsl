# 快捷键

在 `.mgv` 顶层用 `<shortcuts>` 块声明键盘快捷键，渲染每帧按声明顺序注册生效。

## 基本语法

```vue
<shortcuts>
  <shortcut mod="Cmd" key="S" global @press="save" />
  <shortcut mod="Cmd+Shift" key="P" @press="openPalette" />
  <shortcut key="Escape" :when="hasSelection" @press="clearSelection" />
  <shortcut key="F5" @press="refresh" />
</shortcuts>
```

| 属性 | 必填 | 说明 |
| --- | --- | --- |
| `key` | ✅ | 键名，见下表 |
| `@press` | ✅ | 触发的动作调用，可带参数：`@press="remove(i)"` |
| `mod` | | 修饰键，`+` 组合，如 `Cmd+Shift` |
| `global` | | 无值属性。窗口级快捷键（无需焦点）；缺省为焦点级 |
| `:when` | | 条件表达式，为假时本帧跳过注册 |

## 修饰键

| 写法 | 平台含义 |
| --- | --- |
| `Cmd` / `Command` | macOS ⌘ |
| `Ctrl` / `Control` | Ctrl |
| `Alt` / `Option` | Alt / macOS ⌥ |
| `Shift` | Shift |
| `Super` / `Win` / `Meta` | Windows 键 / Super |

## 键名

- 字母 `A`–`Z`（大小写均可）、数字 `0`–`9`
- 功能键 `F1`–`F12`
- 命名键：`Enter`/`Return`、`Escape`/`Esc`、`Delete`/`Del`、`Backspace`、`Tab`、`Space`、`Up`、`Down`、`Left`、`Right`、`Home`、`End`、`PageUp`、`PageDown`、`Insert`

## 条件快捷键

`:when` 每帧求值，适合「有选中项才允许删除」这类场景：

```vue
<shortcut key="Delete" :when="selectedIdx >= 0" @press="removeSelected" />
```

## 动作解析

`@press` 的动作与组件事件一致：先查 ViewModel 动作，再查 Host 动作（需 `WithHost`）。参数在触发时求值。

::: tip
`global` 快捷键注册到窗口（`OnWindowShortcut`），不依赖焦点；非 global 注册为 `OnShortcut`，遵循 mygo 的焦点分发规则。
:::
