// Package vmdesc 提供 ViewModel 描述文件的解析和生成。
package vmdesc

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode"
)

// Descriptor 是 ViewModel 描述文件的顶层结构。
type Descriptor struct {
	Version    int                       `json:"version"`
	ViewModels map[string]*ViewModelDesc `json:"viewModels"`
}

// ViewModelDesc 描述一个 ViewModel。
type ViewModelDesc struct {
	Type      string                  `json:"type"`                // Go 结构体类型名
	Package   string                  `json:"package,omitempty"`   // Go 包名
	Fields    map[string]*FieldDesc   `json:"fields,omitempty"`    // 字段描述
	Actions   map[string]*MethodDesc  `json:"actions,omitempty"`   // 动作描述（无返回值或仅返回 error）
	Functions map[string]*MethodDesc  `json:"functions,omitempty"` // 函数描述（有返回值）
}

// FieldDesc 描述一个字段。
type FieldDesc struct {
	Type     string `json:"type"`               // DSL 类型：string/number/boolean/array/object
	ReadOnly bool   `json:"readonly,omitempty"` // 是否只读
	GoType   string `json:"goType,omitempty"`   // Go 类型
	Tag      string `json:"tag,omitempty"`      // mgv tag 原始值
}

// MethodDesc 描述一个方法（动作或函数）。
type MethodDesc struct {
	Params  []ParamDesc `json:"params,omitempty"`  // 参数列表
	Returns string      `json:"returns,omitempty"` // 返回类型
}

// ParamDesc 描述一个参数。
type ParamDesc struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// NewDescriptor 创建一个新的空描述文件。
func NewDescriptor() *Descriptor {
	return &Descriptor{
		Version:    1,
		ViewModels: make(map[string]*ViewModelDesc),
	}
}

// Load 从文件加载描述。
func Load(path string) (*Descriptor, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 VM 描述文件失败: %w", err)
	}
	var desc Descriptor
	if err := json.Unmarshal(data, &desc); err != nil {
		return nil, fmt.Errorf("解析 VM 描述文件失败: %w", err)
	}
	if desc.Version != 1 {
		return nil, fmt.Errorf("不支持的 VM 描述文件版本: %d", desc.Version)
	}
	return &desc, nil
}

// Save 保存描述到文件。
func (d *Descriptor) Save(path string) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 VM 描述失败: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入 VM 描述文件失败: %w", err)
	}
	return nil
}

// AddViewModel 添加一个 ViewModel 描述。
func (d *Descriptor) AddViewModel(viewName string, vm any) error {
	v := reflect.ValueOf(vm)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("ViewModel 必须是结构体指针，得到 %T", vm)
	}

	desc := &ViewModelDesc{
		Type:      v.Elem().Type().Name(),
		Package:   v.Elem().Type().PkgPath(),
		Fields:    make(map[string]*FieldDesc),
		Actions:   make(map[string]*MethodDesc),
		Functions: make(map[string]*MethodDesc),
	}

	// 分析字段
	if err := d.addFields(desc, v.Elem(), v.Elem().Type()); err != nil {
		return err
	}

	// 分析方法
	d.addMethods(desc, v)

	d.ViewModels[viewName] = desc
	return nil
}

// addFields 递归分析结构体字段。
func (d *Descriptor) addFields(desc *ViewModelDesc, sv reflect.Value, t reflect.Type) error {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("mgv")
		if tag == "-" {
			continue
		}
		// 非导出的匿名嵌入类型，其导出字段仍可访问
		if !f.IsExported() && !(f.Anonymous && tag == "" && isFlattenable(f.Type)) {
			continue
		}
		fv := sv.Field(i)
		if f.Anonymous && tag == "" && isFlattenable(f.Type) {
			inner := fv
			if inner.Kind() == reflect.Ptr {
				if inner.IsNil() {
					continue
				}
				inner = inner.Elem()
			}
			if err := d.addFields(desc, inner, inner.Type()); err != nil {
				return err
			}
			continue
		}

		name := fieldName(f, tag)
		readonly := strings.Contains(tag, "readonly")

		desc.Fields[name] = &FieldDesc{
			Type:     goTypeToDSLType(f.Type),
			ReadOnly: readonly,
			GoType:   f.Type.String(),
			Tag:      tag,
		}
	}
	return nil
}

// addMethods 分析方法。
func (d *Descriptor) addMethods(desc *ViewModelDesc, v reflect.Value) {
	t := v.Type()
	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)
		if !m.IsExported() || lockerMethods[m.Name] {
			continue
		}
		name := lowerFirst(m.Name)
		mt := m.Type

		var params []ParamDesc
		for j := 1; j < mt.NumIn(); j++ {
			params = append(params, ParamDesc{
				Name: fmt.Sprintf("arg%d", j-1),
				Type: goTypeToDSLType(mt.In(j)),
			})
		}

		methodDesc := &MethodDesc{
			Params: params,
		}

		if mt.NumOut() == 0 {
			// 无返回值：动作
			desc.Actions[name] = methodDesc
		} else if mt.NumOut() == 1 && mt.Out(0).Implements(reflect.TypeOf((*error)(nil)).Elem()) {
			// 仅返回 error：动作
			methodDesc.Returns = "error"
			desc.Actions[name] = methodDesc
		} else if mt.NumOut() > 0 {
			// 有返回值：函数
			methodDesc.Returns = goTypeToDSLType(mt.Out(0))
			desc.Functions[name] = methodDesc
		}
	}
}

