// mygo-dsl-preview 命令：独立预览 DSL 模板。
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/xuejike/mygo-dsl/internal/preview"
)

func main() {
	var opts []preview.Option
	var files []string
	listComponents := false

	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--view":
			i++
			if i < len(args) {
				opts = append(opts, preview.WithView(args[i]))
			}
		case "--size":
			i++
			if i < len(args) {
				parts := strings.SplitN(args[i], "x", 2)
				if len(parts) == 2 {
					w, _ := strconv.Atoi(parts[0])
					h, _ := strconv.Atoi(parts[1])
					if w > 0 && h > 0 {
						opts = append(opts, preview.WithSize(w, h))
					}
				}
			}
		case "--theme":
			i++
			// TODO: pass theme option
		case "--mock":
			i++
			if i < len(args) {
				opts = append(opts, preview.WithMock(args[i]))
			}
		case "--repeat":
			i++
			// TODO: pass repeat option
		case "--components":
			listComponents = true
		case "--gallery":
			opts = append(opts, preview.WithGallery())
		default:
			files = append(files, args[i])
		}
	}

	if listComponents {
		// TODO: 列出已注册组件
		fmt.Println("已注册组件列表")
		return
	}

	if len(files) > 0 {
		opts = append(opts, preview.WithDir(files[0]))
	}

	preview.Run(opts...)
}
