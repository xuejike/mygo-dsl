// Package assets 管理 DSL 模板引用的静态资源（SVG、PNG 等）。
package assets

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
)

// Manager 管理静态资源的加载与缓存。
type Manager struct {
	fsys  fs.FS
	mu    sync.RWMutex
	cache map[string]any // 路径 -> 已解码的资源
}

// New 创建资源管理器。
func New(fsys fs.FS) *Manager {
	return &Manager{
		fsys:  fsys,
		cache: make(map[string]any),
	}
}

// Resolve 解析并校验静态资源路径。
// srcPath 是模板中写的路径（如 "./icons/search.svg"），refFile 是引用它的 .mgv 文件。
func (m *Manager) Resolve(srcPath string, refFile string) (string, error) {
	// 拒绝绝对路径和协议 URL
	if path.IsAbs(srcPath) || strings.Contains(srcPath, "://") {
		return "", fmt.Errorf("资源路径只允许相对路径： %q", srcPath)
	}
	if !strings.HasPrefix(srcPath, "./") && !strings.HasPrefix(srcPath, "../") {
		return "", fmt.Errorf("资源路径必须以 ./ 或 ../ 开头：%q", srcPath)
	}

	// 相对引用文件解析
	dir := path.Dir(refFile)
	resolved := path.Clean(path.Join(dir, srcPath))

	// 检查是否越界
	if strings.HasPrefix(resolved, "..") {
		return "", fmt.Errorf("资源路径越界：%q 解析为 %q", srcPath, resolved)
	}

	// 检查扩展名
	ext := strings.ToLower(path.Ext(resolved))
	switch ext {
	case ".svg", ".png", ".jpg", ".jpeg":
		// 合法
	default:
		return "", fmt.Errorf("不支持的资源扩展名 %q（路径 %q）", ext, srcPath)
	}

	// 检查文件是否存在
	_, err := fs.Stat(m.fsys, resolved)
	if err != nil {
		return "", fmt.Errorf("资源不存在：%q（解析为 %q）", srcPath, resolved)
	}

	return resolved, nil
}

// LoadSVG 加载 SVG 资源（缓存）。
func (m *Manager) LoadSVG(resolved string) ([]byte, error) {
	m.mu.RLock()
	if v, ok := m.cache[resolved]; ok {
		m.mu.RUnlock()
		return v.([]byte), nil
	}
	m.mu.RUnlock()

	data, err := fs.ReadFile(m.fsys, resolved)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.cache[resolved] = data
	m.mu.Unlock()

	return data, nil
}

// LoadImage 加载位图资源（缓存）。
func (m *Manager) LoadImage(resolved string) ([]byte, error) {
	return m.LoadSVG(resolved) // 简化：统一返回原始字节
}

// AllSVGs 扫描文件系统中所有 SVG 文件并返回路径到内容的映射。
func (m *Manager) AllSVGs() map[string][]byte {
	result := make(map[string][]byte)
	_ = fs.WalkDir(m.fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if strings.ToLower(path.Ext(p)) == ".svg" {
			data, err := fs.ReadFile(m.fsys, p)
			if err != nil {
				return nil
			}
			result[p] = data
		}
		return nil
	})
	return result
}
