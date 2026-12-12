package vmdesc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

// --- 测试用结构体 ---

type testBase struct {
	ID   int    `mgv:"id"`
	Name string `mgv:"name"`
}

type testVM struct {
	testBase // 匿名嵌入

	Title    string  `mgv:"title"`
	Count    int     `mgv:"count"`
	Active   bool    `mgv:"active"`
	Score    float64 `mgv:"score"`
	Tags     []string
	ReadOnly string `mgv:"ro,readonly"`
	Hidden   string `mgv:"-"`
	unexport string
}

func (m *testVM) DoSomething()            {}
func (m *testVM) Save() error             { return nil }
func (m *testVM) GetTitle() string        { return m.Title }
func (m *testVM) Calculate(x, y int) int  { return x + y }
func (m *testVM) Lock()                   {} // 应被过滤
func (m *testVM) Unlock()                 {} // 应被过滤

// --- NewDescriptor ---

func TestNewDescriptor(t *testing.T) {
	d := NewDescriptor()
	if d.Version != 1 {
		t.Errorf("Version = %d, 期望 1", d.Version)
	}
	if d.ViewModels == nil {
		t.Fatal("ViewModels 不应为 nil")
	}
	if len(d.ViewModels) != 0 {
		t.Errorf("ViewModels 应为空, 得到 %d 项", len(d.ViewModels))
	}
}

// --- AddViewModel ---

func TestAddViewModel(t *testing.T) {
	d := NewDescriptor()
	vm := &testVM{}
	if err := d.AddViewModel("main", vm); err != nil {
		t.Fatalf("AddViewModel 失败: %v", err)
	}

	desc, ok := d.ViewModels["main"]
	if !ok {
		t.Fatal("未找到 main ViewModel")
	}

	// 检查字段
	expectedFields := []string{"id", "name", "title", "count", "active", "score", "tags", "ro"}
	for _, f := range expectedFields {
		if _, ok := desc.Fields[f]; !ok {
			t.Errorf("缺少字段 %q", f)
		}
	}
	// Hidden (mgv:"-") 不应出现
	if _, ok := desc.Fields["Hidden"]; ok {
		t.Error("mgv:\"-\" 的字段不应出现")
	}
	if _, ok := desc.Fields["hidden"]; ok {
		t.Error("mgv:\"-\" 的字段不应出现")
	}
	// unexport 不应出现
	if _, ok := desc.Fields["unexport"]; ok {
		t.Error("未导出字段不应出现")
	}

	// 检查 readonly
	if ro, ok := desc.Fields["ro"]; ok {
		if !ro.ReadOnly {
			t.Error("ro 字段应标记为 readonly")
		}
	}

	// 检查动作（无返回值或仅返回 error）
	if _, ok := desc.Actions["doSomething"]; !ok {
		t.Error("缺少动作 doSomething")
	}
	if _, ok := desc.Actions["save"]; !ok {
		t.Error("缺少动作 save")
	}
	// Lock/Unlock 应被过滤
	if _, ok := desc.Actions["lock"]; ok {
		t.Error("Lock 方法应被过滤")
	}
	if _, ok := desc.Actions["unlock"]; ok {
		t.Error("Unlock 方法应被过滤")
	}

	// 检查函数（有返回值）
	if _, ok := desc.Functions["getTitle"]; !ok {
		t.Error("缺少函数 getTitle")
	}
	if _, ok := desc.Functions["calculate"]; !ok {
		t.Error("缺少函数 calculate")
	}

	// 检查函数参数
	calcFn := desc.Functions["calculate"]
	if len(calcFn.Params) != 2 {
		t.Errorf("calculate 参数数量 = %d, 期望 2", len(calcFn.Params))
	}
}

func TestAddViewModelNonStruct(t *testing.T) {
	d := NewDescriptor()
	if err := d.AddViewModel("bad", "not-a-struct"); err == nil {
		t.Error("非结构体指针应报错")
	}
	if err := d.AddViewModel("bad2", 42); err == nil {
		t.Error("非指针应报错")
	}
}

