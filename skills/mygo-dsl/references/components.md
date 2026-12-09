# 内置组件完整属性表

来源：`internal/schema/schema.go`（Load 校验）与 `internal/render/render.go`（渲染期读取）。
标注「渲染期」的属性不在 schema 中，静态值不做类型校验，但渲染时生效。

## 通用布局属性（applyLayoutProps）

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| padding | float[] | 1~4 个值，空格分隔 |
| gap | float | 子元素间距，>0 生效 |
| grow | float | 剩余空间权重，>0 生效 |
| fill | bool | 填满可用空间 |
| width | float | 固定宽度 |
| height | float | 固定高度（渲染期） |
| radius | float | 圆角 |
| background | color | 背景色 |
| border | string | 静态 `"1 #ccc"`；动态 `:border="theme.border"` 为 1px 颜色边框 |

适用：column / row / scroll / text / button / text-input / list 等（divider、switch、icon、image、number-input、tabs 部分不适用）。

## column / row

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| padding / gap / grow / fill / width / radius / background / border | | 通用布局 |
| align | string | row：start / center / end（交叉轴）；column 同名属性在 schema 中 |

事件：`@click`（渲染期，容器通用）。子元素：任意。

## scroll

属性：padding / grow / fill。子元素：任意。

## divider

无属性，自闭合使用。

## text

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| padding / grow / width | | 通用布局 |
| font-size | float | 字号 |
| color | color | 文本颜色 |
| single-line | bool | 单行截断 |
| bold | bool | 加粗（渲染期） |
| cursor | string | pointer → 手型光标 |

事件：`@click`。内容：文本 + `{{ }}` 插值，递归收集子文本节点。

## icon

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| src | string | 相对路径（./ 或 ../），静态文件图标 |
| name | string | host.Icon 注册名（渲染期属性，不在 schema 中） |
| size | float | 尺寸 |
| color | color | 着色 |

## image

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| src | string | 相对路径 |
| width / height | float | 尺寸 |

注意：位图加载目前为占位实现（渲染空图像，TODO），路径校验照常生效。

## button

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| variant | string | primary（默认）/ outline / secondary / ghost |
| label | string | 无障碍名 |
| grow | float | 布局权重 |

事件：`@click`。内容：文本即按钮文字（支持插值）。

## switch

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| v-model | bool 字段 | 双向绑定 |
| label | string | 开关旁文字（渲染期） |
| hide-label | bool | 隐藏文字 |

## tabs

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| v-model | int 字段 | 选中下标 |
| :labels | []string 表达式 | 标签文字 |
| variant | string | underline（默认）/ segmented（渲染期） |
| segmented / underline | bool | 样式开关 |

标签栏-only：页面内容用 `v-if="tab == N"` 自行切换。

## text-input

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| v-model | string 字段 | 双向绑定 |
| placeholder | string | 占位文字 |
| label | string | 无障碍名 |
| bare | bool | 裸输入框（无边框/背景/内边距） |
| font-size | float | 字号 |
| bind | string | ViewModel 中 ui.Handle 字段名（焦点控制） |
| grow | float | 布局权重 |

事件：`@change`、`@submit`。

## number-input

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| v-model | float64 字段 | 双向绑定 |
| min / max | float | 范围，默认 0~100（渲染期；注意 0 值会被忽略而用默认） |
| step | float | 步长，默认 1（渲染期） |
| width | float | 宽度（渲染期） |
| placeholder / bind / grow | | schema 中声明 |

值越界自动钳到 min。

## list / item / empty

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| state | string | ui.ListState 字段名 |
| count | int | 项数，可 `:count="len(items)"` |
| selected | string | int 字段名（选中下标） |
| keep-accent | bool | 失焦保持高亮 |
| key | string | func(int) any 字段名 |
| label | string | func(int) string 字段名 |
| source | string | schema 中声明（渲染期未使用） |
| grow / padding | | 通用布局 |

事件：`@submit`、`@change`。
`<item>`：行模板，作用域变量 `i` = 行号（0 起）；`<empty>`：count==0 时的空态。
虚拟化：只渲染可见行。

## 主题 token（theme 变量）

颜色：background surface surfaceHover surfacePressed border text textMuted accent accentHover accentPressed accentText inactiveAccent danger warning success selection focus inverse inverseText scrollbar
度量：radius spacing fontSize font dark(bool)
方法：theme.space(n)、theme.<color>.alpha(x)

静态颜色色名支持 kebab-case 与 camelCase 两种写法。
