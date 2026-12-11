# 主题与颜色

## 应用主题

`<template>` 声明 `theme` 属性后，渲染该视图时应用指定主题：

```vue
<template name="settings" theme="default">
  ...
</template>
```

主题提供统一的配色、圆角、间距与字号 token，随深色/浅色模式切换。

::: tip 主题来源
核心库不内置第三方主题。主题需要扩展库注册（如 onevra 主题扩展）。
未注册的主题名会导致 Load 期报错。
:::

## 颜色写法

颜色类属性（`color`、`background`、`border` 等）接受三种静态写法：

```vue
<text color="#3b82f6">十六进制 #rrggbb</text>
<text color="#38f">十六进制 #rgb</text>
<column background="transparent">透明</column>
<text color="text-muted">主题色名（kebab-case 或 camelCase 均可）</text>
```

动态写法则使用 `theme` 表达式：

```vue
<text :color="theme.accent.alpha(0.85)">半透明强调色</text>
<column :background="dark ? theme.surface : '#ffffff'">条件背景</column>
```

## 主题色名

| 色名 | 用途 |
| --- | --- |
| `background` | 窗口背景 |
| `surface` / `surface-hover` / `surface-pressed` | 卡片/控件表面及交互态 |
| `border` | 边框 |
| `text` / `text-muted` | 主文本 / 次要文本 |
| `accent` / `accent-hover` / `accent-pressed` / `accent-text` | 强调色及交互态、强调色上的文字 |
| `inactive-accent` | 失焦时的强调色 |
| `danger` / `warning` / `success` | 语义色 |
| `selection` / `focus` | 选区 / 焦点环 |
| `inverse` / `inverse-text` | 反色背景 / 反色文字 |
| `scrollbar` | 滚动条 |

## theme 表达式变量

表达式中内置 `theme` 变量，暴露当前主题：

```js
theme.dark              // bool：是否深色模式
theme.accent            // 颜色 token
theme.accent.alpha(0.5) // 调整透明度
theme.space(2)          // 2 个间距单位
theme.radius            // 圆角基准值
theme.spacing           // 间距基准值
theme.fontSize          // 字号基准值
theme.font              // 字体
```

颜色成员与上表一一对应（camelCase）：`theme.textMuted`、`theme.surfaceHover` 等。

典型用法：

```vue
<column :gap="theme.space(2)" :radius="theme.radius" background="surface">
  <text :color="theme.textMuted">次要说明</text>
</column>
```

::: tip
建议所有视图都声明 `theme` 属性，确保配色、间距、圆角等 token 与组件库风格一致，并随深色/浅色模式正确切换。
:::