// --- goTypeToDSLType ---

func TestGoTypeToDSLType(t *testing.T) {
	type allTypes struct {
		S   string
		B   bool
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
		Arr []string
		M   map[string]int
		St  struct{ X int }
		Any interface{}
		Ptr *string
		T   time.Time
	}

	d := NewDescriptor()
	vm := &allTypes{}
	if err := d.AddViewModel("test", vm); err != nil {
		t.Fatalf("AddViewModel 失败: %v", err)
	}
	desc := d.ViewModels["test"]

	expected := map[string]string{
		"s":   "string",
		"b":   "boolean",
		"i":   "number",
		"i8":  "number",
		"i16": "number",
		"i32": "number",
		"i64": "number",
		"u":   "number",
		"u8":  "number",
		"u16": "number",
		"u32": "number",
		"u64": "number",
		"f32": "number",
		"f64": "number",
		"arr": "array",
		"m":   "object",
		"st":  "object",
		"any": "any",
		"ptr": "string", // 指针解引用后为 string
		"t":   "object", // time.Time 是 struct
	}

	for name, wantType := range expected {
		f, ok := desc.Fields[name]
		if !ok {
			t.Errorf("缺少字段 %q", name)
			continue
		}
		if f.Type != wantType {
			t.Errorf("字段 %q 类型 = %q, 期望 %q", name, f.Type, wantType)
		}
	}
}

// --- lowerFirst ---

func TestLowerFirst(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", ""},
		{"hello", "hello"},
		{"Hello", "hello"},
		{"URL", "url"},             // 全大写 → 全小写
		{"URLParser", "urlParser"}, // 连续大写 → 保留最后一个大写
		{"A", "a"},
		{"AB", "ab"},
		{"ABCDef", "abcDef"},
	}
	for _, tt := range tests {
		got := lowerFirst(tt.input)
		if got != tt.want {
			t.Errorf("lowerFirst(%q) = %q, 期望 %q", tt.input, got, tt.want)
		}
	}
}

// --- fieldName ---

func TestFieldName(t *testing.T) {
	type fieldTestStruct struct {
		A string `mgv:"custom"`
		B string `mgv:",readonly"`
		C string
	}

	st := reflect.TypeOf(fieldTestStruct{})
	// 有 tag 名字
	f0 := st.Field(0)
	if got := fieldName(f0, "custom"); got != "custom" {
		t.Errorf("fieldName with tag = %q, 期望 custom", got)
	}
	// tag 只有选项没有名字
	f1 := st.Field(1)
	if got := fieldName(f1, ",readonly"); got != "b" {
		t.Errorf("fieldName with ,readonly = %q, 期望 b", got)
	}
	// 无 tag
	f2 := st.Field(2)
	if got := fieldName(f2, ""); got != "c" {
		t.Errorf("fieldName no tag = %q, 期望 c", got)
	}
}

// --- isBuiltinFunc ---

func TestIsBuiltinFunc(t *testing.T) {
	builtins := []string{"t", "len", "range", "icon"}
	for _, name := range builtins {
		if !isBuiltinFunc(name) {
			t.Errorf("isBuiltinFunc(%q) = false, 期望 true", name)
		}
	}
	notBuiltins := []string{"foo", "bar", "T", "Len", ""}
	for _, name := range notBuiltins {
		if isBuiltinFunc(name) {
			t.Errorf("isBuiltinFunc(%q) = true, 期望 false", name)
		}
	}
}

// --- isFlattenable ---

func TestIsFlattenable(t *testing.T) {
	// time.Time 不可展开
	if isFlattenable(reflect.TypeOf(time.Time{})) {
		t.Error("time.Time 不应可展开")
	}
	// sync.Mutex 不可展开
	if isFlattenable(reflect.TypeOf(sync.Mutex{})) {
		t.Error("sync.Mutex 不应可展开")
	}
	// 普通结构体可展开
	type myStruct struct{ X int }
	if !isFlattenable(reflect.TypeOf(myStruct{})) {
		t.Error("普通结构体应可展开")
	}
	// 非结构体不可展开
	if isFlattenable(reflect.TypeOf(42)) {
		t.Error("int 不应可展开")
	}
	// 指针指向结构体可展开
	if !isFlattenable(reflect.TypeOf(&myStruct{})) {
		t.Error("结构体指针应可展开")
	}
}

