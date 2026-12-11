package viewmodel

import (
	"strings"
	"sync"
	"testing"
)

type testVM struct {
	Name     string
	Count    int
	Active   bool
	ReadOnly string `mgv:",readonly"`
	Hidden   string `mgv:"-"`
	Alias    string `mgv:"nick"`
}

func (vm *testVM) DoSomething()          {}
func (vm *testVM) AddItem(name string)   {}
func (vm *testVM) GetLabel() string      { return "label" }
func (vm *testVM) Compute(i int) float64 { return float64(i) * 2 }

func TestBind(t *testing.T) {
	vm := &testVM{Name: "hello", Count: 42, Active: true}
	b, errs := Bind(vm, "test")
	if len(errs) > 0 {
		t.Fatalf("绑定错误: %v", errs)
	}

	// 检查字段
	if _, ok := b.Fields["name"]; !ok {
		t.Error("缺少字段 name")
	}
	if _, ok := b.Fields["count"]; !ok {
		t.Error("缺少字段 count")
	}
	if _, ok := b.Fields["active"]; !ok {
		t.Error("缺少字段 active")
	}
	if _, ok := b.Fields["readOnly"]; !ok {
		t.Error("缺少字段 readOnly")
	}
	if _, ok := b.Fields["nick"]; !ok {
		t.Error("缺少字段 nick（别名）")
	}
	if _, ok := b.Fields["hidden"]; ok {
		t.Error("不应暴露 hidden 字段")
	}

	// 检查只读
	if f, ok := b.Fields["readOnly"]; ok && !f.ReadOnly {
		t.Error("readOnly 应该是只读的")
	}

	// 检查动作
	if _, ok := b.Actions["doSomething"]; !ok {
		t.Error("缺少动作 doSomething")
	}
	if _, ok := b.Actions["addItem"]; !ok {
		t.Error("缺少动作 addItem")
	}

	// 检查函数
	if _, ok := b.Functions["getLabel"]; !ok {
		t.Error("缺少函数 getLabel")
	}
	if _, ok := b.Functions["compute"]; !ok {
		t.Error("缺少函数 compute")
	}
}

func TestBindNonPointer(t *testing.T) {
	vm := testVM{}
	_, errs := Bind(vm, "test")
	if len(errs) == 0 {
		t.Fatal("非指针应报错")
	}
	if !strings.Contains(errs[0].Error(), "指针") {
		t.Errorf("错误信息应含 '指针': %v", errs[0])
	}
}

func TestGetVar(t *testing.T) {
	vm := &testVM{Name: "hello", Count: 42}
	b, _ := Bind(vm, "test")

	v, ok := b.GetVar("name")
	if !ok || v != "hello" {
		t.Errorf("GetVar(name) = %v, %v", v, ok)
	}

	v, ok = b.GetVar("count")
	if !ok || v != 42 {
		t.Errorf("GetVar(count) = %v, %v", v, ok)
	}

	_, ok = b.GetVar("nonexistent")
	if ok {
		t.Error("不存在的变量应返回 false")
	}
}

func TestCallAction(t *testing.T) {
	vm := &testVM{}
	b, _ := Bind(vm, "test")

	err := b.CallAction("doSomething", nil)
	if err != nil {
		t.Errorf("CallAction 失败: %v", err)
	}

	err = b.CallAction("nonexistent", nil)
	if err == nil {
		t.Error("不存在的动作应报错")
	}
}

func TestCallFunc(t *testing.T) {
	vm := &testVM{}
	b, _ := Bind(vm, "test")

	v, err := b.CallFunc("getLabel", nil)
	if err != nil {
		t.Errorf("CallFunc 失败: %v", err)
	}
	if v != "label" {
		t.Errorf("CallFunc(getLabel) = %v，期望 label", v)
	}
}

