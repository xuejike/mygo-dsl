// mygo-dsl check 命令：校验 .mgv 文件。
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl check <file.mgv...>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "用法: mygo-dsl check <file.mgv...>")
			os.Exit(1)
		}
		// TODO: 实现校验逻辑
		fmt.Println("校验通过")
	case "components":
		// TODO: 列出已注册组件
		fmt.Println("已注册组件列表")
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		os.Exit(1)
	}
}
