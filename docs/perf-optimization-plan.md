# mygo-dsl 渲染性能优化方案

> 基于 `internal/render/benchmark_native_vs_dsl_test.go` 的基准测试数据制定。
> 目标：在保持 DSL 语义与现有 API 兼容的前提下，将稳态帧渲染开销从原生的 2.3x~4.1x 降至 1.5x 以内，每帧内存分配降低 80% 以上。

## 1. 基线数据

测试环境：Windows / amd64 / i7-1165G7，`go test -bench -benchmem -count=1`

| 场景 | 原生 mygo | DSL | 耗时比 | 原生 allocs | DSL allocs |
|------|---:|---:|---:|---:|---:|
| 简单页面 | 12.9 µs | 30.0 µs | 2.3x | 0 | 134 |
| 复杂表单 | 49.7 µs | 121.1 µs | 2.4x | 3 | 619 |
| 50 项列表 | 112.9 µs | 426.8 µs | 3.8x | 91 | 2,844 |
| 200 项列表 | 509.0 µs | 1,430.6 µs | 2.8x | 391 | 11,244 |
| 500 项列表 | 1,221.2 µs | 3,543.3 µs | 2.9x | 1,479 | 28,044 |
| 条件渲染 | 10.7 µs | 43.5 µs | 4.0x | 0 | 215 |
| 深层嵌套(10层) | 23.8 µs | 69.3 µs | 2.9x | 10 | 404 |
| 表达式密集(50项) | 146.3 µs | 597.6 µs | 4.1x | 199 | 3,824 |
| 网格布局(3×20) | 115.0 µs | 395.2 µs | 3.4x | 60 | 2,684 |

管线开销分解（简单页面）：解析 ≈ 20.8 µs（一次性）、编译 ≈ 3.9 µs（一次性）、完整管线 ≈ 1.96 ms（含 ui.Tester 初始化）。

**结论**：瓶颈不在解析/编译（一次性开销），而在**每帧渲染管线的重复劳动**——
DSL 每帧 allocs 约为原生的 20~100 倍，说明大量对象在本可复用的情况下被反复创建。

### 全管线基准（`dsl.Load` + ViewModel，覆盖动态路径）

> 测试文件：`dsl/benchmark_full_pipeline_test.go`
> 与上表的区别：走完整 `Load → Parse → Compile → Render` 管线，含表达式求值、v-for、v-model、事件绑定。

| 场景 | 耗时 (ns/op) | 内存 (B/op) | allocs/op |
|------|---:|---:|---:|
| **静态页面** | 41,630 | 10.4 KB | 127 |
| **表达式求值** (6 个动态属性) | 43,601 | 13.0 KB | 161 |
| **v-for 静态列表** (50 项) | 516,323 | 219 KB | 2,843 |
| **v-for 动态列表** (100 项，结构体) | 1,042,638 | 441 KB | 6,040 |
| **v-for 大列表** (200 项) | 1,875,052 | 866 KB | 11,248 |
| **v-model 表单** (4 个绑定) | 117,306 | 24.6 KB | 286 |
| **事件处理** (3 个 @click) | 33,617 | 10.9 KB | 136 |
| **数据变化帧** (3 个动态属性) | 184,978 | 11.4 KB | 168 |
| **复杂表单** (多组件组合) | 147,875 | 50.3 KB | 594 |
| **条件渲染** (v-if/v-else-if) | 28,979 | 9.9 KB | 117 |
| **深层嵌套** (10 层) | 79,208 | 33.3 KB | 373 |
| **仅加载** (解析+编译) | 232,462 | 173 KB | 1,838 |
| **覆盖层** (单节点 SetProp) | 21,309 | 7.5 KB | 86 |
| **覆盖层** (50 节点 SetProp) | 209,905 | 95.6 KB | 998 |
| **列表增长/收缩** (0→100→0) | 1,247,770 | 416 KB | 5,353 |

**对照实验**（同一页面，有/无覆盖层）：

| 条件 | 耗时 (ns/op) | allocs/op |
|------|---:|---:|
| Static（无覆盖） | 22,473 | 86 |
| WithOverride（1 节点 SetProp） | 24,294 | 86 |
| **开销增幅** | **+8.1%** | **0** |

