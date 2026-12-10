# inspect：模板树只读导出

`mygo-dsl inspect` 将 `.mgv` 文件解析为 JSON 模板树，供静态分析工具（如 UI 设计一致性验证）消费。
与 `check` 不同，inspect 只做语法解析，不校验 ViewModel/组件注册，无需渲染环境。

```bash
mygo-dsl inspect [--out file.json] <file.mgv...>
```

- 不指定 `--out` 时输出到 stdout。
- 多文件可跨目录，视图按名称字典序合并排列，输出确定。
- 语法错误时退出码非零，错误信息含文件位置。

## JSON Schema（version = 1）

```jsonc
{
  "version": 1,                  // schema 版本，消费方必须校验
  "views": [                     // <template> 视图，按 name 排序
    {
      "name": "jsontool",
      "theme": "onevra",         // 可选，<template theme="...">
      "autoHeight": true,        // 可选，auto-height 属性
      "root": { /* InspectNode */ }
    }
  ],
  "components": [                // 可选，<component> 模板内组件声明
    {
      "name": "card",
      "props": [{ "name": "title", "type": "string", "default": "默认" }],
      "emits": ["close"],
      "root": { /* InspectNode */ }
    }
  ]
}
```

### InspectNode

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `tag` | string | 元素标签名；顶层纯文本节点为 `#text` |
| `id` | string? | `id` 属性值 |
| `props` | map? | 静态属性原始值（含无值属性，值为 `"true"`） |
| `dynamicProps` | map? | `:prop="expr"` 的表达式原文 |
| `events` | map? | `@event="action"` 的动作原文 |
| `text` | string? | 文本字面量（含 `{{ }}` 原文；元素内的纯文本子节点已合并到此字段） |
| `interpolations` | []string? | `{{ expr }}` 表达式列表（去空格） |
| `vIf` / `vFor` | string? | 指令表达式（v-for 为右侧表达式） |
| `vModels` | map? | `v-model` 键为空串，`v-model:name` 键为 name |
| `children` | []InspectNode? | 子元素（纯文本子节点已合并，不在此列） |
| `pos` | string? | 源位置 `file:line:col` |

Go 侧对应 `dsl.Inspect(fsys fs.FS, files []string) (*dsl.InspectResult, error)`，
schema 版本常量为 `dsl.InspectSchemaVersion`。