// --- ValidateDSL ---

func TestValidateDSL(t *testing.T) {
	d := NewDescriptor()
	vm := &testVM{}
	if err := d.AddViewModel("main", vm); err != nil {
		t.Fatalf("AddViewModel 失败: %v", err)
	}

	// 合法引用
	refs := &DSLRefs{
		Vars:      []Ref{{Name: "title", Pos: "test.mgv:1"}},
		Actions:   []Ref{{Name: "doSomething", Pos: "test.mgv:2"}},
		Functions: []Ref{{Name: "getTitle", Pos: "test.mgv:3"}},
	}
	errs := d.ValidateDSL("main", refs)
	if len(errs) > 0 {
		t.Errorf("合法引用不应报错: %v", errs)
	}

	// 非法变量引用
	refs2 := &DSLRefs{
		Vars: []Ref{{Name: "nonExistent", Pos: "test.mgv:1"}},
	}
	errs = d.ValidateDSL("main", refs2)
	if len(errs) == 0 {
		t.Error("不存在的变量应报错")
	}

	// 不存在的视图
	errs = d.ValidateDSL("unknown", refs)
	if len(errs) == 0 {
		t.Error("不存在的视图应报错")
	}

	// 内置函数不应报错
	refs3 := &DSLRefs{
		Functions: []Ref{
			{Name: "t", Pos: "test.mgv:1"},
			{Name: "len", Pos: "test.mgv:2"},
			{Name: "range", Pos: "test.mgv:3"},
			{Name: "icon", Pos: "test.mgv:4"},
		},
	}
	errs = d.ValidateDSL("main", refs3)
	if len(errs) > 0 {
		t.Errorf("内置函数不应报错: %v", errs)
	}

	// v-model readonly 字段
	refs4 := &DSLRefs{
		VModels: []VModelRef{{Name: "ro", Pos: "test.mgv:1", ExpectedType: "string"}},
	}
	errs = d.ValidateDSL("main", refs4)
	if len(errs) == 0 {
		t.Error("readonly 字段的 v-model 应报错")
	}

	// v-model 类型不匹配
	refs5 := &DSLRefs{
		VModels: []VModelRef{{Name: "count", Pos: "test.mgv:1", ExpectedType: "string"}},
	}
	errs = d.ValidateDSL("main", refs5)
	if len(errs) == 0 {
		t.Error("类型不匹配的 v-model 应报错")
	}
}

// --- Load / Save 往返测试 ---

func TestLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")

	// 创建并保存
	d := NewDescriptor()
	vm := &testVM{}
	if err := d.AddViewModel("main", vm); err != nil {
		t.Fatalf("AddViewModel 失败: %v", err)
	}
	if err := d.Save(path); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	// 加载并验证
	d2, err := Load(path)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if d2.Version != 1 {
		t.Errorf("Version = %d, 期望 1", d2.Version)
	}
	if _, ok := d2.ViewModels["main"]; !ok {
		t.Error("加载后缺少 main ViewModel")
	}
}

func TestLoadInvalidFile(t *testing.T) {
	// 不存在的文件
	_, err := Load("/nonexistent/path.json")
	if err == nil {
		t.Error("不存在的文件应报错")
	}

	// 非法 JSON
	dir := t.TempDir()
	badJSON := filepath.Join(dir, "bad.json")
	os.WriteFile(badJSON, []byte("not json"), 0644)
	_, err = Load(badJSON)
	if err == nil {
		t.Error("非法 JSON 应报错")
	}

	// 不支持的版本
	badVer := filepath.Join(dir, "badver.json")
	data, _ := json.Marshal(&Descriptor{Version: 99})
	os.WriteFile(badVer, data, 0644)
	_, err = Load(badVer)
	if err == nil {
		t.Error("不支持的版本应报错")
	}
}