**对照实验**（同一页面，静止帧 vs 数据变化帧）：

| 条件 | 耗时 (ns/op) | allocs/op |
|------|---:|---:|
| StaticFrame（数据不变） | 29,388 | 100 |
| DataChangeFrame（每帧改 3 个属性） | 212,029 | 168 |
| **开销增幅** | **+621%** | **+68%** |

**全管线关键发现**：

1. **表达式开销低**：静态页面 41.6µs → 加 6 个表达式 43.6µs（+4.8%），表达式求值本身不是瓶颈
2. **v-for 是主要开销来源**：50 项 516µs、100 项 1.04ms、200 项 1.88ms，近似线性增长
3. **数据变化帧开销显著**：比静止帧贵 6~7 倍，因为 v-model 回写 + 表达式重算 + 可能的结构变化
4. **覆盖层开销可控**：单节点 SetProp 仅增加 8%，说明覆盖层慢路径设计合理
5. **加载开销**：解析+编译 232µs，相对每帧渲染（41µs~1.88ms）是一次性成本，第 2 帧起摊薄
6. **60fps 目标**：16.6ms/帧，最重场景（200 项列表）1.88ms 仍有 8.8x 余量

## 2. 热点分析

每个 DSL 节点每帧都要走 `renderNode → renderByTag → renderSpec` 路径。
逐项列出 `renderSpec`（`internal/render/render.go:442`）的每帧开销：

| # | 开销 | 位置 | 性质 |
|---|------|------|------|
| H1 | `specPropSet` map 每节点每帧重建 | render.go:444-447 | **纯浪费**：Spec 注册后不可变 |
| H2 | `specPropType` 对每个属性线性扫描 `spec.Props` | render.go:649-658 | **纯浪费**：O(属性数×声明数)，可预建 map |
| H3 | `evalProps` 每节点每帧新建 props map | render.go:621-646 | **大部分浪费**：静态属性值加载期已转换（`Attr.Converted`），但 map 仍每帧重建 |
| H4 | 静态颜色每帧重新解析 hex 字符串 | theme.go:122 `staticColor` | **纯浪费**：`#rrggbb` 解析结果恒定 |
| H5 | `Models`/`Events` map 无条件分配 | render.go:452-453 | **浪费**：绝大多数节点无 v-model、无事件 |
| H6 | `WithScope`/`SVG` 等服务闭包每节点分配 | render.go:551-578 | **浪费**：只捕获 `r`，与节点无关，可全局复用 |
| H7 | `Emit` 闭包 + `captureScope` 无条件执行 | render.go:538-548 | **浪费**：无事件节点不需要 |
| H8 | `ext.Node` 本体每节点堆分配 | render.go:449 | 可池化（需生命周期分析） |
| H9 | `ClearIDRegistry` 每帧新建 4 个 map | render_handle.go:265-281 | **浪费**：可 `clear()` 复用 |
| H10 | `RegisterID` 每帧每 ID 新建 Handle + values map | render_handle.go:297-307 | **浪费**：Handle 可跨帧复用 |
| H11 | 指纹逐字节累加（含静态标签/文本） | render.go:225-233 | 部分浪费：静态内容哈希可编译期预计算 |
| H12 | `toSlice` 把 `[]string`/`[]int` 转 `[]any` | render_eval.go:198-229 | v-for 每帧分配中间切片 |
| H13 | `GetVar` 内置函数每次访问包装新闭包 | render_eval.go:81 | 小额浪费 |

500 项列表场景：1500+ 节点 × (H1~H7) ≈ 28,044 次分配、2.1 MB/帧，与实测吻合。

## 3. 优化方案

### P0：消除每帧冗余分配（低风险、高收益，优先实施）

> ✅ **P0 全部完成**：静态属性缓存 + Spec 元数据预计算 + 惰性分配 + 服务闭包提升。

### P1：编译期优化 + 表达式层微优化

> ✅ **P1-1 静态子树标记**：编译期标记 `IsStatic` / `IsSubtreeStatic`，静态子树走快速渲染路径。
> ✅ **P1-2 v-for 类型化迭代**：避免 `toSlice` 的中间切片分配。
> ✅ **P1-3 表达式常量折叠**：编译期折叠纯常量子表达式（`1+2`、`'a'+'b'`、`true?'x':'y'`），伪动态属性自动转静态。

