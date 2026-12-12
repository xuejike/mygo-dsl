package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/vmdesc"
)

// --- tokenizeExpr ---

func TestTokenizeExpr(t *testing.T) {
	tests := []struct {
		expr string
		want []string
	}{
		{"a + b", []string{"a", "b"}},
		{"foo(1, 2)", []string{"foo", "(", "1", "2", ")"}},
		{"user.name", []string{"user", "name"}},
		{"'hello world'", []string{}}, // 字符串字面量被跳过
		{"a + 'b' + c", []string{"a", "c"}},
		{"items[0]", []string{"items", "0"}},
		{"x && y || z", []string{"x", "y", "z"}},
	}

	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			got := tokenizeExpr(tt.expr)
			if len(got) != len(tt.want) {
				t.Errorf("tokenizeExpr(%q) = %v，期望 %v", tt.expr, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("tokenizeExpr(%q)[%d] = %q，期望 %q", tt.expr, i, got[i], tt.want[i])
				}
			}
		})
	}
}

// --- isKeywordOrLiteral ---

func TestIsKeywordOrLiteral(t *testing.T) {
	keywords := []string{"true", "false", "nil", "if", "else", "in", "and", "or", "not", "range", "len", "t", "icon"}
	for _, kw := range keywords {
		if !isKeywordOrLiteral(kw) {
			t.Errorf("isKeywordOrLiteral(%q) 应为 true", kw)
		}
	}

	nonKeywords := []string{"foo", "bar", "myVar", "count"}
	for _, nk := range nonKeywords {
		if isKeywordOrLiteral(nk) {
			t.Errorf("isKeywordOrLiteral(%q) 应为 false", nk)
		}
	}
}

// --- parseInt ---

func TestParseInt(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"42", 42},
		{"0", 0},
		{"123", 123},
		{"  42  ", 42},
		{"", 0},
		{"abc", 0},
		{"42abc", 0},
	}

	for _, tt := range tests {
		got := parseInt(tt.input)
		if got != tt.want {
			t.Errorf("parseInt(%q) = %d，期望 %d", tt.input, got, tt.want)
		}
	}
}

// --- generateSuggestion ---

func TestGenerateSuggestion(t *testing.T) {
	tests := []struct {
		message string
		wantSub string
	}{
		{"未知组件 foo", "组件"},
		{"未声明的属性 bar", "属性"},
		{"表达式语法错误", "表达式"},
		{"视图重名", "name"},
		{"命名空间错误", "命名空间"},
		{"其他错误", ""},
	}

	for _, tt := range tests {
		got := generateSuggestion(tt.message)
		if tt.wantSub == "" {
			if got != "" {
				t.Errorf("generateSuggestion(%q) = %q，期望空", tt.message, got)
			}
		} else if !strings.Contains(got, tt.wantSub) {
			t.Errorf("generateSuggestion(%q) = %q，应包含 %q", tt.message, got, tt.wantSub)
		}
	}
}

// --- generateVMSuggestion ---

func TestGenerateVMSuggestion(t *testing.T) {
	tests := []struct {
		message string
		wantSub string
	}{
		{"变量不在 ViewModel 中", "ViewModel"},
		{"字段是只读的", "只读"},
		{"类型不匹配", "类型"},
		{"其他错误", ""},
	}

	for _, tt := range tests {
		got := generateVMSuggestion(tt.message)
		if tt.wantSub == "" {
			if got != "" {
				t.Errorf("generateVMSuggestion(%q) = %q，期望空", tt.message, got)
			}
		} else if !strings.Contains(got, tt.wantSub) {
			t.Errorf("generateVMSuggestion(%q) = %q，应包含 %q", tt.message, got, tt.wantSub)
		}
	}
}

// --- parseErrorToIssue ---

type mockError struct{ msg string }

func (e mockError) Error() string { return e.msg }

func TestParseErrorToIssue(t *testing.T) {
	// 测试简单错误（无位置）
	issue := parseErrorToIssue(mockError{"简单错误"}, "test.mgv")
	if issue.File != "test.mgv" {
		t.Errorf("File = %q，期望 test.mgv", issue.File)
	}
	if issue.Message != "简单错误" {
		t.Errorf("Message = %q，期望 简单错误", issue.Message)
	}
	if issue.Severity != "error" {
		t.Errorf("Severity = %q，期望 error", issue.Severity)
	}
}

