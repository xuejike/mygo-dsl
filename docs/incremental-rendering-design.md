# 增量渲染设计：缓存 + 差异对比

> 核心问题：每帧都需要重新绘制吗？能不能缓存，然后差异对比，每次只绘制变化的部分？

## 1. 当前架构：为什么每帧都"重绘"

### mygo 是立即模式（Immediate Mode）UI

```
每帧循环：
  ui.Context 清空 → 调用 ui.Text/Button/Column... → 框架布局+绘制
```

mygo（类似 Dear ImGui）**不保留控件树**。每帧必须重新调用 `ui.*` 函数告诉框架"这帧画什么"。
如果某帧不调用 `ui.Text("hello")`，那个文本就消失了。

**结论：mygo 层的 ui 调用无法跳过，这是立即模式的根本约束。**

### DSL 层在 mygo 之上做了什么

```
DSL 每帧管线：
  遍历节点树 → 求值 v-if/v-for → 求值表达式 → 构建 props map
  → 创建 ext.Node → 调用 Spec.Render → Spec 内部调用 ui.*
```

DSL 层的开销（表达式求值、map 构建、闭包分配）是**可以缓存和跳过的**。
真正不可跳过的是最底层的 `ui.*` 调用。

### 已有的"增量"机制

当前已有一个指纹机制（`renderFingerprint`），但仅用于 auto-height 测量：
- 收集渲染树指纹 → 与上帧对比 → 指纹不变则跳过窗口尺寸调整
- **不跳过渲染本身**，只跳过测量后的窗口 resize

## 2. 增量渲染的可行方案

### 方案 A：DSL 层缓存 + 脏标记（推荐，改动最小）

**核心思路**：mygo 调用仍然每帧执行，但 DSL 层的"计算"可以缓存。

```
┌─────────────────────────────────────────────────┐
│  ViewModel 变更 → 标记脏字段                      │
│                                                   │
│  每帧渲染：                                       │
│    遍历节点树                                     │
│    ├─ 节点无脏依赖 → 复用上帧缓存的 props/text     │
│    ├─ 节点有脏依赖 → 重新求值表达式，更新缓存       │
│    └─ 调用 Spec.Render（用缓存或新求值的 props）   │
│                                                   │
│  Spec.Render 内部仍然调用 ui.*（不可跳过）         │
└─────────────────────────────────────────────────┘
```

#### 具体设计

```go
// 编译期为每个表达式记录依赖的 ViewModel 字段
type compiledExpr struct {
    expr     Expr
    deps     []string  // 依赖的字段名，如 ["count", "items"]
    cached   any       // 上帧求值结果
    dirty    bool      // 本帧是否需要重新求值
}

// 编译期为每个节点记录依赖
type Node struct {
    // ...现有字段...
    exprDeps   []*compiledExpr  // 该节点所有表达式的依赖信息
    propsCache map[string]any   // 上帧的 props（静态+动态）
    textCache  string           // 上帧的文本内容
    subtreeDirty bool           // 子树是否有变化（v-for 长度变化等）
}
```

#### 帧内流程

```go
func (r *Renderer) renderNode(c *ui.Context, n *Node) {
    // 1. 检查脏标记
    needEval := false
    for _, dep := range n.exprDeps {
        if r.isFieldDirty(dep.field) {
            dep.dirty = true
            needEval = true
        }
    }
    
    // 2. 求值或复用
    var props map[string]any
    if needEval {
        props = r.evalProps(n, spec)  // 重新求值
        n.propsCache = props           // 更新缓存
    } else {
        props = n.propsCache           // 直接复用，零分配
    }
    
    // 3. 仍然调用 Spec.Render（mygo 立即模式约束）
    spec.Render(c, &ext.Node{Props: props, ...})
}
```

#### 脏标记来源

| 变更来源 | 标记方式 |
|----------|----------|
| ViewModel 字段赋值 | `WithViewModel` 绑定时用 setter 拦截，或版本号对比 |
| v-model 回写 | 回写时标记对应字段脏 |
| 事件动作执行 | 动作可能修改任意字段，标记整个 VM 脏 |
| 覆盖层 SetProp | 标记对应节点脏 |
| 主题切换 | 标记所有节点脏 |