### P2：微优化 + 原型评估

> ✅ **P2-1 v-for ID 生成优化**：用 `strconv.Itoa` 代替 `fmt.Sprintf`，减少字符串分配。
> ✅ **P2-2 Spec.SlotSet 预计算**：在 `ext.Define` / `ext.Override` / `schema.FromSpec` 时预计算 slot 集合，避免每次 `renderSpec` 都创建新 map。
> ✅ **P2-4 Spec.PropTypes 预计算**：在 `ext.Define` / `ext.Override` / `schema.FromSpec` 时预计算属性类型映射，`specPropType` 从 O(n) 线性扫描优化为 O(1) 哈希查找。
> ❌ **P2-3 表达式依赖追踪**：评估后放弃，依赖检查开销超过直接求值。

### P0 + P1 + P2 实施结果（已合并）

**改动文件**：
- `internal/render/render_types.go`：`Node` 新增 `StaticProps`、`DynamicAttrs`、`propsCache`、`hasOverride`、`IsStatic`、`IsSubtreeStatic`
- `internal/render/render.go`：
  - `Renderer` 新增 `svcWithScope`、`svcSVG`、`specPropSetCache` 预建服务
  - `evalProps` 改为缓存优先逻辑
  - `renderSpec` 惰性分配 Models/Events，服务闭包提升，使用预计算的 `spec.SlotSet`
  - `renderNode` 添加 `IsSubtreeStatic` 快速路径
  - `renderVFor` 类型化迭代（P1-2），提取 `renderVForItem`
  - `renderVForItem` 用 `strconv.Itoa` 代替 `fmt.Sprintf`（P2-1）
  - `specPropType` 使用预计算的 `spec.PropTypes` 映射（P2-4）
  - 新增 `getSpecPropSet` 方法（Spec 属性集合缓存）
- `dsl/compile.go`：编译期分拣静态/动态属性，静态属性预求值；计算 `IsStatic` / `IsSubtreeStatic` 标记；P1-3 检测折叠后的常量表达式并转为静态
- `internal/render/render_handle.go`：`SetProp` 时标记 `node.hasOverride = true`
- `internal/expr/expr.go`：P1-3 常量折叠（`foldConstants`），新增 `ConstExpr` 接口、`HasMemberAccess` 函数
- `dsl/ext/ext.go`：
  - P2-2 在 `Define` / `Override` 中预计算 `SlotSet`
  - P2-4 在 `Define` / `Override` 中预计算 `PropTypes`
- `internal/schema/schema.go`：
  - P2-2 在 `FromSpec` 中确保 `SlotSet` 已设置
  - P2-4 在 `FromSpec` 中确保 `PropTypes` 已设置

**性能改善（count=5 实测，取中位数）**：

> **注**：ns/op 受系统环境（CPU 调度、GC、后台进程）影响波动较大，且基线与优化后数据可能在不同机器/Go 版本下采集，因此 ns/op 对比仅供参考。
> **B/op 和 allocs/op 是确定性的**，不受系统噪声影响，是衡量优化效果的核心指标。

### 内存与分配优化（确定性指标）

