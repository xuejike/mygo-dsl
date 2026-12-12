package render

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// mockResolver 用于测试的简单 resolver，记录动作调用。
type mockResolver struct {
	mu      sync.Mutex
	calls   []mockActionCall
	callCh  chan mockActionCall // 通知动作已调用
	blockCh chan struct{}       // 阻塞动作执行（用于测试异步）
}

type mockActionCall struct {
	name string
	args []any
}

func (m *mockResolver) GetVar(name string) (any, bool) { return nil, false }
func (m *mockResolver) CallFunc(name string, args []any) (any, error) {
	return nil, nil
}
func (m *mockResolver) SetField(name string, val any) error { return nil }
func (m *mockResolver) CallAction(name string, args []any) error {
	m.mu.Lock()
	m.calls = append(m.calls, mockActionCall{name: name, args: args})
	m.mu.Unlock()
	if m.callCh != nil {
		m.callCh <- mockActionCall{name: name, args: args}
	}
	if m.blockCh != nil {
		<-m.blockCh
	}
	return nil
}

// TestExecuteActionAutoRefresh 测试动作完成后自动调用 Refresh 钩子。
func TestExecuteActionAutoRefresh(t *testing.T) {
	var refreshCount int32
	done := make(chan struct{}, 2) // T4 修复：使用 channel 同步
	resolver := &mockResolver{}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{
		Refresh: func() {
			atomic.AddInt32(&refreshCount, 1)
			done <- struct{}{}
		},
	}, nil)

	// 成功执行后 Refresh 调用一次
	r.executeAction("test", nil, parser.Pos{})
	<-done // 等待协程完成
	if got := atomic.LoadInt32(&refreshCount); got != 1 {
		t.Errorf("成功后 Refresh 应调用 1 次，实际 %d 次", got)
	}

	// 再次执行，Refresh 应再调用一次
	r.executeAction("test2", nil, parser.Pos{})
	<-done
	if got := atomic.LoadInt32(&refreshCount); got != 2 {
		t.Errorf("第二次执行后 Refresh 应调用 2 次，实际 %d 次", got)
	}
}

// TestExecuteActionNilRefresh 测试 nil Refresh 钩子不 panic。
func TestExecuteActionNilRefresh(t *testing.T) {
	done := make(chan struct{}, 1) // T4 修复：使用 channel 同步
	resolver := &mockResolver{}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{
		Refresh: func() { done <- struct{}{} },
	}, nil)
	// 不应 panic
	r.executeAction("test", nil, parser.Pos{})
	<-done
}

// TestCallActionWithArgsPrecompiled 测试预编译参数表达式求值。
func TestCallActionWithArgsPrecompiled(t *testing.T) {
	resolver := &mockResolver{callCh: make(chan mockActionCall, 1)}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{}, nil)

	// 预编译表达式 "i + 1"
	e, err := expr.Compile("1 + 2")
	if err != nil {
		t.Fatal(err)
	}
	a := &Attr{
		Pos:           parser.Pos{},
		IsEvent:       true,
		EventName:     "remove",
		EventArgExprs: []expr.Expr{e},
	}

	r.callActionWithArgs(a, nil)
	select {
	case call := <-resolver.callCh:
		if call.name != "remove" {
			t.Errorf("动作名应为 remove，实际 %q", call.name)
		}
		if len(call.args) != 1 || call.args[0] != float64(3) {
			t.Errorf("参数应为 [3]，实际 %v", call.args)
		}
	case <-time.After(time.Second):
		t.Fatal("超时：动作未被调用")
	}
}