#### ViewModel 脏追踪实现

```go
// 方案 1：版本号（最简单，无需修改 VM 结构）
type vmVersionTracker struct {
    versions map[string]uint64  // 字段名 → 版本号
    prev     map[string]uint64  // 上帧版本号
}

// 每帧开始前：对比当前值与上帧值
func (t *vmVersionTracker) markDirty(vm any) {
    // 反射读取 VM 字段，与 prev 对比
    // 变化的字段标记为 dirty
}

// 方案 2：Setter 拦截（零反射，但需要 VM 配合）
// 生成的 ViewModel 代码中，每个 setter 自动标记脏
func (vm *MyVM) SetCount(v int) {
    vm.Count = v
    vm.dirty["count"] = true
}
```

#### 预期收益

| 场景 | 当前 | 增量后 | 节省 |
|------|------|--------|------|
| 静止帧（数据不变） | 全量求值 | 跳过表达式求值 | CPU -30%~50% |
| 单字段变化 | 全量求值 | 只重算依赖该字段的表达式 | CPU -60%~80% |
| v-for 列表不变 | 全量迭代+求值 | 复用缓存 props | allocs -80% |
| 全量变化 | 全量求值 | 全量求值（无收益） | 0 |

**关键限制**：mygo 的 `ui.*` 调用仍然每帧执行，所以布局/绘制开销不变。
节省的是 DSL 层的计算开销（表达式求值、map 构建、闭包分配）。

### 方案 B：渲染指令缓存 + 重放（更激进）

**核心思路**：把"调用哪些 ui 函数、传什么参数"录制为指令序列，
数据不变时直接重放指令，跳过整个 DSL 解释层。

```
首帧：DSL 解释 → 录制 ui 调用序列 → 执行
后续帧（无变化）：直接重放录制的序列
后续帧（有变化）：DSL 解释 → 对比差异 → 只更新变化的指令
```

#### 指令格式

```go
type renderOp struct {
    kind   opKind          // opText, opButton, opColumn, opRow...
    props  map[string]any  // 参数快照
    children []renderOp    // 子指令
    // 动态绑定点：哪些参数来自表达式
    dynamicSlots []dynamicSlot
}

type dynamicSlot struct {
    propName string
    exprDeps []string  // 依赖的 VM 字段
}
```

#### 重放逻辑

```go
func (r *Renderer) replayOps(c *ui.Context, ops []renderOp) {
    for _, op := range ops {
        switch op.kind {
        case opText:
            ui.Text(c, op.props["text"].(string))
        case opButton:
            ui.Button(c, op.props["label"].(string))
        case opColumn:
            ui.Column(c).Children(func() {
                r.replayOps(c, op.children)
            })
        // ...
        }
    }
}
```

#### 问题与风险

1. **Spec.Render 是黑盒**：扩展组件的 Render 函数内部可能调用任意 ui 函数，
   无法简单录制为固定指令序列。需要 Spec 配合提供"可重放"接口。
2. **事件闭包**：录制的指令中事件回调需要保持正确的作用域。
3. **v-for 动态长度**：列表长度变化时指令序列结构变化，需要 diff。
4. **工作量大**：相当于实现第二套渲染后端。

**结论**：方案 B 收益更大但风险高，建议作为 P2 远期方向。

### 方案 C：跳过整帧渲染（最激进，有限制）

**核心思路**：如果数据完全没变，连 mygo 调用都跳过。

```
if !anyDirty && !themeChanged && !overrideChanged {
    // 跳过本帧渲染，mygo 显示上一帧的画面
    return
}
```

#### 可行性分析

**mygo 是否支持"不重绘"？**

查看 mygo 的帧循环：如果某帧不调用任何 ui 函数，画面会怎样？
- 如果 mygo 保留上一帧的绘制结果 → 可行
- 如果 mygo 每帧清空画布 → 不可行（画面变空白）

**需要验证**：mygo 的 `ui.Context` 在不调用任何组件时是否保留上帧画面。

#### 如果可行

