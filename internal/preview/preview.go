// Package preview 提供 DSL 模板的独立预览功能。
package preview

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/fsnotify/fsnotify"
	"github.com/xuejike/mygo-dsl/dsl"
)

// Option 是 Run 的选项。
type Option func(*config)

type config struct {
	dir     string
	size    [2]int
	theme   string
	mock    string
	view    string
	repeat  int // 列表 mock 行数
	provide []any
	gallery bool          // 画廊模式
	capture string        // 截图输出路径（空表示不截图）
	exit    bool          // 截图完成后退出
	settle  time.Duration // 截图前等待渲染稳定的时长
}

// WithDir 设置模板目录。
func WithDir(dir string) Option {
	return func(c *config) { c.dir = dir }
}

// WithSize 设置窗口尺寸。
func WithSize(w, h int) Option {
	return func(c *config) { c.size = [2]int{w, h} }
}

// WithMock 设置示例值文件。
func WithMock(file string) Option {
	return func(c *config) { c.mock = file }
}

// WithView 设置初始视图名。
func WithView(view string) Option {
	return func(c *config) { c.view = view }
}

// WithProvide 提供假的宿主依赖。
func WithProvide(objs ...any) Option {
	return func(c *config) { c.provide = append(c.provide, objs...) }
}

// WithGallery 启用画廊模式。
func WithGallery() Option {
	return func(c *config) { c.gallery = true }
}

// WithTheme 设置基础主题（"light" 或 "dark"）。
// 模板自身声明的 theme 优先于此设置。
func WithTheme(theme string) Option {
	return func(c *config) { c.theme = theme }
}

// WithCapture 设置截图输出路径：窗口渲染稳定后调用 Window.CapturePage 落盘 PNG。
func WithCapture(path string) Option {
	return func(c *config) { c.capture = path }
}

// WithExit 截图完成后退出应用（配合 WithCapture 用于无头截图流水线）。
func WithExit() Option {
	return func(c *config) { c.exit = true }
}

// WithRepeat 设置列表型 mock 值（v-for）的展开行数，默认 3。
func WithRepeat(n int) Option {
	return func(c *config) {
		if n >= 0 {
			c.repeat = n
		}
	}
}

// WithSettle 设置截图前等待渲染稳定的时长（默认 500ms）。
func WithSettle(d time.Duration) Option {
	return func(c *config) { c.settle = d }
}

// previewState 保存预览的运行时状态。
type previewState struct {
	mu          sync.RWMutex
	doc         *dsl.Document
	errs        []error
	view        string
	theme       string
	views       []string // 可用视图列表
	events      []string // 事件记录
	showBorders bool
	dir         string
	cfg         *config
	emitLog     []string     // 画廊模式下的 emit 记录
	win         *mygo.Window // 窗口引用，用于 auto-height 适配
}

// Run 启动预览窗口。
func Run(opts ...Option) {
	cfg := &config{
		size:   [2]int{680, 480},
		theme:  "light",
		repeat: 3,
	}
	for _, o := range opts {
		o(cfg)
	}

	// 确定目录
	dir := cfg.dir
	if dir == "" {
		// 尝试 ./ui 或当前目录
		if info, err := os.Stat("ui"); err == nil && info.IsDir() {
			dir = "ui"
		} else {
			dir = "."
		}
	}

	state := &previewState{
		theme: cfg.theme,
		view:  cfg.view,
		dir:   dir,
		cfg:   cfg,
	}

	// 首次加载
	state.load()

	// 启动文件监听
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("[preview] 文件监听初始化失败: %v", err)
	} else {
		go watchDir(watcher, dir, state)
	}

	// 启动 mygo 窗口（mygo 要求应用就绪后创建窗口）
	mygo.App.WhenReady(func() {
		var w *mygo.Window
		w = mygo.NewWindow(mygo.WindowOptions{
			Title:  "DSL Preview",
			Width:  cfg.size[0],
			Height: cfg.size[1],
			Content: ui.View(func(c *ui.Context) {
				// 快照 doc/view 避免持锁渲染（PR1）
				state.mu.RLock()
				doc := state.doc
				view := state.view
				state.mu.RUnlock()

				state.renderWithSnapshot(c, doc, view)
				// 渲染后自动适配高度（截图模式保持请求尺寸，不做自适应）
				if doc != nil && cfg.capture == "" {
					doc.FitWindow(w, view)
				}
			}),
		})
		state.setWindow(w)
		w.Show()
		// 截图模式：等待渲染稳定，截图落盘（可选退出）
		if cfg.capture != "" {
			go captureWindow(w, cfg)
		}
	})
	mygo.App.Run()
}

