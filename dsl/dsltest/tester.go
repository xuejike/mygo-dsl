package dsltest

import (
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

// Tester 是 DSL 测试器，封装 Document 和 ui.Tester。
type Tester struct {
	t       *testing.T
	doc     *dsl.Document
	tester  *ui.Tester
	view    string
	width   int
	height  int
	files   map[string]string
	fsys    fs.FS     // 外部文件系统（与 files 互斥）
	fileList []string // 外部文件列表
	options []dsl.LoadOption
}

// New 创建测试器构建器。
// template 是单个模板的内容，会自动包装为 test.mgv 文件。
func New(t *testing.T, template string) *Tester {
	t.Helper()
	return &Tester{
		t: t,
		files: map[string]string{
			"test.mgv": template,
		},
		view:   "main",
		width:  400,
		height: 300,
	}
}

// NewMulti 创建多文件测试器构建器。
// files 是文件名到内容的映射。
func NewMulti(t *testing.T, files map[string]string) *Tester {
	t.Helper()
	return &Tester{
		t:      t,
		files:  files,
		view:   "main",
		width:  400,
		height: 300,
	}
}

// View 设置要渲染的视图名。
func (ts *Tester) View(name string) *Tester {
	ts.view = name
	return ts
}

// Size 设置渲染窗口尺寸。
func (ts *Tester) Size(width, height int) *Tester {
	ts.width = width
	ts.height = height
	return ts
}

// ViewModel 添加 ViewModel 绑定。
func (ts *Tester) ViewModel(vm any) *Tester {
	ts.options = append(ts.options, dsl.WithViewModel(ts.view, vm))
	return ts
}

// ViewModelFor 为指定视图添加 ViewModel 绑定。
func (ts *Tester) ViewModelFor(view string, vm any) *Tester {
	ts.options = append(ts.options, dsl.WithViewModel(view, vm))
	return ts
}

// Lenient 启用宽松模式（允许未绑定 ViewModel 的视图）。
func (ts *Tester) Lenient() *Tester {
	ts.options = append(ts.options, dsl.WithLenient())
	return ts
}

// Host 设置宿主。
func (ts *Tester) Host(host *dsl.Host) *Tester {
	ts.options = append(ts.options, dsl.WithHost(host))
	return ts
}

// Option 添加自定义 Load 选项。
func (ts *Tester) Option(opts ...dsl.LoadOption) *Tester {
	ts.options = append(ts.options, opts...)
	return ts
}

// Build 构建测试器。
// 会解析模板、创建 Document、初始化 ui.Tester。
func (ts *Tester) Build() *Tester {
	ts.t.Helper()

	var fsys fs.FS
	var files []string

	// 使用外部文件系统还是内联模板
	if ts.fsys != nil {
		fsys = ts.fsys
		files = ts.fileList
	} else {
		// 创建文件系统
		mapFS := make(fstest.MapFS)
		for path, content := range ts.files {
			mapFS[path] = &fstest.MapFile{Data: []byte(content)}
		}
		fsys = mapFS

		// 收集文件名
		files = make([]string, 0, len(ts.files))
		for path := range ts.files {
			files = append(files, path)
		}
	}

	// 加载文档
	doc, err := dsl.Load(fsys, files, ts.options...)
	if err != nil {
		ts.t.Fatalf("Load 失败: %v", err)
	}
	ts.doc = doc

	// 创建 ui.Tester
	ts.tester = ui.NewTester(func(c *ui.Context) {
		doc.Render(c, ts.view)
	}, ts.width, ts.height)

	return ts
}

// MustBuild 构建测试器，失败时调用 t.Fatal。
// 与 Build 相同，但更显式地表示期望成功。
func (ts *Tester) MustBuild() *Tester {
	return ts.Build()
}

// Frame 渲染一帧并返回自身以支持链式调用。
func (ts *Tester) Frame() *Tester {
	ts.t.Helper()
	if ts.tester == nil {
		ts.t.Fatal("Frame: 测试器未构建，请先调用 Build()")
	}
	ts.tester.Frame()
	return ts
}

// Texts 返回渲染的所有文本。
func (ts *Tester) Texts() []string {
	if ts.tester == nil {
		ts.t.Fatal("Texts: 测试器未构建")
	}
	return ts.tester.Texts()
}

// HasText 检查是否包含指定文本。
// 如果不存在，调用 t.Errorf。
func (ts *Tester) HasText(text string) *Tester {
	ts.t.Helper()
	if !ts.tester.HasText(text) {
		ts.t.Errorf("HasText(%q) 失败，实际文本: %v", text, ts.Texts())
	}
	return ts
}

// NotHasText 检查是否不包含指定文本。
// 如果存在，调用 t.Errorf。
func (ts *Tester) NotHasText(text string) *Tester {
	ts.t.Helper()
	if ts.tester.HasText(text) {
		ts.t.Errorf("NotHasText(%q) 失败，文本 %q 不应存在", text, text)
	}
	return ts
}

// Find 查找指定 id 的组件。
func (ts *Tester) Find(id string) (*dsl.Handle, bool) {
	if ts.doc == nil {
		ts.t.Fatal("Find: 文档未构建")
	}
	return ts.doc.Find(ts.view, id)
}

// MustFind 查找指定 id 的组件，不存在时调用 t.Fatal。
func (ts *Tester) MustFind(id string) *dsl.Handle {
	ts.t.Helper()
	h, ok := ts.Find(id)
	if !ok {
		ts.t.Fatalf("MustFind(%q) 失败：组件不存在", id)
	}
	return h
}

// Doc 返回底层 Document。
func (ts *Tester) Doc() *dsl.Document {
	return ts.doc
}

// UITester 返回底层 ui.Tester。
func (ts *Tester) UITester() *ui.Tester {
	return ts.tester
}

// Access 访问指定路径的组件（ui.Tester.Access 的封装）。
// 返回 AccessInfo 和是否找到。
func (ts *Tester) Access(path string) (ui.AccessInfo, bool) {
	if ts.tester == nil {
		ts.t.Fatal("Access: 测试器未构建")
	}
	return ts.tester.Access(path)
}

// MustAccess 访问指定路径的组件，不存在时调用 t.Fatal。
func (ts *Tester) MustAccess(path string) ui.AccessInfo {
	ts.t.Helper()
	info, ok := ts.Access(path)
	if !ok {
		ts.t.Fatalf("MustAccess(%q) 失败：组件不存在", path)
	}
	return info
}

// Click 点击指定文本的组件。
func (ts *Tester) Click(text string) *Tester {
	ts.t.Helper()
	if err := ts.tester.Click(text); err != nil {
		ts.t.Errorf("Click(%q) 失败: %v", text, err)
	}
	return ts
}

// Type 输入文本。
func (ts *Tester) Type(text string) *Tester {
	ts.t.Helper()
	ts.tester.Type(text)
	return ts
}

// Key 发送按键。
func (ts *Tester) Key(mods ui.Modifiers, key ui.Key) *Tester {
	ts.t.Helper()
	ts.tester.Key(mods, key)
	return ts
}

// AdvanceDuration 推进指定时长。
func (ts *Tester) AdvanceDuration(d time.Duration) *Tester {
	ts.t.Helper()
	ts.tester.Advance(d)
	return ts
}

// Alerts 返回所有弹窗消息。
func (ts *Tester) Alerts() []string {
	if ts.tester == nil {
		ts.t.Fatal("Alerts: 测试器未构建")
	}
	return ts.tester.Alerts()
}

// Announcements 返回所有公告消息。
func (ts *Tester) Announcements() []string {
	if ts.tester == nil {
		ts.t.Fatal("Announcements: 测试器未构建")
	}
	return ts.tester.Announcements()
}

// ChooseMenuItem 选择菜单项。
func (ts *Tester) ChooseMenuItem(path ...string) *Tester {
	ts.t.Helper()
	if err := ts.tester.ChooseMenuItem(path...); err != nil {
		ts.t.Errorf("ChooseMenuItem(%v) 失败: %v", path, err)
	}
	return ts
}

// ClickAt 点击指定坐标。
func (ts *Tester) ClickAt(x, y float32) *Tester {
	ts.t.Helper()
	ts.tester.ClickAt(x, y)
	return ts
}

// CancelPress 取消按压。
func (ts *Tester) CancelPress() *Tester {
	ts.t.Helper()
	ts.tester.CancelPress()
	return ts
}

// ExpectLoadError 期望加载失败并返回错误。
// 这是一个独立函数，不依赖已构建的 Tester。
func ExpectLoadError(t *testing.T, template string, opts ...dsl.LoadOption) error {
	t.Helper()
	return LoadError(t, template, opts...)
}

// LoadError 期望 Load 失败，返回错误信息。
// 用于测试错误场景。
func LoadError(t *testing.T, template string, opts ...dsl.LoadOption) error {
	t.Helper()
	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{Data: []byte(template)},
	}
	_, err := dsl.Load(fsys, []string{"test.mgv"}, opts...)
	return err
}

// LoadErrorMulti 期望 Load 失败（多文件版本）。
func LoadErrorMulti(t *testing.T, files map[string]string, opts ...dsl.LoadOption) error {
	t.Helper()
	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}
	fileList := make([]string, 0, len(files))
	for path := range files {
		fileList = append(fileList, path)
	}
	_, err := dsl.Load(fsys, fileList, opts...)
	return err
}

// FromFS 从文件系统创建测试器。
// 用于测试真实文件而非内联模板。
func FromFS(t *testing.T, fsys fs.FS, files []string) *Tester {
	t.Helper()
	return &Tester{
		t:        t,
		view:     "main",
		width:    400,
		height:   300,
		fsys:     fsys,
		fileList: files,
	}
}
