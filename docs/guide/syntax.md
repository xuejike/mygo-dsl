# .mgv 语法

`.mgv` 是类 HTML 的模板文件，语法刻意贴近 Vue 单文件组件，但**没有 `<script>` 和 `<style>` 块**——逻辑全部在 Go 侧。

## 文件结构

顶层只允许两种块（以及 `<!-- 注释 -->`）：

```vue
<!-- 视图：一个文件可以有多个 template -->
<template name="settings" theme="onevra">
  ...
</template>

<template name="about">
  ...
</template>

<!-- 快捷键声明 -->
<shortcuts>
  <shortcut mod="Cmd" key="S" global @press="save" />
</shortcuts>
```

| 属性 | 说明 |
| --- | --- |
| `name` | **必填**。视图名，`doc.Render(c, name)` 用它选择视图；跨文件不允许重名 |
| `theme` | 可选。声明后渲染该视图时自动应用内置主题（当前实现统一应用 onevra 主题） |
| `auto-height` | 可选。窗口高度自适应内容。配合 `doc.FitWindow(w, view)` 使用，详见[窗口自适应](#窗口自适应) |

出现 `<script>` 或其他顶层标签会直接报错。

## 元素与属性

```vue
<column padding="16 20" gap="12" fill>
  <text font-size="14" color="text-muted">静态文本</text>
  <text :color="theme.accent">动态属性：值为表达式</text>
  <button @click="save('draft')">事件：值为动作调用</button>
  <divider />
</column>
```

四种属性形态：

| 形态 | 示例 | 含义 |
| --- | --- | --- |
| 静态属性 | `gap="12"` | 字符串值，按组件 schema 做类型转换与校验 |
| 动态属性 | `:gap="theme.space(2)"` | 值是[表达式](/guide/expressions)，每帧求值 |
| 事件 | `@click="save"` | 值是动作调用，见下文 |
| 无值属性 | `fill`、`single-line` | 等价于 `="true"` |

- 属性值可用双引号、单引号，也可以不加引号（不含空格时）。
- 自闭合标签 `<divider />` 与成对标签 `<text>...</text>` 都支持。
- 属性名大小写保持原样；内置组件属性推荐 kebab-case（`font-size`），自定义组件属性 kebab-case 与 camelCase 都能映射到 Go 字段。

## 文本与插值

元素内的文本支持 `{{ 表达式 }}` 插值，可与普通文本混排：

```vue
<text>你好，{{ userName }}！共 {{ len(items) }} 项。</text>
<button @click="save">保存 {{ draftCount }} 项</button>
```

`text`、`button` 等组件会递归收集子文本节点拼成最终文本。

## 指令

### v-if / v-else-if / v-else

条件渲染，相邻兄弟节点构成条件链：

```vue
<text v-if="recording">录音中…</text>
<text v-else-if="paused">已暂停</text>
<text v-else>空闲</text>
```

条件为[表达式](/guide/expressions)，按真值规则判断（非零数字、非空字符串为真）。

### v-for

列表渲染，两种形式：

```vue
<!-- 单变量：变量绑定到「元素值」 -->
<row v-for="n in range(3)">
  <text>{{ n }}</text>          <!-- 输出 0 1 2 -->
</row>

<!-- 双变量：(元素, 下标) -->
<row v-for="(rule, i) in ignoreRules">
  <text>{{ i + 1 }}. {{ rule }}</text>
  <button @click="removeRule(i)">删除</button>
</row>
```

::: warning 注意
单变量形式 `v-for="x in expr"` 中 `x` 是**元素值**而不是下标；需要下标请用 `(item, i)` 双变量形式。
:::

右侧表达式须求值为切片/数组（`range(n)`、ViewModel 的切片字段、数组字面量等）。循环变量只在本节点子树内有效，事件回调触发时会恢复捕获时的作用域。

### v-model

双向绑定 ViewModel 字段，按组件类型写回：

| 组件 | 字段类型 |
| --- | --- |
| `switch` | `bool` |
| `tabs` | `int`（选中下标） |
| `text-input` | `string` |
| `number-input` | `float64` |

```vue
<switch v-model="autoStart" label="开机自启" />
<text-input v-model="query" />
```

字段被标记 `readonly` 时写回会报错。字段变化后的帧末自动触发 `On<字段>Changed` 回调，见 [ViewModel 绑定](/guide/viewmodel)。

## 事件与动作

`@事件名="动作调用"`，动作来自 ViewModel 方法或 Host 注册的动作：

```vue
<button @click="save">保存</button>
<button @click="remove(i)">删除</button>          <!-- 带参数 -->
<button @click="remove('all')">清空</button>       <!-- 字符串参数 -->
<text-input v-model="query" @submit="search" @change="onQueryInput" />
```

- 参数是表达式，在**加载期**编译，事件触发时在 UI 线程求值（可使用当时的循环变量）。
- 动作名对应 Go 方法首字母小写形式；参数按方法签名自动做数值类型收窄。
- 内置特殊动作 `toggle('fieldName')`：翻转布尔字段（需通过 `WithHost` 提供宿主注册表）。
- 各组件支持的事件见 [内置组件](/guide/components)。

::: tip 线程模型与自动刷新
事件触发时，参数在 **UI 线程**求值（恢复捕获的作用域）。动作的执行线程取决于配置：

- **配置了 `WithWindow`**：动作在**主线程**执行（通过 `RunOnMain`），可直接修改 UI 状态。
- **未配置 `WithWindow`**：动作在**独立协程**中执行，修改 UI 状态须经 `Window.Update()` 或 `mygo.RunOnMain()` 回到主线程。

动作完成（无论成功或出错）后自动请求 UI 重绘，宿主无需手动调用 `Window.Invalidate()`。

**参数表达式加载期校验**：动作参数表达式在 `dsl.Load` 阶段编译，非法表达式（如 `@click="remove(i +)"`）会在加载期报错，而非触发时才记录日志。

**状态修改契约**：DSL 内置动作（如 `toggle`）在配置了 `WithWindow` 时自动通过主线程钩子提交。详见 [自定义组件 - 事件映射规则](/guide/custom-components#事件映射规则)。
:::

::: tip 接线主线程钩子
生产环境推荐在加载时传入 `dsl.WithWindow(w)`，一键接入主线程能力：

```go
doc, err := dsl.Load(fsys, files,
    dsl.WithHost(host),
    dsl.WithViewModel("main", &vm),
    dsl.WithWindow(w),  // 自动接线 RunOnMain 与 Invalidate
)
```

测试或自定义宿主可使用函数式选项：`dsl.WithRunOnMain(fn)`、`dsl.WithRefresh(fn)`。
:::

## 注释

```vue
<!-- 这是注释，解析时跳过 -->
```

## 校验时机

以下问题在 `dsl.Load` 阶段报错（带 `文件:行:列`）：

- 顶层出现非法块、`<template>` 缺 `name`、标签未闭合；
- 视图重名（跨文件）；
- 未知组件、静态属性值类型不符（如 `gap="abc"`）；
- 指令/插值/动态属性中的表达式语法错误；
- `v-for` 格式错误、`<shortcut>` 缺 `key` 或 `@press`。

渲染期的求值错误（如变量未定义）只记录日志且同一错误只报一次，不会中断界面。

## 窗口自适应

声明 `auto-height` 后，窗口高度会根据内容自动调整：

```vue
<template name="dialog" auto-height>
  <column padding="16" gap="8">
    <text>提示内容</text>
    <row gap="8">
      <button @click="cancel">取消</button>
      <button variant="primary" @click="confirm">确定</button>
    </row>
  </column>
</template>
```

```go
// 在 App.WhenReady 回调内创建窗口
w := mygo.NewWindow(mygo.WindowOptions{
    Width:  400,
    Height: 300, // 初始高度，会被内容高度覆盖
    Content: ui.View(func(c *ui.Context) {
        doc.Render(c, "dialog")
        doc.FitWindow(w, "dialog") // 根据内容调整窗口高度
    }),
})
```

### 带动画过渡

使用 `FitWindowAnimated` 实现平滑的高度变化：

```go
Content: ui.View(func(c *ui.Context) {
    doc.Render(c, "dialog")
    doc.FitWindowAnimated(w, "dialog", 200*time.Millisecond) // 200ms 动画
}),
```

### 注意事项

- 内容变化（如 `v-if` 切换）时，窗口会自动重新调整高度
- 窗口处于最大化或全屏状态时，不会调整高度
- 根节点使用 `fill` 属性会导致测量值等于窗口高度，与 `auto-height` 语义矛盾
- 首帧渲染后测量值尚未就绪，需要 1-2 帧才能稳定