| 场景 | 基线 B/op | 优化后 B/op | **内存降幅** | 基线 allocs | 优化后 allocs | **allocs 降幅** |
|------|---:|---:|---:|---:|---:|---:|
| 静态页面 | 10,448 | 2,360 | **-77%** | 127 | 52 | **-59%** |
| 表达式求值 | 13,046 | 2,865 | **-78%** | 161 | 78 | **-52%** |
| v-for 50 项 | 218,963 | 46,325 | **-79%** | 2,843 | 1,070 | **-62%** |
| v-for 100 项 (动态) | 441,058 | 99,788 | **-77%** | 6,043 | 2,517 | **-58%** |
| v-for 200 项 (大列表) | 866,383 | 183,252 | **-79%** | 11,248 | 4,225 | **-62%** |
| v-model 表单 | 24,604 | 6,428 | **-74%** | 286 | 130 | **-55%** |
| 事件处理 | 10,909 | 3,346 | **-69%** | 136 | 66 | **-51%** |
| 数据变化帧 | 11,424 | 4,931 | **-57%** | 168 | 116 | **-31%** |
| 复杂表单 | 50,273 | 11,473 | **-77%** | 594 | 239 | **-60%** |
| 条件渲染 | 9,944 | 2,080 | **-79%** | 117 | 49 | **-58%** |
| 深层嵌套 | 33,344 | 6,392 | **-81%** | 373 | 142 | **-62%** |
| 仅加载 (解析+编译) | 175,732 | 175,732 | **0%** | 1,858 | 1,858 | **0%** |
| 覆盖层 (1节点) | 7,536 | 2,736 | **-64%** | 86 | 43 | **-50%** |
| 覆盖层 (50节点) | 95,584 | 33,352 | **-65%** | 998 | 487 | **-51%** |
| 静止帧 (对照) | 8,372 | 1,865 | **-78%** | 100 | 47 | **-53%** |
| 数据变化帧 (对照) | — | 4,672 | — | 168 | 111 | **-34%** |
| 列表增长/收缩 | 416,014 | 92,427 | **-78%** | 5,353 | 1,990 | **-63%** |

### 汇总

| 指标 | 平均降幅 | 范围 |
|------|---:|---:|
| **内存分配 (B/op)** | **-74%** | -57% ~ -81% |
| **分配次数 (allocs/op)** | **-55%** | -31% ~ -63% |

> "仅加载"场景无变化，因为优化仅针对渲染期，不影响解析/编译。
> "数据变化帧"降幅较低（-31%/-34%），因为动态属性每帧必须重新求值，优化空间有限。

**功能验证**：全部测试通过（`go test ./...` 全绿）。

#### P0-1 Spec 元数据预计算（解决 H1、H2）

在 `schema.FromSpec` / `Registry.Register` 时一次性构建：

```go
// internal/schema/schema.go
type Component struct {
    // ...现有字段...
    propTypes map[string]ext.PropType // 属性名 → 类型（注册期构建）
    propSet   map[string]bool         // Spec 已声明属性集合（供 SetSpecProps 直接引用）
}
```

- `renderSpec` 中删除每帧构建 `specPropSet` 的循环，直接 `en.SetSpecProps(comp.propSet)`。
- `specPropType(spec, name)` 改为查 `comp.propTypes`，O(1)。
- `ext.Node.SetSpecProps` 只读使用该 map，无写入，共享安全。

**预期收益**：每节点省 1 次 map 分配（按钮类组件 Spec 声明 20~30 个属性，map 不小）+ 消除 O(n×m) 扫描。
**风险**：低。需确认无代码在渲染期修改 `Spec.Props`（`Override` 是加载期行为，注册后不可变）。

#### P0-2 静态属性缓存（解决 H3、H4，收益最大）

编译期把节点属性分为静态/动态两组，静态组在加载期求值一次：

```go
// internal/render/render_types.go
type Node struct {
    // ...现有字段...
    staticProps map[string]any // 编译期预求值的静态属性（含颜色）
    dynamicAttrs []*Attr       // 仅动态属性（含 :绑定），编译期分拣
    propsCache  map[string]any // 帧间复用的 props map（惰性创建）
    hasOverride bool           // 运行时由 overrides 表标记
}
```

帧内策略：

```go
func (r *Renderer) evalProps(n *Node, comp *schema.Component) map[string]any {
    // 纯静态节点：直接返回缓存 map，零分配
    if len(n.dynamicAttrs) == 0 && !n.hasOverride {
        return n.staticProps
    }
    // 含动态属性：复用 propsCache，只覆盖动态键
    if n.propsCache == nil {
        n.propsCache = make(map[string]any, len(n.staticProps)+len(n.dynamicAttrs))
        for k, v := range n.staticProps { n.propsCache[k] = v }
    }
    for _, a := range n.dynamicAttrs { /* 求值并写入 propsCache */ }
    // 有覆盖层时走 copy-on-write，避免污染缓存
    ...
}
```

配套改动：
- **颜色预解析**：编译期对 `#hex`/`transparent` 直接算出 `ui.Color` 存入 `staticProps`；
  主题色名（`accent` 等）依赖运行期主题，保留每帧解析，但按 `theme 指针 + 色名` 做小缓存（主题切换时失效）。
