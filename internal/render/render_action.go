package render

import (
	"fmt"
	"strings"

	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
)

// prepareActionArgs 在主线程中对预编译表达式求值（不再做字符串解析或编译）。
// 返回动作名称和已求值的参数列表。
func (r *Renderer) prepareActionArgs(actionName string, argExprs []expr.Expr, pos parser.Pos) (string, []any, bool) {
	var args []any
	for _, e := range argExprs {
		val, err := r.evalExpr(e)
		if err != nil {
			r.logError(pos, err)
			return "", nil, false
		}
		args = append(args, val)
	}
	return actionName, args, true
}

// executeAction 在协程中执行已求值的动作（不访问 scope）。
//
// 协程边界不变量：此函数运行在独立协程中，只允许触碰：
//   - r.resolver（宿主所有，线程安全由宿主保证）
//   - r.logError（内部加锁，线程安全）
//   - r.host.Refresh / r.host.RunOnMain（钩子，线程安全）
//
// 禁止访问渲染器渲染态（scope 栈、idRegistry、overrides、translateCache、
// theme、svgCache 等），参数必须全部以值形式传入。
func (r *Renderer) executeAction(name string, args []any, pos parser.Pos) {
	r.executeActionWith(r.resolver, name, args, pos)
}

// executeActionWith 使用指定 resolver 执行动作。
// resolver 在分发时捕获，避免多视图下执行时读到别的视图的 resolver。
func (r *Renderer) executeActionWith(res Resolver, name string, args []any, pos parser.Pos) {
	// 动作结束（含出错）后自动请求重绘，宿主无需手动刷新
	if r.host.Refresh != nil {
		defer r.host.Refresh()
	}
	// 防止宿主动作 panic 导致整个进程崩溃
	defer func() {
		if rv := recover(); rv != nil {
			r.logError(pos, fmt.Errorf("动作 %q 执行 panic: %v", name, rv))
		}
	}()
	if err := res.CallAction(name, args); err != nil {
		r.logError(pos, err)
	}
}

// callAction 使用预编译的事件数据分发动作。
// actionName 和 argExprs 来自 Attr 或 Shortcut 的加载期预编译字段。
// 默认通过 RunOnMain 投递到主线程执行，避免与渲染读取的数据竞争。
// 宿主若需异步操作，应在动作内部自行开协程并通过 Window.Update 回发布。
func (r *Renderer) callAction(actionName string, argExprs []expr.Expr, pos parser.Pos) {
	// 在主线程中预先求值参数（需要访问 scope）
	name, args, ok := r.prepareActionArgs(actionName, argExprs, pos)
	if !ok {
		return
	}
	// 默认通过 RunOnMain 在主线程执行动作，避免与渲染的数据竞争
	r.dispatchAction(name, args, pos)
}

// callActionWithArgs 分发自带运行时参数的事件（如 @choose 的按钮索引）。
// 使用 Attr 的预编译字段：动作写法自带参数表达式时按表达式求值，忽略事件参数。
func (r *Renderer) callActionWithArgs(a *Attr, runtimeArgs []any) {
	if len(a.EventArgExprs) > 0 {
		// 动作写法自带参数表达式：在 UI 线程求值后分发
		r.callAction(a.EventName, a.EventArgExprs, a.Pos)
		return
	}
	// 无自带参数：使用运行时参数分发
	r.dispatchAction(a.EventName, runtimeArgs, a.Pos)
}

// dispatchAction 将动作投递到主线程执行。
// 若 RunOnMain 可用则经其投递；否则退回协程执行（测试/无头模式）。
func (r *Renderer) dispatchAction(name string, args []any, pos parser.Pos) {
	// 分发时捕获当前视图的 resolver（事件在该视图渲染期间触发）
	res := r.resolver
	if r.host.RunOnMain != nil {
		r.host.RunOnMain(func() {
			r.executeActionWith(res, name, args, pos)
		})
		return
	}
	// 未注入 RunOnMain：与文档一致，在调用线程（UI 线程）同步执行。
	// 需要异步的慢操作应在动作方法内自行开启 goroutine。
	r.executeActionWith(res, name, args, pos)
}

// ParseActionCall 解析动作调用字符串为动作名和参数表达式字符串列表。
// 例如 "remove(i)" -> ("remove", ["i"])，"save" -> ("save", nil)。
func ParseActionCall(action string) (string, []string) {
	idx := strings.Index(action, "(")
	if idx < 0 {
		return action, nil
	}
	name := action[:idx]
	rest := action[idx+1:]
	if len(rest) > 0 && rest[len(rest)-1] == ')' {
		rest = rest[:len(rest)-1]
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return name, nil
	}
	// 简单分割参数（不处理嵌套括号）
	return strings.TrimSpace(name), splitTopLevelArgs(rest)
}

// splitTopLevelArgs 按顶层逗号切分参数，忽略字符串字面量与括号内的逗号。
func splitTopLevelArgs(s string) []string {
	var parts []string
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		switch ch {
		case '"', '\'', '`':
			quote = ch
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(s[start:]))
}
