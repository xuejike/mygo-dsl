# Agent Skill

仓库内置面向 AI 编码助手（OpenCode / Claude Code 等支持 Skill 的 Agent）的技能包：[`skills/mygo-dsl/`](https://github.com/xuejike/mygo-dsl/tree/main/skills/mygo-dsl)。

安装后，Agent 在编写 `.mgv` 模板与 ViewModel 绑定代码时会自动遵循 mygo-dsl 的语法规范、命名约定与校验流程，避免常见陷阱（v-for 单变量语义、v-model 类型对应、资源路径规则等）。

## 内容

```
skills/mygo-dsl/
├── SKILL.md                    # 主技能：工作流、语法规则、约定、错误对照、验证清单
└── references/
    └── components.md           # 内置组件完整属性表（按需加载）
```

## 安装

### OpenCode

```bash
# 全局安装
git clone https://github.com/xuejike/mygo-dsl
cp -r mygo-dsl/skills/mygo-dsl ~/.config/opencode/skills/

# 或项目级安装
cp -r mygo-dsl/skills/mygo-dsl <你的项目>/.opencode/skills/
```

### Claude Code

```bash
cp -r mygo-dsl/skills/mygo-dsl ~/.claude/skills/
# 或项目级
cp -r mygo-dsl/skills/mygo-dsl <你的项目>/.claude/skills/
```

### 手动引用

不支持 Skill 机制的 Agent，可直接把 `SKILL.md` 内容作为系统提示/上下文附加。

## 触发场景

- 「写一个 .mgv 设置面板」
- 「给 mygo 应用加一个 DSL 视图」
- 「注册自定义组件 / 绑定 ViewModel」
- 「预览这个模板」

## 维护

Skill 内容与文档站同源维护：组件属性表来自 `internal/schema` 与 `internal/render` 的实际实现。修改库行为时请同步更新 `SKILL.md` 与 `references/components.md`。
