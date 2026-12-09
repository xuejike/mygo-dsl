---
layout: home

hero:
  name: mygo-dsl
  text: Vue 风格的 Go 桌面 UI DSL
  tagline: 用 .mgv 模板描述界面，用 Go 结构体承载状态，编译期校验，即时模式渲染。
  actions:
    - theme: brand
      text: 快速上手
      link: /guide/getting-started
    - theme: alt
      text: 简介
      link: /guide/introduction
    - theme: alt
      text: GitHub
      link: https://github.com/xuejike/mygo-dsl

features:
  - icon: 📝
    title: Vue 风格语法
    details: 模板、动态属性 :prop、事件 @event、双花括号插值，以及 v-if / v-for / v-model 指令，前端经验直接复用。
  - icon: ✅
    title: 编译期校验
    details: 未知组件、属性类型错误、表达式语法错误在 Load 阶段一次性报出，附带 文件:行:列 精确定位。
  - icon: 🔗
    title: ViewModel 反射绑定
    details: Go 结构体字段即状态、方法即动作。mgv tag 支持重命名 / 只读 / 忽略，字段变更自动触发回调。
  - icon: 🧩
    title: 内置 + 自定义组件
    details: 布局、文本、按钮、开关、标签页、输入框、虚拟化列表开箱即用；结构体原型一键注册自定义组件。
  - icon: 🎨
    title: 主题系统
    details: 内置 onevra 主题 token，表达式中直接写 theme.accent.alpha(0.85)、theme.space(2)。
  - icon: 👀
    title: 独立预览器
    details: mygo-dsl-preview 免写 Go 代码预览模板，保存即热重载，宽松模式用 mock 值占位。
---

## 项目定位

mygo-dsl **只是一层 DSL，不增加新组件**：它把 `.mgv` 模板翻译成 [mygo](https://github.com/egoist/mygo) UI 框架与 [onevra](https://github.com/oneo-me/onevra) 组件库的既有调用。全部内置组件都是对 mygo / onevra 现有能力的映射，本项目不实现任何新的 UI 组件；「自定义组件」也只是宿主把**自己的组件**接入模板的注册机制，组件实现仍在宿主侧。
