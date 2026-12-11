// Package reflectcall 提供对 ViewModel 方法的统一反射调用：
// 参数个数与类型校验、数值收窄（含范围检查）、error 返回值提取。
package reflectcall

import (
	"fmt"
	"math"
	"reflect"
)

var errorType = reflect.TypeOf((*error)(nil)).Elem()

// Call 调用 method（已绑定接收者的方法值），args 为表达式求值结果。
// 类型不匹配时返回带参数序号与类型的可读错误，而不是让 reflect.Call panic。
func Call(name string, method reflect.Value, args []any) (any, error) {
	mt := method.Type()
	numIn := mt.NumIn()
	variadic := mt.IsVariadic()

	if !variadic && len(args) != numIn {
		return nil, fmt.Errorf("方法 %s 参数个数不匹配：期望 %d 个，得到 %d 个", name, numIn, len(args))
	}
	if variadic && len(args) < numIn-1 {
		return nil, fmt.Errorf("方法 %s 参数个数不足：至少需要 %d 个，得到 %d 个", name, numIn-1, len(args))
	}

	in := make([]reflect.Value, len(args))
	for i, a := range args {
		var pt reflect.Type
		if variadic && i >= numIn-1 {
			pt = mt.In(numIn - 1).Elem()
		} else {
			pt = mt.In(i)
		}
		v, err := convertArg(a, pt)
		if err != nil {
			return nil, fmt.Errorf("方法 %s 第 %d 个参数：%w", name, i+1, err)
		}
		in[i] = v
	}

	out := method.Call(in)
	if len(out) == 0 {
		return nil, nil
	}
	last := out[len(out)-1]
	if last.Type().Implements(errorType) {
		if err, ok := last.Interface().(error); ok && err != nil {
			return nil, err
		}
		if len(out) == 1 {
			return nil, nil
		}
	}
	return out[0].Interface(), nil
}

// convertArg 把表达式值转换为目标参数类型。
func convertArg(a any, pt reflect.Type) (reflect.Value, error) {
	if a == nil {
		switch pt.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
			return reflect.Zero(pt), nil
		}
		return reflect.Value{}, fmt.Errorf("期望 %s，得到 nil", pt)
	}
	av := reflect.ValueOf(a)
	if av.Type().AssignableTo(pt) {
		return av, nil
	}
	// 表达式算术统一返回 float64：按目标数值类型收窄，并检查范围
	if isNumber(av.Kind()) && isNumber(pt.Kind()) {
		f := toFloat(av)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return reflect.Value{}, fmt.Errorf("期望 %s，得到无效数值 %v", pt, f)
		}
		if !inRange(f, pt.Kind()) {
			return reflect.Value{}, fmt.Errorf("数值 %v 超出 %s 范围", f, pt)
		}
		if isInt(pt.Kind()) && f != math.Trunc(f) {
			return reflect.Value{}, fmt.Errorf("期望整数 %s，得到小数 %v", pt, f)
		}
		return av.Convert(pt), nil
	}
	// 其余只允许同类（如命名类型）的安全转换，禁止 int→string 的 rune 转换
	if av.Kind() == pt.Kind() && av.Type().ConvertibleTo(pt) {
		return av.Convert(pt), nil
	}
	return reflect.Value{}, fmt.Errorf("期望 %s，得到 %T", pt, a)
}

func isInt(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return false
}

func isNumber(k reflect.Kind) bool {
	return isInt(k) || k == reflect.Float32 || k == reflect.Float64
}

func toFloat(v reflect.Value) float64 {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint())
	default:
		return v.Float()
	}
}

func inRange(f float64, k reflect.Kind) bool {
	switch k {
	case reflect.Int8:
		return f >= math.MinInt8 && f <= math.MaxInt8
	case reflect.Int16:
		return f >= math.MinInt16 && f <= math.MaxInt16
	case reflect.Int32:
		return f >= math.MinInt32 && f <= math.MaxInt32
	case reflect.Int, reflect.Int64:
		// float64 无法精确表示 MaxInt64，使用 2^63 作为开区间上界
		return f >= -9223372036854775808.0 && f < 9223372036854775808.0
	case reflect.Uint8:
		return f >= 0 && f <= math.MaxUint8
	case reflect.Uint16:
		return f >= 0 && f <= math.MaxUint16
	case reflect.Uint32:
		return f >= 0 && f <= math.MaxUint32
	case reflect.Uint, reflect.Uint64:
		return f >= 0 && f < 18446744073709551616.0
	case reflect.Float32:
		return f >= -math.MaxFloat32 && f <= math.MaxFloat32
	}
	return true
}