func TestSetField(t *testing.T) {
	vm := &testVM{Name: "hello"}
	b, _ := Bind(vm, "test")

	err := b.SetField("name", "world")
	if err != nil {
		t.Errorf("SetField 失败: %v", err)
	}
	if vm.Name != "world" {
		t.Errorf("Name = %q，期望 world", vm.Name)
	}

	err = b.SetField("readOnly", "x")
	if err == nil {
		t.Error("设置只读字段应报错")
	}
}

func TestNamingConvention(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"OpenAtLogin", "openAtLogin"},
		{"URL", "url"},
		{"HTTPServer", "httpServer"},
		{"Name", "name"},
		{"ID", "id"},
		{"A", "a"},
		{"AB", "ab"},
		{"ABCDef", "abcDef"},
	}
	for _, tc := range tests {
		got := lowerFirst(tc.input)
		if got != tc.want {
			t.Errorf("lowerFirst(%q) = %q，期望 %q", tc.input, got, tc.want)
		}
	}
}

func TestMockResolver(t *testing.T) {
	m := NewMockResolver()

	v, ok := m.GetVar("anything")
	if !ok {
		t.Error("mock 应返回 true")
	}
	mv, ok := v.(*MockValue)
	if !ok {
		t.Fatal("应返回 MockValue")
	}
	if mv.String() != "⟨anything⟩" {
		t.Errorf("MockValue.String() = %q", mv.String())
	}

	// t('key') 应返回 key
	v, err := m.CallFunc("t", []any{"settings.title"})
	if err != nil {
		t.Fatal(err)
	}
	if v != "settings.title" {
		t.Errorf("t(key) = %v，期望 settings.title", v)
	}
}

type changeVM struct {
	Capacity    float64
	OpenAtLogin bool
	changed     []string
}

func (vm *changeVM) OnCapacityChanged()    { vm.changed = append(vm.changed, "capacity") }
func (vm *changeVM) OnOpenAtLoginChanged() { vm.changed = append(vm.changed, "openAtLogin") }

func TestAutoChangeNotification(t *testing.T) {
	vm := &changeVM{Capacity: 100, OpenAtLogin: false}
	b, errs := Bind(vm, "test")
	if len(errs) > 0 {
		t.Fatal(errs)
	}

	boundFields := []string{"capacity", "openAtLogin"}

	// 拍快照
	b.TakeSnapshot(boundFields)

	// 模拟界面修改
	b.SetField("capacity", float64(200))

	// 检查变更
	changed := b.CheckChanges(boundFields)
	if len(changed) != 1 || changed[0] != "capacity" {
		t.Errorf("期望变化字段 capacity，得到 %v", changed)
	}
	if len(vm.changed) != 1 || vm.changed[0] != "capacity" {
		t.Errorf("期望 vm.changed = [capacity]，得到 %v", vm.changed)
	}

	// 再次拍快照，不修改不应触发
	b.TakeSnapshot(boundFields)
	changed = b.CheckChanges(boundFields)
	if len(changed) != 0 {
		t.Errorf("未修改不应触发回调，得到 %v", changed)
	}
}

type bindBase struct {
	Title string
}

func (b *bindBase) Hello() {}

type bindEmbedVM struct {
	bindBase2
	*bindBase
	Count int
}

type bindBase2 struct{ Name string }

func TestBindFlattensEmbeddedStruct(t *testing.T) {
	vm := &bindEmbedVM{bindBase: &bindBase{Title: "t"}}
	b, errs := Bind(vm, "v")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, name := range []string{"count", "title"} {
		if _, ok := b.Fields[name]; !ok {
			t.Errorf("应有字段 %q，实际 %v", name, b.FieldNames())
		}
	}
}

type lockedVM struct {
	sync.Mutex
	N int
}

func TestBindSkipsLockerMethods(t *testing.T) {
	b, errs := Bind(&lockedVM{}, "v")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, n := range []string{"lock", "unlock", "tryLock"} {
		if _, ok := b.Actions[n]; ok {
			t.Errorf("不应暴露 %s", n)
		}
	}
	if _, ok := b.Fields["n"]; !ok {
		t.Error("应保留字段 n")
	}
}