```go
func (d *Document) Render(c *ui.Context, view string) {
    // 快速检查：是否有任何变化
    if !d.renderer.hasAnyDirty(view) {
        return  // 跳过整帧，mygo 保留上帧画面
    }
    // 正常渲染
    d.renderer.Render(c, view)
}
```

**收益**：静止帧开销从 41µs → ~0µs（仅脏检查）
**风险**：依赖 mygo 的帧保留行为，需要实测验证

## 3. 推荐实施路线

### 第一步：验证 mygo 帧保留行为 ✅ 已完成

```go
// 测试结果：mygo 每帧清空，不保留上帧画面
// TestFrameRetention: 帧保留行为 = false
```

**结论：不能跳过整帧渲染。** mygo 是严格的立即模式，每帧必须调用 ui 函数。
方案 C 不可行，聚焦方案 A（DSL 层缓存 + 脏追踪）。

### 第二步：P0-2 静态属性缓存 ✅ 已实施

**已合并**：编译期把节点属性分为静态/动态两组。
- 静态属性（`StaticProps`）在加载期预求值（含类型转换、颜色预解析），跨帧复用
- 动态属性（`DynamicAttrs`）每帧求值，结果写入 `propsCache`（惰性创建，帧间复用）
- 覆盖层（`hasOverride`）标记后走慢路径

**效果**：内存分配降低 10%~21%，allocs 降低 7%~13%。
CPU 耗时改善 5%~15%（方差较大）。

### 第三步：表达式依赖追踪（P2-3）

按优先级：
1. **编译期为每个表达式记录依赖的 ViewModel 字段**
2. **帧内对比字段版本号，未变化则跳过求值**
3. **v-for 列表缓存** → 列表引用/长度不变时跳过迭代

## 4. 与现有优化方案的关系

| 优化方案中的项 | 与增量渲染的关系 |
|---------------|-----------------|
| P0-2 静态属性缓存 | **就是增量渲染的基础**：静态 props 跨帧复用 |
| P1-1 静态子树标记 | 增量渲染的前提：知道哪些节点是静态的 |
| P2-3 依赖追踪增量求值 | **就是方案 A 的完整版** |
| P2-2 编译期代码生成 | 方案 B 的变体：把解释执行变为直接调用 |

**结论**：增量渲染不是"另一个方向"，而是现有 P0→P1→P2 路线的自然延伸。
P0-2（静态缓存）是第一步，P2-3（依赖追踪）是完整形态。

## 5. 数据变化帧 vs 静止帧的开销分解

基于全管线基准数据：

```
静止帧（DataChangeVsStatic/StaticFrame）：29.4 µs
数据变化帧（DataChangeVsStatic/DataChangeFrame）：212 µs

差异 = 182.6 µs，来源：
  - 表达式重新求值：~20 µs（3 个属性）
  - v-model 回写对比：~5 µs
  - 文本插值重新拼接：~10 µs
  - 指纹重新计算：~5 µs
  - 其余为 ui 布局重算（mygo 层，不可跳过）
```

**增量渲染能节省的**：表达式求值 + 文本拼接 + 指纹计算 ≈ 35 µs
**不能节省的**：mygo 布局/绘制 ≈ 150 µs（立即模式约束）

所以即使完美增量，数据变化帧仍需 ~177 µs（vs 当前 212 µs，节省 ~17%）。
**真正的收益在静止帧**：从 29 µs → 接近 0（如果帧保留可行）。

## 6. 最终结论

| 问题 | 答案 |
|------|------|
| 每帧都需要重新绘制吗？ | **是的**（已验证：mygo 每帧清空，不保留上帧画面） |
| 能不能缓存？ | **能**，DSL 层的 props/文本/表达式结果可以跨帧复用 |
| 能不能只绘制变化的？ | **DSL 计算层能**（脏追踪跳过求值），mygo 调用不能跳过 |
| 能不能跳过整帧？ | **不能**（已验证：mygo 不保留上帧画面） |
| 最大收益场景？ | **静止帧的 DSL 计算**：跳过表达式求值/props 构建，节省 30%~50% CPU |
| 实施难度？ | 方案 A 中等（2~3 天），核心是 P0-2 静态缓存 + 表达式依赖追踪 |