// captureWindow 等待渲染稳定后截取窗口内容并保存 PNG。
// CapturePage 内部会在主线程重渲染最新帧，可安全地从协程调用。
func captureWindow(w *mygo.Window, cfg *config) {
	settle := cfg.settle
	if settle <= 0 {
		settle = 500 * time.Millisecond
	}
	// 等待首帧完成
	time.Sleep(settle)
	// 截图模式：内容区精确等于请求尺寸（DIP/逻辑像素），保证与画板尺寸一致
	w.SetContentSize(cfg.size[0], cfg.size[1])
	time.Sleep(100 * time.Millisecond)
	png, err := w.CapturePage()
	if err != nil {
		log.Printf("[preview] 截图失败: %v", err)
		if cfg.exit {
			mygo.App.Exit(1)
		}
		return
	}
	if err := os.WriteFile(cfg.capture, png, 0644); err != nil {
		log.Printf("[preview] 截图写入失败: %v", err)
		if cfg.exit {
			mygo.App.Exit(1)
		}
		return
	}
	log.Printf("[preview] 截图已保存: %s (%d 字节)", cfg.capture, len(png))
	if cfg.exit {
		mygo.App.Quit()
	}
}

func (s *previewState) load() {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := s.dir
	cfg := s.cfg

	// 收集 .mgv 文件
	var files []string
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(path, ".mgv") {
			rel, _ := filepath.Rel(dir, path)
			files = append(files, filepath.ToSlash(rel)) // PR4: Windows 路径归一
		}
		return nil
	})

	if len(files) == 0 {
		s.errs = []error{fmt.Errorf("目录 %q 中没有 .mgv 文件", dir)}
		return
	}

	fsys := os.DirFS(dir)
	var loadOpts []dsl.LoadOption
	// 宽松 + 占位：未知组件（如未导入扩展库的 onevra: 标签）画占位框而不是加载失败
	loadOpts = append(loadOpts, dsl.WithLenient(), dsl.WithPlaceholders(), dsl.WithMockRepeat(cfg.repeat))
	for _, p := range cfg.provide {
		loadOpts = append(loadOpts, dsl.WithProvide(p))
	}

	// mock 示例值：JSON 对象（变量名 → 值），为每个视图注入 MockResolver。
	// 未提供的变量仍走宽松模式占位。
	if cfg.mock != "" {
		vars, err := loadMockVars(cfg.mock)
		if err != nil {
			s.errs = []error{fmt.Errorf("加载 mock 文件: %w", err)}
			return
		}
		res, err := dsl.Inspect(fsys, files)
		if err != nil {
			s.errs = []error{err}
			return
		}
		for _, v := range res.Views {
			r := dsl.NewMockResolver()
			for name, val := range vars {
				r.SetVar(name, val)
			}
			loadOpts = append(loadOpts, dsl.WithResolver(v.Name, r))
		}
	}

	doc, err := dsl.Load(fsys, files, loadOpts...)
	if err != nil {
		s.errs = []error{err}
		// 保留上一次的 doc
		return
	}

	s.doc = doc
	s.errs = nil

	// 提取视图列表（模板 name，而非文件名）
	s.views = doc.Views()

	// 设置初始视图：优先保留当前视图，其次用配置指定的视图，最后取第一个
	if !contains(s.views, s.view) {
		if cfg.view != "" && contains(s.views, cfg.view) {
			s.view = cfg.view
		} else if len(s.views) > 0 {
			s.view = s.views[0]
		} else {
			s.view = ""
		}
	}
}

