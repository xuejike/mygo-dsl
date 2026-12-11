package dsl

import (
	"fmt"
	"reflect"

	"github.com/xuejike/mygo-dsl/internal/reflectcall"
	"github.com/xuejike/mygo-dsl/internal/render"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// compositeResolver 组合 ViewModel 和 Host 的 resolver。
type compositeResolver struct {
	vm        *viewmodel.Binding
	host      *Host
	runOnMain func(func()) // 主线程钩子，Load 期注入；nil 时原地执行（D3）
}

func (c *compositeResolver) GetVar(name string) (any, bool) {
	// 先查 ViewModel
	if val, ok := c.vm.GetVar(name); ok {
		return val, true
	}
	// 再查 Host 变量
	c.host.mu.RLock()
	val, ok := c.host.vars[name]
	c.host.mu.RUnlock()
	if ok {
		return val, true
	}
	return nil, false
}

func (c *compositeResolver) GetField(name string) any {
	if field, ok := c.vm.Fields[name]; ok {
		fv := field.Value
		// 指针字段（如 Query *string 直连宿主状态）直接返回指针本身
		if fv.Kind() == reflect.Ptr {
			if fv.IsNil() {
				return nil
			}
			return fv.Interface()
		}
		if fv.CanAddr() {
			return fv.Addr().Interface()
		}
	}
	return nil
}

func (c *compositeResolver) CallFunc(name string, args []any) (any, error) {
	// 先查 ViewModel
	if fn, ok := c.vm.Functions[name]; ok {
		return callMethod(name, fn.Method, args)
	}
	// 再查 Host 函数
	c.host.mu.RLock()
	fn, ok := c.host.functions[name]
	c.host.mu.RUnlock()
	if ok {
		return fn(args)
	}
	return c.vm.CallFunc(name, args)
}

func (c *compositeResolver) CallAction(name string, args []any) error {
	// 特殊处理 toggle 动作：读改写整体经 RunOnMain 提交到 UI 线程（D3）
	if name == "toggle" && len(args) == 1 {
		fieldName, ok := args[0].(string)
		if !ok {
			return fmt.Errorf("toggle() 参数必须是字符串")
		}
		field, ok := c.vm.Fields[fieldName]
		if !ok || field.Type.Kind() != reflect.Bool {
			return fmt.Errorf("toggle() 目标字段 %q 不存在或不是布尔类型", fieldName)
		}
		// 读改写整体提交到 UI 线程；钩子为 nil 时原地执行（无头/测试退化）
		doToggle := func() {
			current := field.Value.Bool()
			field.Value.SetBool(!current)
		}
		if c.runOnMain != nil {
			c.runOnMain(doToggle)
		} else {
			doToggle()
		}
		return nil
	}

	// 先查 ViewModel
	if act, ok := c.vm.Actions[name]; ok {
		_, err := callMethod(name, act.Method, args)
		return err
	}
	// 再查 Host 动作
	c.host.mu.RLock()
	fn, ok := c.host.actions[name]
	c.host.mu.RUnlock()
	if ok {
		return fn(args)
	}
	return c.vm.CallAction(name, args)
}

func (c *compositeResolver) SetField(name string, val any) error {
	return c.vm.SetField(name, val)
}

// errorType 缓存 error 接口类型，避免每次调用反射构造。
var errorType = reflect.TypeOf((*error)(nil)).Elem()

func callMethod(name string, method reflect.Value, args []any) (any, error) {
	return reflectcall.Call(name, method, args)
}

// componentVMResolver 模板组件独立 ViewModel 的 resolver（WithComponentViewModel）。
// 嵌入的 Resolver 负责实际取值/调用；Owns 决定名字是否归本组件，不归则由渲染器回落外层。
type componentVMResolver struct {
	render.Resolver
	vm *viewmodel.Binding
}

// Owns 报告名字是否为本组件 ViewModel 的字段、函数或动作。
func (c *componentVMResolver) Owns(name string) bool {
	if _, ok := c.vm.Fields[name]; ok {
		return true
	}
	if _, ok := c.vm.Functions[name]; ok {
		return true
	}
	_, ok := c.vm.Actions[name]
	return ok
}

// GetField 返回本组件 ViewModel 字段的指针（v-model 用）。
func (c *componentVMResolver) GetField(name string) any {
	field, ok := c.vm.Fields[name]
	if !ok {
		return nil
	}
	fv := field.Value
	if fv.Kind() == reflect.Ptr {
		if fv.IsNil() {
			return nil
		}
		return fv.Interface()
	}
	if fv.CanAddr() {
		return fv.Addr().Interface()
	}
	return nil
}
