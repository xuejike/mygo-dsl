package schema

import (
	"testing"

	"github.com/xuejike/mygo-dsl/dsl/ext"
)

func TestConvertStaticValue(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		typ     PropType
		want    any
		wantErr bool
	}{
		{name: "字符串", val: "hello", typ: TypeString, want: "hello"},
		{name: "浮点", val: "3.14", typ: TypeFloat, want: float64(3.14)},
		{name: "浮点错误", val: "abc", typ: TypeFloat, wantErr: true},
		{name: "整数", val: "42", typ: TypeInt, want: 42},
		{name: "整数错误", val: "3.14", typ: TypeInt, wantErr: true},
		{name: "布尔 true", val: "true", typ: TypeBool, want: true},
		{name: "布尔 false", val: "false", typ: TypeBool, want: false},
		{name: "布尔空值", val: "", typ: TypeBool, want: true},
		{name: "布尔错误", val: "yes", typ: TypeBool, wantErr: true},
		{name: "颜色", val: "#ff0000", typ: TypeColor, want: "#ff0000"},
		{name: "浮点列表", val: "16 18", typ: TypeFloatList, want: []float64{16, 18}},
		{name: "浮点列表错误", val: "16 abc", typ: TypeFloatList, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ConvertStaticValue(tc.val, tc.typ)
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				return
			}
			if err != nil {
				t.Fatalf("不期望错误: %v", err)
			}
			// 简单比较
			if f1, ok := got.([]float64); ok {
				f2 := tc.want.([]float64)
				if len(f1) != len(f2) {
					t.Errorf("得到 %v，期望 %v", f1, f2)
					return
				}
				for i := range f1 {
					if f1[i] != f2[i] {
						t.Errorf("得到 %v，期望 %v", f1, f2)
						return
					}
				}
				return
			}
			if got != tc.want {
				t.Errorf("得到 %v (%T)，期望 %v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestBuiltinComponents(t *testing.T) {
	r := InitBuiltinComponents()

	tags := []string{
		"column", "row", "scroll", "divider", "text", "icon", "image",
		"button", "switch", "tabs", "number-input", "text-input", "list",
	}
	for _, tag := range tags {
		c := r.Lookup(tag)
		if c == nil {
			t.Errorf("缺少内置组件 %q", tag)
			continue
		}
		if c.Tag != tag {
			t.Errorf("Tag = %q，期望 %q", c.Tag, tag)
		}
	}
}

func TestRegistryDuplicate(t *testing.T) {
	r := NewRegistry()
	c := &Component{Tag: "test", Props: map[string]*Prop{}}
	r.Register(c)
	err := r.AddHostComponent(c)
	if err == nil {
		t.Error("重复注册应报错")
	}
}

// --- ConvertStaticValue 补充测试 ---

func TestConvertStaticValueList(t *testing.T) {
	// List 类型不支持静态值
	_, err := ConvertStaticValue("[1,2,3]", TypeList)
	if err == nil {
		t.Error("List 类型应报错")
	}
}

func TestConvertStaticValueStrings(t *testing.T) {
	// Strings 类型不支持静态值
	_, err := ConvertStaticValue("['a','b']", TypeStrings)
	if err == nil {
		t.Error("Strings 类型应报错")
	}
}

func TestConvertStaticValueAny(t *testing.T) {
	// Any 类型直接返回原值
	got, err := ConvertStaticValue("anything", TypeAny)
	if err != nil {
		t.Fatalf("Any 类型不应报错: %v", err)
	}
	if got != "anything" {
		t.Errorf("Any 类型应原样返回，得到 %v", got)
	}
}

// --- PropType String ---

func TestPropTypeString(t *testing.T) {
	tests := []struct {
		typ  PropType
		want string
	}{
		{TypeString, "string"},
		{TypeFloat, "float"},
		{TypeInt, "int"},
		{TypeBool, "bool"},
		{TypeColor, "color"},
		{TypeFloatList, "float[]"},
		{TypeList, "list"},
		{TypeStrings, "string[]"},
		{TypeAny, "any"},
		{PropType(99), "unknown"},
	}

	for _, tt := range tests {
		got := tt.typ.String()
		if got != tt.want {
			t.Errorf("PropType(%d).String() = %q，期望 %q", tt.typ, got, tt.want)
		}
	}
}

// --- Registry All ---

func TestRegistryAll(t *testing.T) {
	r := NewRegistry()
	r.Register(&Component{Tag: "z-comp"})
	r.Register(&Component{Tag: "a-comp"})
	r.Register(&Component{Tag: "m-comp"})

	all := r.All()
	if len(all) != 3 {
		t.Fatalf("All() 长度 = %d，期望 3", len(all))
	}

	// 应按标签升序排列
	expected := []string{"a-comp", "m-comp", "z-comp"}
	for i, c := range all {
		if c.Tag != expected[i] {
			t.Errorf("All()[%d].Tag = %q，期望 %q", i, c.Tag, expected[i])
		}
	}
}

// --- Registry Lookup ---

func TestRegistryLookup(t *testing.T) {
	r := NewRegistry()
	c := &Component{Tag: "test", Props: map[string]*Prop{}}
	r.Register(c)

	// 存在
	got := r.Lookup("test")
	if got != c {
		t.Error("Lookup 应返回已注册的组件")
	}

	// 不存在
	got = r.Lookup("nonexistent")
	if got != nil {
		t.Error("不存在的组件应返回 nil")
	}
}

// --- FromExtPropType ---

func TestFromExtPropType(t *testing.T) {
	tests := []struct {
		ext  ext.PropType
		want PropType
	}{
		{ext.String, TypeString},
		{ext.Int, TypeInt},
		{ext.Float, TypeFloat},
		{ext.Bool, TypeBool},
		{ext.Color, TypeColor},
		{ext.FloatList, TypeFloatList},
		{ext.List, TypeList},
		{ext.Strings, TypeStrings},
		{ext.Any, TypeAny},
		{ext.PropType(99), TypeString}, // 未知类型默认 string
	}

	for _, tt := range tests {
		got := FromExtPropType(tt.ext)
		if got != tt.want {
			t.Errorf("FromExtPropType(%v) = %v，期望 %v", tt.ext, got, tt.want)
		}
	}
}

// --- FromSpec ---

func TestFromSpec(t *testing.T) {
	spec := &ext.Spec{
		Tag:       "test-comp",
		Container: true,
		Props: []ext.Prop{
			{Name: "title", Type: ext.String, Required: true, Default: "default"},
			{Name: "count", Type: ext.Int},
		},
		Events: []string{"click", "change"},
	}

	c := FromSpec(spec)

	if c.Tag != "test-comp" {
		t.Errorf("Tag = %q，期望 test-comp", c.Tag)
	}
	if !c.IsContainer {
		t.Error("IsContainer 应为 true")
	}
	if c.Spec != spec {
		t.Error("Spec 应指向原始 spec")
	}
	if len(c.Props) != 2 {
		t.Errorf("Props 长度 = %d，期望 2", len(c.Props))
	}
	if p, ok := c.Props["title"]; !ok {
		t.Error("缺少属性 title")
	} else {
		if p.Type != TypeString {
			t.Errorf("title.Type = %v，期望 TypeString", p.Type)
		}
		if !p.Required {
			t.Error("title.Required 应为 true")
		}
		if p.Default != "default" {
			t.Errorf("title.Default = %v，期望 default", p.Default)
		}
	}
	if len(c.Events) != 2 {
		t.Errorf("Events 长度 = %d，期望 2", len(c.Events))
	}
}

// --- Registry snapshot ---

func TestRegistrySnapshot(t *testing.T) {
	r := NewRegistry()
	r.Register(&Component{Tag: "a"})
	r.Register(&Component{Tag: "b"})

	snap := r.snapshot()

	// 快照应包含相同组件
	if snap.Lookup("a") == nil {
		t.Error("快照应包含 a")
	}
	if snap.Lookup("b") == nil {
		t.Error("快照应包含 b")
	}

	// 修改原注册表不应影响快照
	r.Register(&Component{Tag: "c"})
	if snap.Lookup("c") != nil {
		t.Error("快照不应包含后来添加的 c")
	}
}
