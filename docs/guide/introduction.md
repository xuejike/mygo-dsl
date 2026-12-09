# 简介

**mygo-dsl** 是面向 [mygo](https://github.com/egoist/mygo) 桌面 UI 框架的声明式界面 DSL。它把「界面长什么样」放进 `.mgv` 模板文件，把「状态和逻辑」留在 Go 结构体（ViewModel）里，由库负责解析、校验和渲染翻译。

::: tip 项目定位：只加 DSL，不加组件
mygo-dsl **只是一层 DSL，不提供任何新的 UI 组件**。全部内置组件都是对 [mygo](https://github.com/egoist/mygo) `ui` 与 [onevra](https://github.com/oneo-me/onevra) 组件库既有能力的映射；[自定义组件](/guide/custom-components)也只是宿主把**自己实现的组件**接入模板的注册机制，组件本身仍由宿主实现。
:::

## 为什么需要它

mygo 是即时模式（immediate mode）UI 框架：每帧用 Go 代码重新描述界面。手写 `ui.Column(c).Padding(16).Children(...)` 没有问题，但当界面复杂后：

- 界面结构与业务逻辑混在一起，改一个间距要动 Go 代码、重新编译；
- 非 Go 开发者（设计、前端）无法参与界面调整；
- 缺少统一的属性校验，拼错的属性名静默失效。

mygo-dsl 的解法是引入一层 **Vue 风格的模板**：

```vue
<template name="settings" theme="onevra">
  <column padding="16" gap="12" fill>
    <text font-size="18">设置</text>
    <switch v-model="autoStart" label="开机自启" />
    <button variant="primary" @click="save">保存</button>
  </column>
</template>
```

模板在 `dsl.Load` 阶段被解析、校验并编译成渲染树；运行时每帧调用 `doc.Render(c, "settings")`，渲染树被翻译成 mygo / onevra 的 UI 调用。**模板改了不用改 Go 代码**，配合预览器还能热重载。

## 架构一览

```
.mgv 文件 ──▶ parser（扫描/解析）──▶ 模板节点树 + 快捷键声明
                                        │
Go 结构体 ──▶ viewmodel（反射绑定）      ▼
宿主能力  ──▶ Host（图标/翻译/函数）  compile（schema 校验 + expr 编译）
                                        │
                                        ▼
                                   render.Renderer
                                        │  每帧
                                        ▼
                              mygo ui / onevra components
```

| 包 | 职责 |
| --- | --- |
| `dsl` | 公开 API：`Load`、`Document`、`Host`、`Register` |
| `internal/parser` | `.mgv` 扫描与解析，产出模板树，错误带行/列定位 |
| `internal/expr` | 表达式词法/语法分析与求值 |
| `internal/schema` | 组件属性表、静态属性值类型校验 |
| `internal/viewmodel` | ViewModel 反射绑定、v-model 写回、变更回调 |
| `internal/render` | 节点树 → mygo ui 调用翻译、主题、快捷键 |
| `internal/assets` | 静态资源（SVG/PNG/JPG）路径解析与缓存 |
| `internal/preview` | 独立预览窗口、文件监听热重载 |

## 设计要点

- **无脚本块**：`.mgv` 不支持 `<script>`，所有逻辑都在 Go 侧。模板只负责声明结构与绑定。
- **编译期尽量报错**：组件名、属性类型、表达式语法、视图重名、ViewModel 绑定冲突都在 `Load` 时返回错误，而不是运行时静默失败。
- **运行期容错**：渲染期表达式求值错误只记录日志（同一错误只报一次），不会让界面崩溃。
- **虚拟化列表**：`list` 组件只渲染可见行，千行列表也只付出几十行的渲染成本。

## 下一步

- [快速上手](/guide/getting-started)：十分钟跑通第一个界面
- [.mgv 语法](/guide/syntax)：模板语法全览
- [独立预览器](/guide/preview)：不写 Go 代码先看效果