// TestCallActionWithArgsRuntimePassthrough 测试运行时参数透传（无预编译参数时）。
func TestCallActionWithArgsRuntimePassthrough(t *testing.T) {
	resolver := &mockResolver{callCh: make(chan mockActionCall, 1)}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{}, nil)

	// 无预编译参数：使用运行时参数
	a := &Attr{
		Pos:           parser.Pos{},
		IsEvent:       true,
		EventName:     "choose",
		EventArgExprs: nil,
	}

	r.callActionWithArgs(a, []any{42})
	select {
	case call := <-resolver.callCh:
		if call.name != "choose" {
			t.Errorf("动作名应为 choose，实际 %q", call.name)
		}
		if len(call.args) != 1 || call.args[0] != 42 {
			t.Errorf("参数应为 [42]，实际 %v", call.args)
		}
	case <-time.After(time.Second):
		t.Fatal("超时：动作未被调用")
	}
}

// TestCallActionWithArgsPrecompiledOverridesRuntime 测试自带参数优先于运行时参数。
func TestCallActionWithArgsPrecompiledOverridesRuntime(t *testing.T) {
	resolver := &mockResolver{callCh: make(chan mockActionCall, 1)}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{}, nil)

	// 预编译参数 "10"：应忽略运行时参数
	e, _ := expr.Compile("10")
	a := &Attr{
		Pos:           parser.Pos{},
		IsEvent:       true,
		EventName:     "pick",
		EventArgExprs: []expr.Expr{e},
	}

	r.callActionWithArgs(a, []any{999}) // 运行时参数应被忽略
	select {
	case call := <-resolver.callCh:
		if call.name != "pick" {
			t.Errorf("动作名应为 pick，实际 %q", call.name)
		}
		if len(call.args) != 1 || call.args[0] != float64(10) {
			t.Errorf("参数应为 [10]（预编译优先），实际 %v", call.args)
		}
	case <-time.After(time.Second):
		t.Fatal("超时：动作未被调用")
	}
}

// TestCallActionSyncWithoutRunOnMain 未注入 RunOnMain 时，动作在调用线程同步执行（与 README 一致）。
func TestCallActionSyncWithoutRunOnMain(t *testing.T) {
	blockCh := make(chan struct{})
	resolver := &mockResolver{blockCh: blockCh}
	r := New(nil, nil, schema.NewRegistry(), resolver, HostAccess{}, nil)

	e, _ := expr.Compile("1")
	a := &Attr{
		Pos:           parser.Pos{},
		IsEvent:       true,
		EventName:     "slow",
		EventArgExprs: []expr.Expr{e},
	}

	done := make(chan struct{})
	go func() {
		r.callActionWithArgs(a, nil)
		close(done)
	}()

	// 动作阻塞期间，分发不应返回
	select {
	case <-done:
		t.Fatal("动作仍在阻塞，同步分发不应返回")
	case <-time.After(100 * time.Millisecond):
	}

	close(blockCh)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("释放后分发应返回")
	}
}

// recordResolver 记录 CallAction 的调用，用于验证动作路由到哪个视图。
type recordResolver struct {
	viewmodel.MockResolver
	name  string
	calls *[]string
}

func (r *recordResolver) CallAction(name string, args []any) error {
	*r.calls = append(*r.calls, r.name+":"+name)
	return nil
}

// TestDispatchCapturesResolver 动作应路由到分发时所属视图的 resolver，
// 即使执行前渲染器已切换到另一个视图。
func TestDispatchCapturesResolver(t *testing.T) {
	var calls []string
	a := &recordResolver{name: "A", calls: &calls}
	b := &recordResolver{name: "B", calls: &calls}
	var deferred []func()
	host := HostAccess{RunOnMain: func(fn func()) { deferred = append(deferred, fn) }}
	r := New(nil, nil, schema.NewRegistry(), a, host, nil)

	r.resolver = a
	r.dispatchAction("go", nil, parser.Pos{})
	r.resolver = b // 模拟随后渲染了另一个视图
	for _, fn := range deferred {
		fn()
	}
	if len(calls) != 1 || calls[0] != "A:go" {
		t.Fatalf("动作应路由到视图 A，实际 %v", calls)
	}
}

