package assets

import (
	"testing"
	"testing/fstest"
)

func TestResolve(t *testing.T) {
	fsys := fstest.MapFS{
		"ui/icons/search.svg": &fstest.MapFile{Data: []byte("<svg></svg>")},
		"ui/images/logo.png":  &fstest.MapFile{Data: []byte("PNG")},
	}
	m := New(fsys)

	tests := []struct {
		name    string
		src     string
		refFile string
		want    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "合法 SVG",
			src:     "./icons/search.svg",
			refFile: "ui/panel.mgv",
			want:    "ui/icons/search.svg",
		},
		{
			name:    "合法 PNG",
			src:     "./images/logo.png",
			refFile: "ui/panel.mgv",
			want:    "ui/images/logo.png",
		},
		{
			name:    "文件不存在",
			src:     "./icons/missing.svg",
			refFile: "ui/panel.mgv",
			wantErr: true,
			errMsg:  "不存在",
		},
		{
			name:    "绝对路径",
			src:     "/etc/passwd",
			refFile: "ui/panel.mgv",
			wantErr: true,
			errMsg:  "相对路径",
		},
		{
			name:    "协议 URL",
			src:     "https://example.com/a.svg",
			refFile: "ui/panel.mgv",
			wantErr: true,
			errMsg:  "相对路径",
		},
		{
			name:    "不支持的扩展名",
			src:     "./icons/data.txt",
			refFile: "ui/panel.mgv",
			wantErr: true,
			errMsg:  "扩展名",
		},
		{
			name:    "路径越界",
			src:     "../../secret.png",
			refFile: "ui/panel.mgv",
			wantErr: true,
			errMsg:  "越界",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := m.Resolve(tc.src, tc.refFile)
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				if tc.errMsg != "" && !containsStr(err.Error(), tc.errMsg) {
					t.Errorf("错误不含 %q: %v", tc.errMsg, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("不期望错误: %v", err)
			}
			if got != tc.want {
				t.Errorf("得到 %q，期望 %q", got, tc.want)
			}
		})
	}
}

func TestLoadSVGCache(t *testing.T) {
	fsys := fstest.MapFS{
		"ui/icons/search.svg": &fstest.MapFile{Data: []byte("<svg>test</svg>")},
	}
	m := New(fsys)

	data1, err := m.LoadSVG("ui/icons/search.svg")
	if err != nil {
		t.Fatal(err)
	}
	data2, err := m.LoadSVG("ui/icons/search.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(data1) != string(data2) {
		t.Error("缓存应返回相同数据")
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