- **覆盖层兼容**：`overrides[id]` 存在时该节点走"复制静态 map + 应用覆盖"的慢路径，保证 `Handle.SetProp` 语义不变。
- **Handle.props 语义**：`RegisterID` 保存的 props 指向复用 map，值随帧更新，与现有"上一帧已求值"语义兼容（实际更新鲜）。

**预期收益**：基准场景全部为静态 UI，props map 分配从每节点每帧 1 次降为 0；
500 项列表预计减少 ~6,000 次分配/帧（占总分配 20%+），CPU 下降 25%~40%。
**风险**：中。需保证 Spec.Render 不持有并跨帧修改 Props map（现有扩展均为只读）；
动态键删除场景（覆盖层 ClearProp）需回退静态值，用例测试覆盖。

#### P0-3 惰性分配与服务闭包提升（解决 H5、H6、H7）

```go
// renderSpec 内：
// 1) Models/Events 按需分配
if len(spec.Models) > 0 { en.Models = make(...) }   // 否则保持 nil（读 nil map 安全）
if hasEvents { en.Events = make(...) }

// 2) 服务闭包在 New() 时构建一次，挂在 Renderer 上
type Renderer struct {
    // ...
    svcWithScope func(map[string]any, func())
    svcSVG       func(string, string) *ui.SVG
}
// renderSpec 内直接赋值：en.WithScope = r.svcWithScope（无每节点闭包分配）

// 3) Emit 与 captureScope 仅在有事件时执行
if hasEvents {
    captured := r.captureScope()
    en.Emit = func(...) { ... }
} else {
    en.Emit = r.noopEmit // 预建空实现，防扩展误调用 panic
}
```

注意：`en.Children` 闭包捕获节点与 ctx，无法直接提升，保留（P2 池化时一并处理）。
`Bitmap/Handle/ListState/FieldPtr/Var` 已是方法值，确认赋值不产生额外包装。

**预期收益**：每节点省 2~4 次闭包分配 + 2 次 map 分配；无事件节点（列表项占多数）收益显著。
**风险**：低。`Events` 为 nil 时扩展侧 `n.Events[x]` 读取安全；需 grep 确认无 `range n.Events` 外的写入。

#### P0-4 ID 注册表跨帧复用（解决 H9、H10）

```go
func (r *Renderer) ClearIDRegistry() {
    // 用 exists 标记代替重建：Handle 保留，帧首统一置 false
    for _, h := range r.idRegistry { h.exists = false }
    clear(r.idDuplicates)
    // idByView 的内层 set 同样 clear 复用
    // prevFrameIDs 改为遍历 idRegistry 检查 exists，省去独立 map
}
```

- `RegisterID` 命中已有 Handle 时复位 `exists=true` 并更新 node/props，不再新建。
- 覆盖层清理逻辑改用"连续两帧未出现"计数，替代 `prevFrameIDs` map。
- map 用 Go 1.21+ `clear()` 复用底层桶，避免每帧 4 次 map 分配。

**预期收益**：每帧省 4 次 map 分配；带 ID 的界面每 ID 省 2 次分配/帧。
**风险**：低~中。`Find` 回退路径与抖动保护逻辑需同步调整，回归 `component_id_test.go`。

### P1：结构性优化（中风险，P0 验收后实施）

#### P1-1 静态子树标记 + 指纹预计算（解决 H11，放大 P0 收益）

编译期为每个节点计算标志位：

```go
type Node struct {
    // ...
    flags nodeFlags // bitStatic（无表达式/指令/事件/动态ID）| bitSubtreeStatic（整棵子树静态）
    tagHash  uint64 // 编译期预计算的标签指纹
    textHash uint64 // 静态文本指纹（无插值时）
}
```

- `bitSubtreeStatic` 子树：渲染时跳过 v-if/v-for/ID/事件检查的逐项判断，走精简循环。
- 指纹收集：静态节点直接 `fingerprintAdd(n.tagHash ^ n.textHash)`，不再逐字节遍历；
  仅动态内容（插值结果、v-for 长度）每帧累加。auto-height 测量语义不变。
- 非 auto-height 视图 `fingerprintActive=false`，现有门控保留。

