package viewmodel

import (
	"reflect"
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

// --- SetField 类型转换与范围检查 ---

type numericVM struct {
	I   int
	I8  int8
	I16 int16
	I32 int32
	I64 int64
	U   uint
	U8  uint8
	U16 uint16
	U32 uint32
	U64 uint64
	F32 float32
	F64 float64
	S   string
	P   *int
	Sli []int
	M   map[string]int
}

func TestSetFieldNumericConversion(t *testing.T) {
	vm := &numericVM{}
	b, _ := Bind(vm, "v")

	// float64 → int 系列
	if err := b.SetField("i", float64(42)); err != nil {
		t.Errorf("float64→int: %v", err)
	}
	if vm.I != 42 {
		t.Errorf("I = %d，期望 42", vm.I)
	}

	// float64 → uint 系列
	if err := b.SetField("u8", float64(200)); err != nil {
		t.Errorf("float64→uint8: %v", err)
	}
	if vm.U8 != 200 {
		t.Errorf("U8 = %d，期望 200", vm.U8)
	}

	// float64 → float32
	if err := b.SetField("f32", float64(3.14)); err != nil {
		t.Errorf("float64→float32: %v", err)
	}

	// int → int64
	if err := b.SetField("i64", int(100)); err != nil {
		t.Errorf("int→int64: %v", err)
	}
	if vm.I64 != 100 {
		t.Errorf("I64 = %d，期望 100", vm.I64)
	}
}

func TestSetFieldRangeCheck(t *testing.T) {
	vm := &numericVM{}
	b, _ := Bind(vm, "v")

	// int8 越界
	if err := b.SetField("i8", float64(200)); err == nil {
		t.Error("int8 赋值 200 应越界")
	}

	// uint 负数
	if err := b.SetField("u", float64(-1)); err == nil {
		t.Error("uint 赋值 -1 应报错")
	}

	// uint8 越界
	if err := b.SetField("u8", float64(300)); err == nil {
		t.Error("uint8 赋值 300 应越界")
	}
}

func TestSetFieldNilAssignment(t *testing.T) {
	p := new(int)
	*p = 42
	vm := &numericVM{P: p, Sli: []int{1, 2}, M: map[string]int{"a": 1}}
	b, _ := Bind(vm, "v")

	// nil → 指针
	if err := b.SetField("p", nil); err != nil {
		t.Errorf("nil→指针: %v", err)
	}
	if vm.P != nil {
		t.Error("P 应为 nil")
	}

	// nil → 切片
	if err := b.SetField("sli", nil); err != nil {
		t.Errorf("nil→切片: %v", err)
	}
	if vm.Sli != nil {
		t.Error("Sli 应为 nil")
	}

	// nil → 映射
	if err := b.SetField("m", nil); err != nil {
		t.Errorf("nil→映射: %v", err)
	}
	if vm.M != nil {
		t.Error("M 应为 nil")
	}

	// nil → 标量应报错
	if err := b.SetField("i", nil); err == nil {
		t.Error("nil→int 应报错")
	}
}

func TestSetFieldNumericToString(t *testing.T) {
	vm := &numericVM{}
	b, _ := Bind(vm, "v")

	// 数值→string 应报错（防止 rune 转换乱码）
	if err := b.SetField("s", float64(65)); err == nil {
		t.Error("数值→string 应报错")
	}
}

func TestSetFieldNonexistent(t *testing.T) {
	vm := &numericVM{}
	b, _ := Bind(vm, "v")
	if err := b.SetField("nonexistent", 42); err == nil {
		t.Error("不存在的字段应报错")
	}
}

// --- structAccessor 成员访问 ---

type nestedVM struct {
	User struct {
		Name string
		Age  int
	}
}

func TestStructAccessorGetMember(t *testing.T) {
	vm := &nestedVM{}
	vm.User.Name = "Alice"
	vm.User.Age = 30

	b, _ := Bind(vm, "v")
	v, ok := b.GetVar("user")
	if !ok {
		t.Fatal("GetVar(user) 应成功")
	}

	// structAccessor 应实现 GetMember
	acc, ok := v.(structAccessor)
	if !ok {
		t.Fatalf("期望 structAccessor，得到 %T", v)
	}

	name, err := acc.GetMember("name")
	if err != nil {
		t.Errorf("GetMember(name): %v", err)
	}
	if name != "Alice" {
		t.Errorf("name = %v，期望 Alice", name)
	}

	age, err := acc.GetMember("age")
	if err != nil {
		t.Errorf("GetMember(age): %v", err)
	}
	if age != 30 {
		t.Errorf("age = %v，期望 30", age)
	}

	// 不存在的字段
	_, err = acc.GetMember("nonexistent")
	if err == nil {
		t.Error("不存在的字段应报错")
	}
}

// --- deepCopyValue ---

func TestDeepCopySlice(t *testing.T) {
	orig := []int{1, 2, 3}
	copied := deepCopyValue(orig)

	// 修改原切片不应影响拷贝
	orig[0] = 99
	copiedSlice := copied.([]int)
	if copiedSlice[0] != 1 {
		t.Errorf("深拷贝失败: 原切片修改影响了拷贝")
	}
}

func TestDeepCopyMap(t *testing.T) {
	orig := map[string]int{"a": 1, "b": 2}
	copied := deepCopyValue(orig)

	// 修改原映射不应影响拷贝
	orig["a"] = 99
	copiedMap := copied.(map[string]int)
	if copiedMap["a"] != 1 {
		t.Errorf("深拷贝失败: 原映射修改影响了拷贝")
	}
}

func TestDeepCopyNil(t *testing.T) {
	if deepCopyValue(nil) != nil {
		t.Error("nil 深拷贝应为 nil")
	}
}

func TestDeepCopyScalar(t *testing.T) {
	if deepCopyValue(42) != 42 {
		t.Error("标量深拷贝应原样返回")
	}
	if deepCopyValue("hello") != "hello" {
		t.Error("字符串深拷贝应原样返回")
	}
}

// --- equalScalar ---

func TestEqualScalar(t *testing.T) {
	tests := []struct {
		name string
		v    any
		old  any
		want bool
	}{
		{"bool 相等", true, true, true},
		{"bool 不等", true, false, false},
		{"int 相等", int(42), int(42), true},
		{"int 不等", int(42), int(43), false},
		{"float64 相等", float64(3.14), float64(3.14), true},
		{"float64 不等", float64(3.14), float64(3.15), false},
		{"string 相等", "hello", "hello", true},
		{"string 不等", "hello", "world", false},
		{"类型不同", int(42), float64(42), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := equalScalar(reflect.ValueOf(tt.v), tt.old)
			if got != tt.want {
				t.Errorf("equalScalar(%v, %v) = %v，期望 %v", tt.v, tt.old, got, tt.want)
			}
		})
	}
}

