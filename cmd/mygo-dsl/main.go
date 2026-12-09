// mygo-dsl 命令行：check 校验 .mgv 文件，components 列出已注册组件。
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuejike/mygo-dsl/dsl"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl <check|components> [file.mgv...]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "用法: mygo-dsl check <file.mgv...>")
			os.Exit(1)
		}
		os.Exit(checkFiles(os.Args[2:]))
	case "components":
		listComponents()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		os.Exit(1)
	}
}

// checkFiles 以宽松模式逐个校验 .mgv（跳过 ViewModel 校验，保留语法/组件/属性/资源校验）。
// 注意：项目自定义组件需在该项目的测试中注册后校验（见 openDitto ui_check_test.go）。
func checkFiles(files []string) int {
	failed := false
	for _, f := range files {
		dir := filepath.Dir(f)
		base := filepath.Base(f)
		_, err := dsl.Load(os.DirFS(dir), []string{base}, dsl.WithLenient())
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			failed = true
			continue
		}
		fmt.Printf("%s: 校验通过\n", f)
	}
	if failed {
		return 1
	}
	return 0
}

// listComponents 打印已注册组件及其属性、事件。
func listComponents() {
	for _, c := range dsl.ListComponents() {
		fmt.Printf("%s", c.Tag)
		if c.IsContainer {
			fmt.Print(" (容器)")
		}
		fmt.Println()
		for _, p := range c.Props {
			fmt.Printf("  %s: %s\n", p.Name, p.Type)
		}
		for _, e := range c.Events {
			fmt.Printf("  @%s\n", e)
		}
	}
}