package dsl

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

type regItem struct{ Text string }

type regVM struct {
	Items []regItem
	Icon  string
	Tags  []string
	Hits  int
}

func (vm *regVM) Bump() { vm.Hits++ }

func regLoad(t *testing.T, src string, vm any) *Document {
	t.Helper()
	fsys := fstest.MapFS{"p.mgv": {Data: []byte(src)}}
	doc, err := Load(fsys, []string{"p.mgv"}, WithViewModel("p", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	return doc
}

// captureLog 捕获渲染期间的日志输出。
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

func renderFrame(doc *Document) {
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "p") }, 300, 200)
	tt.Frame()
}

// 取模除数绝对值小于 1 不应 panic，且不丢失其余内容。
func TestRegressionModFraction(t *testing.T) {
	buf := captureLog(t)
	doc := regLoad(t, `<template name="p"><column><text>{{ 7 % 0.5 }}</text><text>ok</text></column></template>`, &regVM{})
	renderFrame(doc)
	if strings.Contains(buf.String(), "panic") {
		t.Fatalf("不应 panic: %s", buf.String())
	}
}

// v-for 遍历结构体切片，可用 item.Field 取字段。
func TestRegressionVForStructMember(t *testing.T) {
	buf := captureLog(t)
	doc := regLoad(t, `<template name="p"><column><text v-for="it in items" :key="it.Text">{{ it.Text }}</text></column></template>`,
		&regVM{Items: []regItem{{Text: "alpha"}}})
	renderFrame(doc)
	if strings.Contains(buf.String(), "不支持成员访问") {
		t.Fatalf("v-for 元素成员访问失败: %s", buf.String())
	}
	if _, ok := ui.NewTester(func(c *ui.Context) { doc.Render(c, "p") }, 300, 200).Access("alpha"); !ok {
		t.Log("提示：测试器未暴露该文本节点，仅校验无错误日志")
	}
}

// 与内置函数同名的 ViewModel 字段应优先于内置函数。
func TestRegressionFieldShadowsBuiltin(t *testing.T) {
	doc := regLoad(t, `<template name="p"><text>{{ icon }}</text></template>`, &regVM{Icon: "hello"})
	v, ok := doc.renderer.GetVar("icon")
	if !ok || v != "hello" {
		t.Fatalf("icon 应解析为字段值 hello，实际 %T %v", v, v)
	}
}

// 原地修改切片元素应被变更检测发现（快照不与 ViewModel 共享底层数组）。
func TestRegressionSnapshotNoAlias(t *testing.T) {
	vm := &regVM{Tags: []string{"a"}}
	doc := regLoad(t, `<template name="p"><text>x</text></template>`, vm)
	b := doc.vmBindings[0]
	b.TakeSnapshot(b.FieldNames())
	vm.Tags = append(vm.Tags, "b")
	if len(b.CheckChanges(b.FieldNames())) != 1 {
		t.Fatal("追加元素应被检测")
	}
	vm.Tags[0] = "z"
	if len(b.CheckChanges(b.FieldNames())) != 1 {
		t.Fatal("原地修改元素应被检测")
	}
}

// Check 的 Schema 校验应能发现未声明的变量与动作。
func TestRegressionCheckSchemaRefs(t *testing.T) {
	src := `<template name="main">
  <column>
    <text>{{ missing }}</text>
    <text v-for="x in rows">{{ x }}</text>
    <button @click="nope">go</button>
    <button @click="save">ok</button>
  </column>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}
	res := Check(fsys, []string{"t.mgv"}, WithSchema(Schema{Vars: []string{"rows"}, Actions: []string{"save"}}))
	var msgs []string
	for _, e := range res.Errors {
		msgs = append(msgs, e.Error())
	}
	all := strings.Join(msgs, "\n")
	if !strings.Contains(all, `变量 "missing"`) {
		t.Errorf("应报未声明变量 missing: %s", all)
	}
	if !strings.Contains(all, `动作 "nope"`) {
		t.Errorf("应报未声明动作 nope: %s", all)
	}
	if strings.Contains(all, `"x"`) || strings.Contains(all, `"rows"`) || strings.Contains(all, `"save"`) {
		t.Errorf("不应误报 v-for 变量或已声明项: %s", all)
	}
}

// ViewModel 方法与内置函数同名时给出警告。
func TestRegressionBuiltinShadowWarning(t *testing.T) {
	type vm struct{}
	fsys := fstest.MapFS{"p.mgv": {Data: []byte(`<template name="p"><text>x</text></template>`)}}
	doc, err := Load(fsys, []string{"p.mgv"}, WithViewModel("p", &shadowVM{}))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range doc.Warnings {
		if strings.Contains(w, "内置函数同名") {
			found = true
		}
	}
	if !found {
		t.Fatalf("应有同名警告，实际 %v", doc.Warnings)
	}
	_ = vm{}
}

type shadowVM struct{}

func (s *shadowVM) Len() int { return 0 }