// goTypeToDSLType 将 Go 类型转换为 DSL 类型。
func goTypeToDSLType(t reflect.Type) string {
	// 解引用指针
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map, reflect.Struct:
		return "object"
	case reflect.Interface:
		return "any"
	default:
		return "any"
	}
}

// fieldName 从字段和 tag 中提取名字。
func fieldName(f reflect.StructField, tag string) string {
	if tag != "" {
		parts := strings.SplitN(tag, ",", 2)
		if parts[0] != "" {
			return parts[0]
		}
	}
	return lowerFirst(f.Name)
}

// lowerFirst 将首字母小写。
func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	i := 0
	for i < len(runes) && unicode.IsUpper(runes[i]) {
		i++
	}
	if i == 0 {
		return s
	}
	if i == 1 {
		return string(unicode.ToLower(runes[0])) + string(runes[1:])
	}
	if i == len(runes) {
		return strings.ToLower(s)
	}
	return strings.ToLower(string(runes[:i-1])) + string(runes[i-1:])
}

// isFlattenable 判断类型是否可展开。
func isFlattenable(t reflect.Type) bool {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	pkg := t.PkgPath()
	return pkg != "time" && pkg != "sync" && !strings.HasPrefix(pkg, "github.com/egoist/mygo")
}

// lockerMethods 是嵌入 sync.Mutex/RWMutex 的方法，不应暴露。
var lockerMethods = map[string]bool{
	"Lock": true, "Unlock": true, "TryLock": true,
	"RLock": true, "RUnlock": true, "TryRLock": true, "RLocker": true,
}

// ValidateDSL 验证 DSL 引用的变量/动作/函数是否在 ViewModel 中声明。
func (d *Descriptor) ValidateDSL(viewName string, refs *DSLRefs) []error {
	vm, ok := d.ViewModels[viewName]
	if !ok {
		return []error{fmt.Errorf("视图 %q 没有关联的 ViewModel", viewName)}
	}

	var errs []error

	// 检查变量引用
	for _, ref := range refs.Vars {
		if _, ok := vm.Fields[ref.Name]; !ok {
			errs = append(errs, fmt.Errorf("%s: 变量 %q 不在 ViewModel %q 中", ref.Pos, ref.Name, vm.Type))
		}
	}

	// 检查动作引用
	for _, ref := range refs.Actions {
		if _, ok := vm.Actions[ref.Name]; !ok {
			errs = append(errs, fmt.Errorf("%s: 动作 %q 不在 ViewModel %q 中", ref.Pos, ref.Name, vm.Type))
		}
	}

	// 检查函数引用
	for _, ref := range refs.Functions {
		if _, ok := vm.Functions[ref.Name]; !ok {
			// 检查是否是内置函数
			if !isBuiltinFunc(ref.Name) {
				errs = append(errs, fmt.Errorf("%s: 函数 %q 不在 ViewModel %q 中", ref.Pos, ref.Name, vm.Type))
			}
		}
	}

	// 检查 v-model 绑定
	for _, ref := range refs.VModels {
		field, ok := vm.Fields[ref.Name]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: v-model 字段 %q 不在 ViewModel %q 中", ref.Pos, ref.Name, vm.Type))
			continue
		}
		if field.ReadOnly {
			errs = append(errs, fmt.Errorf("%s: v-model 字段 %q 是只读的", ref.Pos, ref.Name))
		}
		// 类型检查
		if ref.ExpectedType != "" && field.Type != ref.ExpectedType {
			errs = append(errs, fmt.Errorf("%s: v-model 字段 %q 类型不匹配：期望 %s，实际 %s",
				ref.Pos, ref.Name, ref.ExpectedType, field.Type))
		}
	}

	return errs
}

// DSLRefs 描述 DSL 中引用的变量、动作、函数。
type DSLRefs struct {
	Vars      []Ref
	Actions   []Ref
	Functions []Ref
	VModels   []VModelRef
}

// Ref 描述一个引用。
type Ref struct {
	Name string
	Pos  string
}

// VModelRef 描述一个 v-model 引用。
type VModelRef struct {
	Name         string
	Pos          string
	ExpectedType string // 组件期望的类型
}

// isBuiltinFunc 检查是否是内置函数。
func isBuiltinFunc(name string) bool {
	builtins := map[string]bool{
		"t":     true, // 翻译
		"len":   true,
		"range": true,
		"icon":  true,
	}
	return builtins[name]
}