// loadMockVars 读取 mock 示例值文件（JSON 对象：变量名 → 值）。
func loadMockVars(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var vars map[string]any
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("解析 JSON: %w", err)
	}
	return vars, nil
}

// reload 执行加载并请求窗口重绘（PR2：热重载后必须 Invalidate）。
func (s *previewState) reload() {
	s.load()
	// 加载完成后请求 UI 重绘，否则文件修改不可见
	if w := s.getWindow(); w != nil {
		w.Invalidate()
	}
}

// getWindow 安全获取窗口引用。
func (s *previewState) getWindow() *mygo.Window {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.win
}

// setWindow 安全设置窗口引用。
func (s *previewState) setWindow(w *mygo.Window) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.win = w
}

// contains 判断字符串切片是否包含目标值。
func contains(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func (s *previewState) render(c *ui.Context) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.renderWithSnapshot(c, s.doc, s.view)
}

// renderWithSnapshot 使用快照的 doc/view 渲染（不持锁访问 state 字段）。
func (s *previewState) renderWithSnapshot(c *ui.Context, doc *dsl.Document, view string) {
	// 基础主题：light/dark。模板自身声明的 theme 在 Render 内覆盖此设置。
	if s.theme == "dark" {
		c.SetTheme(ui.DarkTheme())
	} else {
		c.SetTheme(ui.LightTheme())
	}

	// 错误条
	if len(s.errs) > 0 {
		ui.Column(c).Padding(8).Background(ui.RGB(200, 50, 50)).Children(func() {
			for _, err := range s.errs {
				ui.Text(c, err.Error()).FontSize(11).TextColor(ui.RGB(255, 255, 255))
			}
		})
	}

	// 画廊模式
	if s.cfg.gallery && doc != nil {
		s.renderGallery(c)
		return
	}

	// 渲染文档
	if doc != nil {
		doc.Render(c, view)
	}

	// 状态区（右下角）
	if len(s.events) > 0 {
		ui.Column(c).Padding(4).Children(func() {
			for i := len(s.events) - 1; i >= 0 && i > len(s.events)-5; i-- {
				ui.Text(c, s.events[i]).FontSize(10).TextColor(ui.RGB(128, 128, 128))
			}
		})
	}
}

// renderGallery 画廊模式渲染：为每个模板内组件渲染一块区域。
func (s *previewState) renderGallery(c *ui.Context) {
	// TODO: 实现画廊模式渲染
	// 1. 获取所有模板内组件
	// 2. 为每个组件渲染一块区域
	// 3. 使用 mock 文件中的示例 props
	// 4. emit 只记录到状态区

	ui.Column(c).Padding(16).Gap(16).Children(func() {
		ui.Text(c, "组件画廊").FontSize(18).TextColor(ui.RGB(60, 60, 60))
		ui.Text(c, "（画廊模式尚未完全实现）").FontSize(12).TextColor(ui.RGB(128, 128, 128))

		// 显示 emit 记录
		if len(s.emitLog) > 0 {
			ui.Column(c).Padding(8).Background(ui.RGB(240, 240, 240)).Children(func() {
				ui.Text(c, "Emit 记录:").FontSize(12)
				for i := len(s.emitLog) - 1; i >= 0 && i > len(s.emitLog)-10; i-- {
					ui.Text(c, s.emitLog[i]).FontSize(10).TextColor(ui.RGB(100, 100, 100))
				}
			})
		}
	})
}

func watchDir(watcher *fsnotify.Watcher, dir string, state *previewState) {
	// 添加目录到监听
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			watcher.Add(path)
		}
		return nil
	})

	// 防抖
	var timer *time.Timer
	var mu sync.Mutex

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			// 新建子目录加入监听（PR3）
			if event.Op&fsnotify.Create != 0 {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					watcher.Add(event.Name)
				}
			}
			// 只关注 .mgv 和资源文件
			ext := strings.ToLower(filepath.Ext(event.Name))
			if ext != ".mgv" && ext != ".svg" && ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
				continue
			}

			mu.Lock()
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(100*time.Millisecond, func() {
				state.reload() // PR2: 使用 reload 确保 Invalidate
			})
			mu.Unlock()

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("[preview] 监听错误: %v", err)
		}
	}
}
