// Package preview 提供 DSL 模板的独立预览功能。
package preview

import (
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
	repeat  int
	provide []any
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

	// 启动 mygo 窗口
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:    "DSL Preview",
		Width:    cfg.size[0],
		Height:   cfg.size[1],
		Content:  ui.View(func(c *ui.Context) {
			state.render(c)
		}),
	})
	w.Show()
	mygo.App.Run()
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
			files = append(files, rel)
		}
		return nil
	})

	if len(files) == 0 {
		s.errs = []error{fmt.Errorf("目录 %q 中没有 .mgv 文件", dir)}
		return
	}

	fsys := os.DirFS(dir)
	var loadOpts []dsl.LoadOption
	loadOpts = append(loadOpts, dsl.WithLenient())
	for _, p := range cfg.provide {
		loadOpts = append(loadOpts, dsl.WithProvide(p))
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

	// 错误条
	if len(s.errs) > 0 {
		ui.Column(c).Padding(8).Background(ui.RGB(200, 50, 50)).Children(func() {
			for _, err := range s.errs {
				ui.Text(c, err.Error()).FontSize(11).TextColor(ui.RGB(255, 255, 255))
			}
		})
	}

	// 渲染文档
	if s.doc != nil {
		s.doc.Render(c, s.view)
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
				state.load()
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
