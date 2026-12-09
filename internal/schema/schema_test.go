package schema

import (
	"testing"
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