// --- MockResolverRepeat ---

func TestMockResolverRepeat(t *testing.T) {
	m := NewMockResolverRepeat(3)

	v, ok := m.GetVar("items")
	if !ok {
		t.Fatal("mock 应返回 true")
	}
	mv, ok := v.(*MockValue)
	if !ok {
		t.Fatal("应返回 MockValue")
	}

	items := mv.MockItems()
	if len(items) != 3 {
		t.Errorf("MockItems() 长度 = %d，期望 3", len(items))
	}

	for i, item := range items {
		iv, ok := item.(*MockValue)
		if !ok {
			t.Errorf("items[%d] 不是 MockValue", i)
			continue
		}
		expected := "⟨items[" + string(rune('0'+i)) + "]⟩"
		if iv.String() != expected {
			t.Errorf("items[%d].String() = %q，期望 %q", i, iv.String(), expected)
		}
	}
}

func TestMockResolverRepeatNegative(t *testing.T) {
	m := NewMockResolverRepeat(-1)
	if m.repeat != 0 {
		t.Errorf("负数应转为 0，得到 %d", m.repeat)
	}
}

// --- findChangeCallback ---

func TestFindChangeCallback(t *testing.T) {
	// 手动构造 Actions
	actions := map[string]*ActionBinding{
		"onNameChanged": {Name: "onNameChanged"},
	}

	got := findChangeCallback(actions, "name")
	if got != "onNameChanged" {
		t.Errorf("findChangeCallback(name) = %q，期望 onNameChanged", got)
	}
}

func TestFindChangeCallbackNotFound(t *testing.T) {
	actions := map[string]*ActionBinding{
		"doSomething": {Name: "doSomething"},
	}
	got := findChangeCallback(actions, "name")
	if got != "" {
		t.Errorf("无匹配回调应返回空，得到 %q", got)
	}
}

// --- CheckChanges 无回调场景 ---

func TestCheckChangesWithoutCallback(t *testing.T) {
	type noCallbackVM struct {
		Value int
	}
	vm := &noCallbackVM{Value: 10}
	b, _ := Bind(vm, "v")

	boundFields := []string{"value"}
	b.TakeSnapshot(boundFields)

	// 修改字段
	vm.Value = 20
	changed := b.CheckChanges(boundFields)

	if len(changed) != 1 || changed[0] != "value" {
		t.Errorf("期望变化 [value]，得到 %v", changed)
	}
}

// --- Snapshot 初始化检查 ---

func TestSnapshotUninitialized(t *testing.T) {
	vm := &testVM{Name: "hello"}
	b, _ := Bind(vm, "test")

	if b.Snapshot() != nil {
		t.Error("初始快照应为 nil")
	}

	b.TakeSnapshot([]string{"name"})
	if b.Snapshot() == nil {
		t.Error("拍快照后应不为 nil")
	}
}