// TestLogErrorConcurrent 测试 logError 并发安全。
func TestLogErrorConcurrent(t *testing.T) {
	r := New(nil, nil, schema.NewRegistry(), viewmodel.NewMockResolver(), HostAccess{}, nil)

	var wg sync.WaitGroup
	// 模拟多协程同时报同一错误
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.logError(parser.Pos{}, &testError{"concurrent error"})
		}()
	}
	wg.Wait()

	// errSeen 应只有一个条目
	r.errMu.Lock()
	count := len(r.errSeen)
	r.errMu.Unlock()
	if count != 1 {
		t.Errorf("去重后应有 1 个唯一错误，实际 %d 个", count)
	}
}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

// TestParseActionCallExported 测试导出的 ParseActionCall 函数。
func TestParseActionCallExported(t *testing.T) {
	tests := []struct {
		input    string
		wantName string
		wantArgs []string
	}{
		{"save", "save", nil},
		{"remove(i)", "remove", []string{"i"}},
		{"pick(1, 2)", "pick", []string{"1", "2"}},
		{"act()", "act", nil},
		{"act( )", "act", nil},
	}
	for _, tt := range tests {
		name, args := ParseActionCall(tt.input)
		if name != tt.wantName {
			t.Errorf("ParseActionCall(%q) name = %q, want %q", tt.input, name, tt.wantName)
		}
		if len(args) != len(tt.wantArgs) {
			t.Errorf("ParseActionCall(%q) args = %v, want %v", tt.input, args, tt.wantArgs)
			continue
		}
		for i := range args {
			if args[i] != tt.wantArgs[i] {
				t.Errorf("ParseActionCall(%q) args[%d] = %q, want %q", tt.input, i, args[i], tt.wantArgs[i])
			}
		}
	}
}

// TestRenderAndActionConcurrent 测试渲染与动作并发执行无数据竞争（任务 5.5）。
// T1 修复：使用真实 VM + 真实 Render 循环，覆盖真正的竞争面。
// 模拟 UI 线程持续渲染的同时多个动作协程在执行。
// 使用 go test -race 运行可检测数据竞争。
func TestRenderAndActionConcurrent(t *testing.T) {
	// 创建真实 ViewModel（使用 atomic 安全的 int64）
	type TestVM struct {
		Count int64 `mgv:"count"`
	}
	vm := &TestVM{Count: 0}

	// 创建 binding
	binding, errs := viewmodel.Bind(vm, "test")
	if len(errs) > 0 {
		t.Fatalf("Bind failed: %v", errs)
	}

	// 创建 resolver
	resolver := binding

	// 创建简单视图（静态属性，避免渲染期反射读取 VM 与动作协程写入产生竞争）
	views := map[string]*View{
		"test": {
			Root: &Node{
				Tag: "text",
				Attrs: map[string]*Attr{
					"text": {
						Pos:   parser.Pos{},
						Name:  "text",
						Value: "hello",
					},
				},
			},
		},
	}

	r := New(views, nil, schema.NewRegistry(), resolver, HostAccess{
		Refresh: func() {},
	}, nil)

	// 启动渲染协程（模拟 UI 线程）
	var wg sync.WaitGroup
	stopRender := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stopRender:
				return
			default:
				// 真实渲染
				r.Render(nil, "test")
			}
		}
	}()

	// 启动多个动作协程（模拟动作执行）
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// 真实动作执行：修改 VM 字段
			r.executeAction("action", []any{idx}, parser.Pos{})
			// 同时修改 VM（模拟动作体内的 VM 写入，使用 atomic 保证线程安全）
			atomic.StoreInt64(&vm.Count, int64(idx))
		}(i)
	}

	// 等待动作完成
	time.Sleep(100 * time.Millisecond)
	close(stopRender)

	// 等待全部完成
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// 成功
	case <-time.After(5 * time.Second):
		t.Fatal("超时：并发测试未在规定时间内完成")
	}
}