**预期收益**：深层嵌套/大列表场景 CPU 再降 10%~20%。
**风险**：中。标志位必须在编译期保守计算（任何表达式、指令、动态 ID、事件、模板组件都打破静态性），
漏判会导致覆盖层/Find 失效——用现有回归测试 + 新增静态子树专项测试兜底。

#### P1-2 v-for 类型化迭代（解决 H12）

`renderVFor` 内按类型直接迭代，避免 `toSlice` 的 `[]any` 中间切片：

```go
switch items := val.(type) {
case []string:
    for i, item := range items { r.renderVForItem(c, n, item, i) }
case []int:
    ...
default:
    // 回退现有 toSlice 路径
}
```

装箱（`any(item)`）仍不可避免，但省去整块中间切片分配与二次遍历。
**预期收益**：v-for 场景每帧省 1 次 O(n) 分配；500 项动态列表约省 4 KB/帧 + 一次遍历。
**风险**：低。注意 `MockItems` 预览路径保留。

#### P1-3 表达式层微优化（解决 H13）

- 编译期常量折叠：纯字面量运算（`1+2+3`、字符串拼接）折叠为 `literalExpr`。
- `GetVar` 内置函数引用：预建 `func(...any)(any,error)` 包装存入 `builtinFuncs` 旁的引用表，
  消除 render_eval.go:81 每次访问的闭包分配。
- `resolveText` 多插值路径：用 `strings.Builder` 按占位符切分顺序拼接，替代多次 `strings.Replace`（O(n×m) → O(n)）。

**预期收益**：表达式密集场景 CPU 降 5%~15%。
**风险**：低。常量折叠须排除含标识符/函数调用的表达式。

### P2：架构级优化（高风险，先做原型评估）

#### P2-1 ext.Node 对象池（解决 H8）

生命周期约束：
- `en.Props` 被 `Handle.props` 持有（P0-2 后指向节点缓存 map，与 en 解耦 ✅）；
- `en.Emit`/`en.Children` 可能被 ui 控件闭包持有到帧后（事件回调）❌。

方案：仅对**无事件、无 ID** 的节点启用 `sync.Pool`；`renderSpec` 返回前若节点被保留
（扩展调用了 `en.Handle` 等）则不回收。或采用帧 arena：渲染期从预分配数组取节点，
帧末整体复位，保留型节点自动"逃逸"到堆。
**预期收益**：每节点省 1 次堆分配（~15% allocs）。
**风险**：高。需要完整的逃逸分析 + 扩展库审计，建议 P0/P1 完成后按 profiling 数据决定是否值得。

#### P2-2 编译期代码生成（closure tree）

把节点树在加载期编译为原生风格的闭包链（每个节点一个 `func(c *ui.Context)`），
运行期不再走"查注册表 → 求值属性 map → 分发"的通用解释路径，
静态子树直接固化为 ui 调用序列，动态部分只留表达式求值点。
**预期收益**：理论上可逼近原生性能（1.1x~1.3x），是 DSL 性能的根本解。
**风险**：高。工作量大（相当于第二套编译后端），v-model/事件/作用域/模板组件都需重新映射；
建议先对"纯静态子树"做原型验证收益，再决定是否全量推进。

#### P2-3 依赖追踪增量求值（已评估，不实施）

为每个表达式记录依赖的 ViewModel 字段，字段版本号变化时才重新求值，
否则复用上一帧结果。

**评估结论**：❌ 依赖检查的开销超过直接求值，得不偿失。

**尝试内容**：
- 在 `Attr` 中添加 `Deps` 字段存储依赖变量
- 编译期调用 `expr.Refs` 提取依赖
- 渲染期检查依赖是否变化，未变则跳过求值

**性能数据**：
- StaticFrame: 15k → 60k ns/op (**-300%**)
- DataChange: 148k → 900k ns/op (**-500%**)

**失败原因**：
1. 依赖检查需要调用 `GetVar` 获取每个依赖变量的当前值
2. 需要调用 `valuesEqual` 比较值是否变化
3. 这些开销对于简单表达式来说超过了直接求值的开销

**结论**：P0+P1 的静态属性缓存已经足够高效，动态属性的求值开销相对较小。在当前架构下，依赖追踪得不偿失。

## 4. 预期收益汇总

