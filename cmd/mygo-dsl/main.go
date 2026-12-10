// mygo-dsl 命令行：check 校验 .mgv 文件，components 列出已注册组件。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xuejike/mygo-dsl/dsl"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl <check|components> [options] [file.mgv...]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "用法: mygo-dsl check [--lenient] [--schema file.json] [--strict-ns] <file.mgv...>")
			os.Exit(1)
		}
		os.Exit(checkCommand(os.Args[2:]))
	case "components":
		listComponents()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		os.Exit(1)
	}
}

// checkCommand 处理 check 子命令。
func checkCommand(args []string) int {
	var (
		lenient  bool
		schema   string
		strictNs bool
		files    []string
	)

	// 解析选项
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--lenient":
			lenient = true
		case "--schema":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--schema 需要参数")
				return 1
			}
			i++
			schema = args[i]
		case "--strict-ns":
			strictNs = true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "未知选项: %s\n", arg)
				return 1
			}
			files = append(files, arg)
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "没有指定文件")
		return 1
	}

	return checkFiles(files, lenient, schema, strictNs)
}

// checkFiles 校验 .mgv 文件。
func checkFiles(files []string, lenient bool, schemaFile string, strictNs bool) int {
	failed := false

	// 构建 Check 选项
	var opts []dsl.CheckOption
	if lenient {
		opts = append(opts, dsl.WithCheckLenient())
	}
	if strictNs {
		opts = append(opts, dsl.WithStrictNs())
	}

	// 加载 Schema
	if schemaFile != "" {
		schema, err := loadSchema(schemaFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "加载 Schema 失败: %v\n", err)
			return 1
		}
		opts = append(opts, dsl.WithSchema(*schema))
	}

	// 确定文件系统
	// 假设所有文件在同一目录
	if len(files) == 0 {
		return 0
	}

	dir := filepath.Dir(files[0])
	baseFiles := make([]string, len(files))
	for i, f := range files {
		baseFiles[i] = filepath.Base(f)
	}

	// 执行 Check
	result := dsl.Check(os.DirFS(dir), baseFiles, opts...)

	// 输出结果
	for _, err := range result.Errors {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		failed = true
	}
	for _, warn := range result.Warnings {
		fmt.Fprintf(os.Stderr, "警告: %s\n", warn)
	}

	if !failed {
		for _, f := range files {
			fmt.Printf("%s: 校验通过\n", f)
		}
	}

	if failed {
		return 1
	}
	return 0
}

// loadSchema 从 JSON 文件加载 Schema。
func loadSchema(path string) (*dsl.Schema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var schema struct {
		Vars    []string `json:"vars"`
		Actions []string `json:"actions"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}

	return &dsl.Schema{
		Vars:    schema.Vars,
		Actions: schema.Actions,
	}, nil
}

// listComponents 按命名空间分组打印已注册组件及其属性、v-model、事件。
func listComponents() {
	comps := dsl.ListComponents()
	// 按命名空间分组（核心组件为空命名空间，排最前）
	groups := map[string][]dsl.ComponentInfo{}
	var nsList []string
	for _, c := range comps {
		if _, ok := groups[c.Namespace]; !ok {
			nsList = append(nsList, c.Namespace)
		}
		groups[c.Namespace] = append(groups[c.Namespace], c)
	}
	sort.Strings(nsList)
	for _, ns := range nsList {
		if ns == "" {
			fmt.Println("== 核心组件 ==")
		} else {
			fmt.Printf("== %s: ==\n", ns)
		}
		for _, c := range groups[ns] {
			fmt.Printf("%s", c.Tag)
			if c.IsContainer {
				fmt.Print(" (容器)")
			}
			fmt.Println()
			for _, p := range c.Props {
				fmt.Printf("  %s: %s\n", p.Name, p.Type)
			}
			for _, m := range c.Models {
				if m.Name == "" {
					fmt.Printf("  v-model: %s\n", m.Type)
				} else {
					fmt.Printf("  v-model:%s: %s\n", m.Name, m.Type)
				}
			}
			for _, e := range c.Events {
				fmt.Printf("  @%s\n", e)
			}
		}
	}
}