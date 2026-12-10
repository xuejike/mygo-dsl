package dsl

import (
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/render"
)

// Resolver 提供渲染时的标识符解析。
// 这是 render.Resolver 的公开别名，供宿主扩展使用。
type Resolver = render.Resolver

// ResolverContext 提供表达式求值上下文。
// 这是 expr.Context 的公开别名。
type ResolverContext = expr.Context

// MockResolver 是用于测试的 Mock Resolver 实现。
type MockResolver struct {
	vars      map[string]any
	fields    map[string]any
	actions   map[string]func(args []any) error
	functions map[string]func(args []any) (any, error)
}

// NewMockResolver 创建一个新的 Mock Resolver。
func NewMockResolver() *MockResolver {
	return &MockResolver{
		vars:      make(map[string]any),
		fields:    make(map[string]any),
		actions:   make(map[string]func(args []any) error),
		functions: make(map[string]func(args []any) (any, error)),
	}
}

// GetVar 获取变量值。
func (m *MockResolver) GetVar(name string) (any, bool) {
	if val, ok := m.vars[name]; ok {
		return val, true
	}
	if val, ok := m.fields[name]; ok {
		return val, true
	}
	return nil, false
}

// CallFunc 调用函数。
func (m *MockResolver) CallFunc(name string, args []any) (any, error) {
	if fn, ok := m.functions[name]; ok {
		return fn(args)
	}
	return nil, nil
}

// CallAction 调用动作。
func (m *MockResolver) CallAction(name string, args []any) error {
	if fn, ok := m.actions[name]; ok {
		return fn(args)
	}
	return nil
}

// SetField 设置字段值。
func (m *MockResolver) SetField(name string, val any) error {
	m.fields[name] = val
	return nil
}

// SetVar 设置变量值（测试用）。
func (m *MockResolver) SetVar(name string, val any) {
	m.vars[name] = val
}

// SetAction 设置动作（测试用）。
func (m *MockResolver) SetAction(name string, fn func(args []any) error) {
	m.actions[name] = fn
}

// SetFunction 设置函数（测试用）。
func (m *MockResolver) SetFunction(name string, fn func(args []any) (any, error)) {
	m.functions[name] = fn
}

// ChangeNotifier 提供变更通知接口。
// 当字段通过 SetField 修改时，会触发 On<FieldName>Changed 回调。
type ChangeNotifier interface {
	// Changed 标记指定字段已变更，应在帧结束时触发回调。
	Changed(fieldName string)
}

// ChangeTracker 跟踪字段变更并在帧结束时触发回调。
type ChangeTracker struct {
	changedFields map[string]bool
}

// NewChangeTracker 创建一个新的变更跟踪器。
func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{
		changedFields: make(map[string]bool),
	}
}

// Changed 标记指定字段已变更。
func (t *ChangeTracker) Changed(fieldName string) {
	t.changedFields[fieldName] = true
}

// HasChanges 检查是否有字段变更。
func (t *ChangeTracker) HasChanges() bool {
	return len(t.changedFields) > 0
}

// Reset 重置变更跟踪器。
func (t *ChangeTracker) Reset() {
	t.changedFields = make(map[string]bool)
}

// ChangedFields 返回已变更的字段列表。
func (t *ChangeTracker) ChangedFields() []string {
	var fields []string
	for field := range t.changedFields {
		fields = append(fields, field)
	}
	return fields
}