func TestParseErrorToIssueWithPosition(t *testing.T) {
	// 带位置信息的错误
	issue := parseErrorToIssue(mockError{"file.mgv:10:5: some error"}, "default.mgv")
	if issue.File != "file.mgv" {
		t.Errorf("File = %q，期望 file.mgv", issue.File)
	}
	if issue.Line != 10 {
		t.Errorf("Line = %d，期望 10", issue.Line)
	}
	if issue.Column != 5 {
		t.Errorf("Column = %d，期望 5", issue.Column)
	}
	if issue.Message != "some error" {
		t.Errorf("Message = %q，期望 some error", issue.Message)
	}
}

// --- checkFiles 集成测试 ---

func TestCheckFilesValid(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "valid.mgv")
	err := os.WriteFile(file, []byte(`<template name="test"><text>hello</text></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	code := checkFiles([]string{file}, true, "", false, false)
	if code != 0 {
		t.Errorf("有效文件应返回 0，得到 %d", code)
	}
}

func TestCheckFilesInvalid(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "invalid.mgv")
	// 未知组件
	err := os.WriteFile(file, []byte(`<template name="test"><unknown-comp/></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	code := checkFiles([]string{file}, false, "", false, false)
	if code != 1 {
		t.Errorf("无效文件应返回 1，得到 %d", code)
	}
}

func TestCheckFilesNoFiles(t *testing.T) {
	code := checkFiles(nil, false, "", false, false)
	if code != 0 {
		t.Errorf("无文件应返回 0，得到 %d", code)
	}
}

// --- validateFiles 集成测试 ---

func TestValidateFilesJSON(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.mgv")
	err := os.WriteFile(file, []byte(`<template name="test"><text>hello</text></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// 这里只测试不 panic，实际输出需要捕获 stdout
	code := validateFiles([]string{file}, true, "", "")
	if code != 0 {
		t.Errorf("有效文件应返回 0，得到 %d", code)
	}
}

// --- loadSchema ---

func TestLoadSchema(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "schema.json")
	content := `{
		"vars": ["name", "count"],
		"actions": ["save", "cancel"]
	}`
	err := os.WriteFile(file, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	schema, err := loadSchema(file)
	if err != nil {
		t.Fatalf("loadSchema 失败: %v", err)
	}
	if len(schema.Vars) != 2 {
		t.Errorf("Vars 长度 = %d，期望 2", len(schema.Vars))
	}
	if len(schema.Actions) != 2 {
		t.Errorf("Actions 长度 = %d，期望 2", len(schema.Actions))
	}
}

func TestLoadSchemaNotFound(t *testing.T) {
	_, err := loadSchema("/nonexistent/schema.json")
	if err == nil {
		t.Error("不存在的文件应报错")
	}
}

func TestLoadSchemaInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "invalid.json")
	err := os.WriteFile(file, []byte(`{invalid json}`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = loadSchema(file)
	if err == nil {
		t.Error("无效 JSON 应报错")
	}
}

// --- inspectCommand 集成测试 ---

func TestInspectCommand(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.mgv")
	err := os.WriteFile(file, []byte(`<template name="test"><text>hello</text></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	outFile := filepath.Join(dir, "out.json")
	code := inspectCommand([]string{"--out", outFile, file})
	if code != 0 {
		t.Errorf("inspectCommand 应返回 0，得到 %d", code)
	}

	// 验证输出文件
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("读取输出文件失败: %v", err)
	}

	var result struct {
		Views []struct {
			Name string `json:"name"`
		} `json:"views"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("解析 JSON 失败: %v", err)
	}
	if len(result.Views) != 1 || result.Views[0].Name != "test" {
		t.Errorf("Views = %+v，期望包含 test", result.Views)
	}
}

func TestInspectCommandNoFiles(t *testing.T) {
	code := inspectCommand([]string{})
	if code != 1 {
		t.Errorf("无文件应返回 1，得到 %d", code)
	}
}

func TestInspectCommandUnknownOption(t *testing.T) {
	code := inspectCommand([]string{"--unknown"})
	if code != 1 {
		t.Errorf("未知选项应返回 1，得到 %d", code)
	}
}

// --- generateVMCommand 集成测试 ---

func TestGenerateVMCommand(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "vm.json")

	code := generateVMCommand([]string{"--output", outFile, "--view", "test"})
	if code != 0 {
		t.Errorf("generateVMCommand 应返回 0，得到 %d", code)
	}

	// 验证输出文件存在
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Error("输出文件应存在")
	}
}

func TestGenerateVMCommandNoOutput(t *testing.T) {
	code := generateVMCommand([]string{})
	if code != 1 {
		t.Errorf("无 --output 应返回 1，得到 %d", code)
	}
}

func TestGenerateVMCommandMissingOutputArg(t *testing.T) {
	code := generateVMCommand([]string{"--output"})
	if code != 1 {
		t.Errorf("--output 缺参数应返回 1，得到 %d", code)
	}
}

func TestGenerateVMCommandMissingViewArg(t *testing.T) {
	code := generateVMCommand([]string{"--view"})
	if code != 1 {
		t.Errorf("--view 缺参数应返回 1，得到 %d", code)
	}
}

// --- validateCommand 集成测试 ---

func TestValidateCommandNoFiles(t *testing.T) {
	code := validateCommand([]string{})
	if code != 1 {
		t.Errorf("无文件应返回 1，得到 %d", code)
	}
}

func TestValidateCommandUnknownOption(t *testing.T) {
	code := validateCommand([]string{"--unknown"})
	if code != 1 {
		t.Errorf("未知选项应返回 1，得到 %d", code)
	}
}

func TestValidateCommandMissingSchemaArg(t *testing.T) {
	code := validateCommand([]string{"--schema"})
	if code != 1 {
		t.Errorf("--schema 缺参数应返回 1，得到 %d", code)
	}
}

func TestValidateCommandMissingVMArg(t *testing.T) {
	code := validateCommand([]string{"--vm"})
	if code != 1 {
		t.Errorf("--vm 缺参数应返回 1，得到 %d", code)
	}
}

// --- checkCommand 集成测试 ---

func TestCheckCommandNoFiles(t *testing.T) {
	code := checkCommand([]string{})
	if code != 1 {
		t.Errorf("无文件应返回 1，得到 %d", code)
	}
}

func TestCheckCommandUnknownOption(t *testing.T) {
	code := checkCommand([]string{"--unknown"})
	if code != 1 {
		t.Errorf("未知选项应返回 1，得到 %d", code)
	}
}

func TestCheckCommandMissingSchemaArg(t *testing.T) {
	code := checkCommand([]string{"--schema"})
	if code != 1 {
		t.Errorf("--schema 缺参数应返回 1，得到 %d", code)
	}
}

func TestCheckCommandWithLenient(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.mgv")
	err := os.WriteFile(file, []byte(`<template name="test"><text>{{ unknown }}</text></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// 宽松模式应通过
	code := checkCommand([]string{"--lenient", file})
	if code != 0 {
		t.Errorf("宽松模式应返回 0，得到 %d", code)
	}
}

func TestCheckCommandWithStrictProps(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.mgv")
	// 使用未声明的属性
	err := os.WriteFile(file, []byte(`<template name="test"><text unknown-prop="x">hello</text></template>`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	code := checkCommand([]string{"--strict-props", file})
	if code != 1 {
		t.Errorf("严格属性检查应返回 1，得到 %d", code)
	}
}

// --- collectRefsFromExpr ---

func TestCollectRefsFromExpr(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	collectRefsFromExpr("count + 1", "test.mgv:1:0", refs)

	// 应该收集到 count 变量
	found := false
	for _, v := range refs.Vars {
		if v.Name == "count" {
			found = true
			if v.Pos != "test.mgv:1:0" {
				t.Errorf("Pos = %q，期望 test.mgv:1:0", v.Pos)
			}
			break
		}
	}
	if !found {
		t.Error("应收集到 count 变量")
	}
}

func TestCollectRefsFromExprFunction(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	collectRefsFromExpr("save()", "test.mgv:2:0", refs)

	// 应该收集到 save 函数
	found := false
	for _, f := range refs.Functions {
		if f.Name == "save" {
			found = true
			if f.Pos != "test.mgv:2:0" {
				t.Errorf("Pos = %q，期望 test.mgv:2:0", f.Pos)
			}
			break
		}
	}
	if !found {
		t.Error("应收集到 save 函数")
	}
}

func TestCollectRefsFromExprSkipKeywords(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	collectRefsFromExpr("true and false", "test.mgv:3:0", refs)

	// 关键字不应被收集
	if len(refs.Vars) != 0 {
		t.Errorf("不应收集到变量，得到 %d 个", len(refs.Vars))
	}
	if len(refs.Functions) != 0 {
		t.Errorf("不应收集到函数，得到 %d 个", len(refs.Functions))
	}
}

// --- collectRefsFromNode ---

func TestCollectRefsFromNode(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	node := &dsl.InspectNode{
		DynamicProps:  map[string]string{"count": "count + 1"},
		Events:        map[string]string{"click": "save"},
		VModels:       map[string]string{"": "name"},
		Interpolations: []string{"message"},
		VIf:           "visible",
		VFor:          "items",
		Pos:           "test.mgv:1:0",
	}

	collectRefsFromNode(node, refs)

	// 检查变量
	varFound := false
	for _, v := range refs.Vars {
		if v.Name == "count" || v.Name == "message" || v.Name == "visible" || v.Name == "items" {
			varFound = true
			break
		}
	}
	if !varFound {
		t.Error("应收集到变量")
	}

	// 检查动作
	actionFound := false
	for _, a := range refs.Actions {
		if a.Name == "save" {
			actionFound = true
			break
		}
	}
	if !actionFound {
		t.Error("应收集到 save 动作")
	}

	// 检查 v-model
	vmodelFound := false
	for _, vm := range refs.VModels {
		if vm.Name == "name" {
			vmodelFound = true
			break
		}
	}
	if !vmodelFound {
		t.Error("应收集到 name v-model")
	}
}

func TestCollectRefsFromNodeNil(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	collectRefsFromNode(nil, refs)

	// nil 节点不应 panic，且不应收集任何东西
	if len(refs.Vars) != 0 || len(refs.Functions) != 0 || len(refs.Actions) != 0 {
		t.Error("nil 节点不应收集引用")
	}
}

func TestCollectRefsFromNodeChildren(t *testing.T) {
	refs := &vmdesc.DSLRefs{}
	node := &dsl.InspectNode{
		Pos: "test.mgv:1:0",
		Children: []*dsl.InspectNode{
			{
				DynamicProps: map[string]string{"childVar": "childVar"},
				Pos:          "test.mgv:2:0",
			},
		},
	}

	collectRefsFromNode(node, refs)

	// 应该递归收集子节点的引用
	found := false
	for _, v := range refs.Vars {
		if v.Name == "childVar" {
			found = true
			break
		}
	}
	if !found {
		t.Error("应递归收集子节点的 childVar 变量")
	}
}

// --- collectRefsFromInspect ---

func TestCollectRefsFromInspect(t *testing.T) {
	view := &dsl.InspectView{
		Root: &dsl.InspectNode{
			DynamicProps: map[string]string{"rootVar": "rootVar"},
			Pos:          "test.mgv:1:0",
		},
	}

	refs := collectRefsFromInspect(view)

	// 应该收集到根节点的引用
	found := false
	for _, v := range refs.Vars {
		if v.Name == "rootVar" {
			found = true
			break
		}
	}
	if !found {
		t.Error("应收集到根节点的 rootVar 变量")
	}
}

func TestCollectRefsFromInspectNilRoot(t *testing.T) {
	view := &dsl.InspectView{
		Root: nil,
	}

	refs := collectRefsFromInspect(view)

	// nil 根节点不应 panic
	if refs == nil {
		t.Error("不应返回 nil refs")
	}
}
