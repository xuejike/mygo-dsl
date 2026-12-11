package dsl

import (
	"os/exec"
	"strings"
	"testing"
)

// TestNoOnevraDependency 验证核心库的依赖闭包不含 onevra：
// onevra 组件只能经扩展库 mygo-dsl-onevra 引入。
func TestNoOnevraDependency(t *testing.T) {
	if testing.Short() {
		t.Skip("短模式跳过依赖检查")
	}
	out, err := exec.Command("go", "list", "-deps", "github.com/xuejike/mygo-dsl/...").Output()
	if err != nil {
		t.Fatalf("go list 失败: %v", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "oneo-me/onevra") {
			t.Errorf("核心库依赖了 onevra: %s", line)
		}
	}
}
