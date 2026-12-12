// mygo-dsl-preview 命令：独立预览 DSL 模板。
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/internal/preview"
)

// parsedArgs 是解析后的命令行参数
type parsedArgs struct {
	opts           []preview.Option
	files          []string
	listComponents bool
}

// parseArgs 解析命令行参数
func parseArgs(args []string) parsedArgs {
	var result parsedArgs

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--view":
			i++
			if i < len(args) {
				result.opts = append(result.opts, preview.WithView(args[i]))
			}
		case "--size":
			i++
			if i < len(args) {
				parts := strings.SplitN(args[i], "x", 2)
				if len(parts) == 2 {
					w, _ := strconv.Atoi(parts[0])
					h, _ := strconv.Atoi(parts[1])
					if w > 0 && h > 0 {
						result.opts = append(result.opts, preview.WithSize(w, h))
					}
				}
			}
		case "--theme":
			i++
			if i < len(args) {
				result.opts = append(result.opts, preview.WithTheme(args[i]))
			}
		case "--mock":
			i++
			if i < len(args) {
				result.opts = append(result.opts, preview.WithMock(args[i]))
			}
		case "--capture":
			i++
			if i < len(args) {
				result.opts = append(result.opts, preview.WithCapture(args[i]))
			}
		case "--exit":
			result.opts = append(result.opts, preview.WithExit())
		case "--settle":
			i++
			if i < len(args) {
				if ms, err := strconv.Atoi(args[i]); err == nil && ms > 0 {
					result.opts = append(result.opts, preview.WithSettle(time.Duration(ms)*time.Millisecond))
				}
			}
		case "--repeat":
			i++
			if i < len(args) {
				if n, err := strconv.Atoi(args[i]); err == nil && n >= 0 {
					result.opts = append(result.opts, preview.WithRepeat(n))
				} else {
					fmt.Fprintf(os.Stderr, "警告: --repeat 需要非负整数，得到 %q\n", args[i])
				}
			}
		case "--components":
			result.listComponents = true
		case "--gallery":
			result.opts = append(result.opts, preview.WithGallery())
		default:
			result.files = append(result.files, args[i])
		}
	}

	return result
}

func main() {
	parsed := parseArgs(os.Args[1:])

	if parsed.listComponents {
		// G2 修复：实现列出已注册组件
		for _, info := range dsl.ListComponents() {
			fmt.Printf("%s", info.Tag)
			if info.Namespace != "" {
				fmt.Printf(" (ns: %s)", info.Namespace)
			}
			fmt.Println()
		}
		return
	}

	if len(parsed.files) > 0 {
		parsed.opts = append(parsed.opts, preview.WithDir(parsed.files[0]))
	}

	preview.Run(parsed.opts...)
}
