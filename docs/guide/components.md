# 内置组件

全部内置组件及其属性、事件。属性类型在 `Load` 阶段校验（静态值），动态属性（`:prop`）每帧求值。

::: tip 只加 DSL，不加组件
内置组件全部是对 [mygo](https://github.com/egoist/mygo) `ui` 与 [onevra](https://github.com/oneo-me/onevra) 既有组件的模板映射，本项目不提供新的 UI 组件。需要新组件时请在宿主侧实现并用 `dsl.Register` 注册，见 [自定义组件](/guide/custom-components)。
:::

## mygo 升级适配

当 mygo UI 库升级新增属性或事件时，DSL 组件映射需要相应更新。代码生成器可以自动完成这一工作：

```bash
# 在 internal/mygoui 目录执行
go generate ./...
```

**工作流程**：
1. mygo 升级后，运行 `go generate` 触发代码生成器
2. 生成器扫描 mygo `ui` 包的公开 API（构造函数、Element 链式属性方法、On* 事件方法）
3. 自动生成/增量补全 `ext.Spec` 声明到 `internal/mygoui/generated_specs.go`
4. 手写 Spec 优先：生成器仅补全缺失组件/属性，不覆盖手写内容

**生成器识别规则**：
- **构造函数**：`func Xxx(c *Context, ...) Element` → 组件标签 `xxx`（kebab-case）
- **属性方法**：`func (Element) Xxx(v T) Element` → 属性 `xxx`
- **事件方法**：`func (Element) OnXxx(fn func())` → 事件 `xxx`

**反射兜底**：
- Spec 未声明的属性，若底层 `ui.Element` 支持对应方法，会通过反射自动透传
- 失败时静默跳过（不报错），保持向后兼容
- 加载期对未声明属性输出警告（warning），不阻断加载

**CI 对账**：
- `TestComponentReconciliation` 检测 mygo 中未映射且未排除的构造函数
- 发现未映射组件时提示运行 `go generate`

## 通用布局属性

以下属性适用于大多数组件（column / row / scroll / text / button / text-input / list 等）：

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `padding` | 数字列表 | 内边距，1~4 个值：`padding="16"`、`padding="12 18"` |
| `gap` | float | 子元素间距 |
| `grow` | float | 占据剩余空间的权重 |
| `fill` | bool | 填满可用空间（无值属性，写 `fill` 即可） |
| `width` | float | 固定宽度 |
| `height` | float | 固定高度 |
| `radius` | float | 圆角半径 |
| `background` | color | 背景色，见 [主题与颜色](/guide/theming) |
| `border` | string/color | 静态 `"1 #ccc"`（宽度+颜色）或动态颜色 `:border="theme.border"` |

## 布局组件

### column

纵向容器。

```vue
<column padding="16" gap="12" fill background="surface" radius="8">
  ...子元素
</column>
```

额外属性：`align`（交叉轴对齐）。支持 `@click`。

### row

横向容器。

```vue
<row gap="8" align="center">
  <text grow="1">标题</text>
  <button @click="edit">编辑</button>
</row>
```

`align` 取值：`start` / `center` / `end`（交叉轴对齐）。支持 `@click`。

### scroll

滚动容器。属性：`padding`、`grow`、`fill`。

```vue
<scroll grow="1" padding="8">
  <column gap="8">...长内容</column>
</scroll>
```

### divider

分隔线，无属性。

```vue
<divider />
```

## 内容组件

### text

文本，内容支持插值与嵌套文本节点。

```vue
<text font-size="14" color="text-muted" single-line>
  你好，{{ userName }}
</text>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `font-size` | float | 字号 |
| `color` | color | 文本颜色 |
| `single-line` | bool | 单行截断 |
| `bold` | bool | 加粗 |
| `cursor` | string | `pointer` 时显示手型光标 |

支持 `@click`。

### icon

SVG 图标。

```vue
<icon src="./icons/search.svg" size="16" color="text-muted" />
<icon name="search" size="16" />   <!-- 宿主注册的命名图标 -->
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `src` | string | 相对路径（`./` 或 `../` 开头），静态文件图标 |
| `name` | string | `host.Icon` 注册的命名图标（渲染期属性） |
| `size` | float | 尺寸 |
| `color` | color | 着色 |

### image

位图。

```vue
<image src="./assets/cover.png" width="120" height="80" />
```

属性：`src`（相对路径）、`width`、`height`。资源规则见 [静态资源](/guide/assets)。

::: warning 当前状态
`image` 的位图加载目前是占位实现（渲染为空图像，TODO 完善中）；`src` 路径校验在 `Load` 阶段照常生效。
:::

## 交互组件

### button

按钮，文本内容即按钮文字。

```vue
<button variant="primary" @click="save">保存</button>
<button variant="outline" @click="cancel">取消</button>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `variant` | string | `primary`（默认）/ `outline` / `secondary` / `ghost` |
| `label` | string | 无障碍名称 |
| `grow` | float | 布局权重 |

事件：`@click`。

### split-button

分割按钮，包含主按钮和下拉菜单箭头。

```vue
<split-button label="保存" @click="save">
  <menu-item>另存为...</menu-item>
  <menu-item>保存副本</menu-item>
  <menu-separator />
  <menu-item>导出</menu-item>
</split-button>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `label` | string | 主按钮文字 |

事件：`@click`（主按钮）、`@select`（菜单项选择，参数为选中项文字）。

### primary-split-button

主要分割按钮，外观与 `primary-button` 一致。

```vue
<primary-split-button label="发布" @click="publish">
  <menu-item>发布为草稿</menu-item>
  <menu-item>定时发布</menu-item>
</primary-split-button>
```

属性与事件同 `split-button`。

### switch

开关，`v-model` 绑定 `bool` 字段。

```vue
<switch v-model="autoStart" label="开机自启" />
<switch v-model="enabled" hide-label />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | bool 字段 | 双向绑定 |
| `label` | string | 开关旁文字 |
| `hide-label` | bool | 隐藏文字 |

### tabs

标签页，`v-model` 绑定 `int` 字段（选中下标）。

```vue
<tabs v-model="tab" :labels="['通用', '声音', '关于']" segmented />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | int 字段 | 选中下标 |
| `:labels` | 字符串数组表达式 | 标签文字列表 |
| `variant` | string | `underline`（默认）/ `segmented` |
| `segmented` | bool | 等价 `variant="segmented"` |
| `underline` | bool | 下划线样式 |

::: tip
标签内容配合 `v-if="tab == 0"` 等条件渲染自行切换，`tabs` 组件本身只负责标签栏。
:::

### text-input

文本输入框，`v-model` 绑定 `string` 字段。

```vue
<text-input v-model="query" placeholder="搜索…" @submit="search" />
<text-input v-model="name" label="名称" bare font-size="16" />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | string 字段 | 双向绑定 |
| `placeholder` | string | 占位文字 |
| `label` | string | 无障碍名称 |
| `bare` | bool | 裸输入框（无边框/背景/内边距） |
| `font-size` | float | 字号 |
| `bind` | string | 绑定 ViewModel 中的 `ui.Handle` 字段（焦点控制） |

事件：`@change`（内容变化）、`@submit`（回车提交）。

### number-input

数字输入框，`v-model` 绑定 `float64` 字段。

```vue
<number-input v-model="volume" min="0" max="100" step="5" width="120" />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | float64 字段 | 双向绑定 |
| `min` / `max` | float | 范围，默认 0~100；值越界时自动钳到 min |
| `step` | float | 步长，默认 1 |
| `width` | float | 宽度 |

## 虚拟化列表

### list / item / empty

`list` 只渲染可见行，适合成百上千项的数据。

```vue
<list state="fileList" count="1000" grow="1"
      selected="selectedIdx" @submit="open" @change="onSelect">
  <item>
    <row gap="8" padding="4 8">
      <text>{{ fileName(i) }}</text>
    </row>
  </item>
  <empty>
    <text color="text-muted">暂无数据</text>
  </empty>
</list>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `state` | string | ViewModel 中 `ui.ListState` 字段名（滚动位置等状态） |
| `count` | int | 项数，可动态：`:count="len(files)"` |
| `selected` | string | ViewModel 中 `int` 字段名，选中行下标 |
| `keep-accent` | bool | 失焦后保持选中高亮 |
| `key` | string | ViewModel 中 `func(int) any` 字段名，行唯一键 |
| `label` | string | ViewModel 中 `func(int) string` 字段名，行无障碍名 |
| `grow` / `padding` | | 通用布局属性 |

- `<item>` 是行模板，作用域变量 **`i`** 为行号（0 起），每行渲染时求值；
- `<empty>` 是 `count == 0` 时显示的空态内容；
- 事件：`@submit`（回车/双击）、`@change`（选中变化）。

对应 ViewModel：

```go
type FilesVM struct {
    FileList    ui.ListState `mgv:"fileList"`
    SelectedIdx int          `mgv:"selectedIdx"`
    Files       []string     `mgv:"files"`
}

func (vm *FilesVM) FileName(i int) string { return vm.Files[i] }
func (vm *FilesVM) Open()                 { /* @submit */ }
```

## 选择组件

### checkbox-state

三态复选框，`v-model` 绑定 `int` 字段：0=未选中，1=选中，2=混合态。

```vue
<checkbox-state v-model="selectAll" label="全选" @change="toggleAll" />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | int 字段 | 0=CheckOff, 1=CheckOn, 2=CheckMixed |
| `label` | string | 复选框旁文字 |

事件：`@change`。

### radio / radio-group

单选按钮与单选按钮组。

```vue
<radio-group>
  <radio v-model="color" value="red" label="红色" />
  <radio v-model="color" value="green" label="绿色" />
  <radio v-model="color" value="blue" label="蓝色" />
</radio-group>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `v-model` | string 字段 | 当前选中的值 |
| `value` | string | 该选项的值 |
| `label` | string | 选项旁文字 |

事件：`@change`。

## 导航组件

### back-button / forward-button

后退/前进导航按钮，需要 ViewModel 中提供 `ui.Router` 字段。

```vue
<row gap="8">
  <back-button router="router" />
  <forward-button router="router" />
</row>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `router` | string | ViewModel 中 `ui.Router` 字段名 |

## 数据组件

### outline

大纲树，用于显示树形结构数据（如文件浏览器）。

```vue
<outline :roots="fileTree" children-fn="getChildren" state="outlineState">
  <row gap="8">
    <icon :src="item.Icon" />
    <text>{{ item.Name }}</text>
  </row>
</outline>
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `:roots` | list | 根节点数据数组 |
| `children-fn` | string | ViewModel 中 `func(any) []any` 字段名，获取子节点 |
| `state` | string | ViewModel 中 `ui.OutlineState[any]` 字段名 |

作用域变量：`item`（当前节点）。

### outline-table

大纲表格，树形数据的表格形式显示。

```vue
<outline-table :roots="fileTree" children-fn="getChildren">
  <column-def id="name" width="200">名称</column-def>
  <column-def id="size" width="100">大小</column-def>
  <cell>
    <text v-if="col == 0">{{ item.Name }}</text>
    <text v-if="col == 1">{{ item.Size }}</text>
  </cell>
</outline-table>
```

属性同 `outline`，另需 `<column-def>` 定义列，`<cell>` 定义单元格内容。作用域变量：`item`（当前节点）、`col`（列索引）。

## 通知组件

### toast

Toast 通知，通过 Context 方法显示临时消息。

```vue
<toast v-if="showSuccess" message="保存成功" type="success" />
<toast v-if="showError" message="保存失败" type="error" timeout="5000" />
<toast v-if="showAction" message="已删除" type="info" action="撤销" @action="undo" />
```

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `message` | string | 消息内容 |
| `title` | string | 标题（优先于 message） |
| `description` | string | 描述文字 |
| `type` | string | 类型：`error` / `success` / `info` / `warning` |
| `timeout` | int | 超时时间（毫秒），默认 4000 |
| `action` | string | 操作按钮文字 |

事件：`@action`（点击操作按钮）、`@close`（通知关闭）。

## 自定义组件

内置组件之外，可用 `dsl.Register` 注册自己的组件，见 [自定义组件](/guide/custom-components)。