| 阶段 | 措施 | 预计耗时比（DSL/原生） | 预计 allocs 降幅 |
|------|------|---:|---:|
| 基线 | — | 2.3x ~ 4.1x | — |
| P0 完成 | 元数据预计算 + 静态缓存 + 惰性分配 + ID 复用 | 1.5x ~ 2.2x | 70% ~ 85% |
| P1 完成 | 静态子树 + 指纹预计算 + v-for 快路径 | 1.3x ~ 1.8x | 85% ~ 92% |
| P2-2 原型 | 静态子树代码生成 | 1.1x ~ 1.4x（静态场景） | >95%（静态场景） |

## 5. 实施路线与验收

### 阶段划分

1. **阶段一（P0-1 → P0-3 → P0-2 → P0-4）** ✅ 已完成
   按风险从低到高推进；P0-2 改动面最大，放在 P0-1/P0-3 验证通过后。
   每项独立提交，独立跑基准与回归。
2. **阶段二（P1-1 → P1-2 → P1-3）** ✅ 已完成
   依赖阶段一的静态属性分拣结果（`dynamicAttrs`）。
3. **阶段三（P2 微优化 + 原型评估）** ✅ 已完成
   P2-1/P2-2 已实施，P2-3 评估后放弃。

### 验收标准

- 功能：`go test ./...` 全绿，重点回归：
  - `internal/render/`（渲染语义、v-model 回写、ID/Find、auto-height、模板组件、作用域）
  - `dsl/component_id_test.go`、`dsl/auto_height_change_test.go`
  - `examples/example_test.go`（真实文档管线）
- 性能：`benchstat` 对比 P0 前后，目标见第 4 节；任何场景不得劣化 >5%。
- 内存：`-benchmem` allocs/op 达到降幅目标；`go test -gcflags=-m` 抽查逃逸变化。

### 测量方法

```bash
# 基线留存（优化前）
go test -bench="Benchmark(Native|DSL)_" -benchmem -count=5 ./internal/render/ > bench_before.txt

# 优化后对比
go test -bench="Benchmark(Native|DSL)_" -benchmem -count=5 ./internal/render/ > bench_after.txt
benchstat bench_before.txt bench_after.txt

# CPU / 内存 profiling（以 500 项列表为例）
go test -bench="BenchmarkDSL_List500" -benchtime=3s -cpuprofile=cpu.out -memprofile=mem.out ./internal/render/
go tool pprof -http=:8080 cpu.out
```

### 测量盲区与补充

~~现有基准的 `convertNode` 是简化编译（不编译表达式、不解析 v-model），
**动态路径（表达式求值、v-model 回写、v-for）未被充分覆盖**。实施前需补充：~~

✅ 已补充：`dsl/benchmark_full_pipeline_test.go` 基于 `dsl.Load` + 真实 ViewModel 的全管线基准，覆盖：

1. ✅ 表达式求值（动态属性、三元运算、算术运算）
2. ✅ v-for 列表（静态 50 项、动态 100 项结构体、大列表 200 项）
3. ✅ v-model 绑定（text-input、number-input、checkbox）
4. ✅ 事件处理（@click）
5. ✅ 数据变化帧 vs 静止帧对照实验
6. ✅ 覆盖层（Handle.SetProp）单节点与多节点场景
7. ✅ 列表增长/收缩场景（0→100→0 循环）

## 6. 风险清单

| 风险 | 影响 | 缓解 |
|------|------|------|
| 静态 props map 被扩展跨帧持有/修改 | 数据串帧 | 审计全部 `ext.Spec.Render` 实现；约定 Props 只读；必要时对注册扩展做写检测（debug 模式） |
| 静态子树误判（漏掉动态依赖） | 覆盖层/Find/事件失效 | 编译期保守标记 + 回归测试 + 预览模式对照 |
| Handle 复用后 exists 语义变化 | Find 抖动保护行为改变 | 保留"连续两帧"判定逻辑，专项测试 |
| 闭包提升后作用域捕获错误 | 事件在错误作用域求值 | Emit 仍按节点捕获（仅在有事件时），服务闭包不含作用域 |
| 主题色缓存失效不及时 | 主题切换后颜色残留 | 缓存键含 theme 指针，`r.theme` 变化即重建 |
