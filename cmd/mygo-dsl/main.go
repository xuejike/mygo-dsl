// mygo-dsl 命令行：check 校验 .mgv 文件，components 列出已注册组件，inspect 导出模板树 JSON，validate 提供详细诊断。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/vmdesc"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl <check|components|inspect|validate|generate-vm> [options] [file.mgv...]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "用法: mygo-dsl check [--lenient] [--schema file.json] [--strict-ns] [--strict-props] <file.mgv...>")
			os.Exit(1)
		}
		os.Exit(checkCommand(os.Args[2:]))
	case "components":
		listComponents()
	case "inspect":
		os.Exit(inspectCommand(os.Args[2:]))
	case "validate":
		os.Exit(validateCommand(os.Args[2:]))
	case "generate-vm":
		os.Exit(generateVMCommand(os.Args[2:]))
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", os.Args[1])
		os.Exit(1)
	}
}

// inspectCommand 处理 inspect 子命令：导出模板树 JSON（静态分析用，无需 ViewModel）。
func inspectCommand(args []string) int {
	var (
		out   string
		files []string
	)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--out":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--out 需要参数")
				return 1
			}
			i++
			out = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "未知选项: %s\n", arg)
				return 1
			}
			files = append(files, arg)
		}
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl inspect [--out file.json] <file.mgv...>")
		return 1
	}

	// 按目录分组（与 check 一致）
	filesByDir := make(map[string][]string)
	var dirs []string
	for _, f := range files {
		dir := filepath.Dir(f)
		if _, ok := filesByDir[dir]; !ok {
			dirs = append(dirs, dir)
		}
		filesByDir[dir] = append(filesByDir[dir], filepath.Base(f))
	}
	sort.Strings(dirs)

	merged := &dsl.InspectResult{Version: dsl.InspectSchemaVersion}
	for _, dir := range dirs {
		res, err := dsl.Inspect(os.DirFS(dir), filesByDir[dir])
		if err != nil {
			fmt.Fprintf(os.Stderr, "解析失败: %v\n", err)
			return 1
		}
		merged.Views = append(merged.Views, res.Views...)
		merged.Components = append(merged.Components, res.Components...)
	}
	sort.Slice(merged.Views, func(i, j int) bool { return merged.Views[i].Name < merged.Views[j].Name })

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "序列化失败: %v\n", err)
		return 1
	}
	data = append(data, '\n')
	if out == "" {
		_, err = os.Stdout.Write(data)
	} else {
		err = os.WriteFile(out, data, 0644)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "写入失败: %v\n", err)
		return 1
	}
	return 0
}

// checkCommand 处理 check 子命令。
func checkCommand(args []string) int {
	var (
		lenient     bool
		schema      string
		strictNs    bool
		strictProps bool
		files       []string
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
		case "--strict-props":
			strictProps = true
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

	return checkFiles(files, lenient, schema, strictNs, strictProps)
}

// checkFiles 校验 .mgv 文件。
func checkFiles(files []string, lenient bool, schemaFile string, strictNs, strictProps bool) int {
	failed := false

	// 构建 Check 选项
	var opts []dsl.CheckOption
	if lenient {
		opts = append(opts, dsl.WithCheckLenient())
	}
	if strictNs {
		opts = append(opts, dsl.WithStrictNs())
	}
	if strictProps {
		opts = append(opts, dsl.WithCheckStrictProps())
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
	// G1 修复：按目录分组文件
	if len(files) == 0 {
		return 0
	}

	// 按目录分组
	filesByDir := make(map[string][]string)
	for _, f := range files {
		dir := filepath.Dir(f)
		filesByDir[dir] = append(filesByDir[dir], filepath.Base(f))
	}

	// 对每个目录执行 Check
	for dir, baseFiles := range filesByDir {
		result := dsl.Check(os.DirFS(dir), baseFiles, opts...)

		// 输出结果
		for _, err := range result.Errors {
			fmt.Fprintf(os.Stderr, "%s: %v\n", dir, err)
			failed = true
		}
		for _, warn := range result.Warnings {
			fmt.Fprintf(os.Stderr, "%s: 警告: %s\n", dir, warn)
		}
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

// ValidateIssue 描述一个检测发现的问题或警告。
type ValidateIssue struct {
	Severity  string `json:"severity"`  // "error" 或 "warning"
	Message   string `json:"message"`   // 问题描述
	File      string `json:"file"`      // 文件名
	Line      int    `json:"line"`      // 行号
	Column    int    `json:"column"`    // 列号
	Suggestion string `json:"suggestion,omitempty"` // 修复建议
}

// ValidateResult 是 validate 命令的输出。
type ValidateResult struct {
	Valid    bool            `json:"valid"`    // 是否通过验证
	Issues   []ValidateIssue `json:"issues"`   // 问题列表
	Summary  ValidateSummary `json:"summary"`  // 统计摘要
}

// ValidateSummary 提供验证结果的统计信息。
type ValidateSummary struct {
	TotalFiles   int `json:"totalFiles"`   // 总文件数
	ValidFiles   int `json:"validFiles"`   // 有效文件数
	InvalidFiles int `json:"invalidFiles"` // 无效文件数
	ErrorCount   int `json:"errorCount"`   // 错误总数
	WarningCount int `json:"warningCount"` // 警告总数
}

// validateCommand 处理 validate 子命令：提供详细诊断信息，支持 JSON 输出。
func validateCommand(args []string) int {
	var (
		jsonOutput bool
		schema     string
		vmFile     string
		files      []string
	)

	// 解析选项
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			jsonOutput = true
		case "--schema":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--schema 需要参数")
				return 1
			}
			i++
			schema = args[i]
		case "--vm":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--vm 需要参数")
				return 1
			}
			i++
			vmFile = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "未知选项: %s\n", arg)
				return 1
			}
			files = append(files, arg)
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl validate [--json] [--schema file.json] [--vm vm.json] <file.mgv...>")
		return 1
	}

	return validateFiles(files, jsonOutput, schema, vmFile)
}

// validateFiles 对 .mgv 文件进行详细验证。
func validateFiles(files []string, jsonOutput bool, schemaFile string, vmFile string) int {
	result := &ValidateResult{
		Valid:  true,
		Issues: []ValidateIssue{},
		Summary: ValidateSummary{
			TotalFiles: len(files),
		},
	}

	// 构建 Check 选项
	var opts []dsl.CheckOption
	opts = append(opts, dsl.WithCheckStrictProps()) // validate 默认严格检查属性

	// 加载 Schema
	if schemaFile != "" {
		schema, err := loadSchema(schemaFile)
		if err != nil {
			if jsonOutput {
				result.Valid = false
				result.Issues = append(result.Issues, ValidateIssue{
					Severity: "error",
					Message:  fmt.Sprintf("加载 Schema 失败: %v", err),
				})
				printValidateResult(result, true)
				return 1
			}
			fmt.Fprintf(os.Stderr, "加载 Schema 失败: %v\n", err)
			return 1
		}
		opts = append(opts, dsl.WithSchema(*schema))
	}

	// 加载 ViewModel 描述
	var vmDesc *vmdesc.Descriptor
	if vmFile != "" {
		var err error
		vmDesc, err = vmdesc.Load(vmFile)
		if err != nil {
			if jsonOutput {
				result.Valid = false
				result.Issues = append(result.Issues, ValidateIssue{
					Severity: "error",
					Message:  fmt.Sprintf("加载 ViewModel 描述失败: %v", err),
				})
				printValidateResult(result, true)
				return 1
			}
			fmt.Fprintf(os.Stderr, "加载 ViewModel 描述失败: %v\n", err)
			return 1
		}
	}

	// 按目录分组
	filesByDir := make(map[string][]string)
	var invalidFiles int
	for _, f := range files {
		dir := filepath.Dir(f)
		filesByDir[dir] = append(filesByDir[dir], filepath.Base(f))
	}

	// 对每个目录执行 Check
	for dir, baseFiles := range filesByDir {
		checkResult := dsl.Check(os.DirFS(dir), baseFiles, opts...)

		// 处理错误
		for _, err := range checkResult.Errors {
			result.Valid = false
			issue := parseErrorToIssue(err, dir)
			result.Issues = append(result.Issues, issue)
			result.Summary.ErrorCount++
		}

		// 处理警告
		for _, warn := range checkResult.Warnings {
			issue := ValidateIssue{
				Severity: "warning",
				Message:  warn,
				File:     dir,
			}
			result.Issues = append(result.Issues, issue)
			result.Summary.WarningCount++
		}

		if len(checkResult.Errors) > 0 {
			invalidFiles++
		}
	}

	// ViewModel 交叉验证
	if vmDesc != nil {
		vmIssues := validateWithVM(files, vmDesc)
		for _, issue := range vmIssues {
			if issue.Severity == "error" {
				result.Valid = false
				result.Summary.ErrorCount++
			} else {
				result.Summary.WarningCount++
			}
			result.Issues = append(result.Issues, issue)
		}
	}

	result.Summary.InvalidFiles = invalidFiles
	result.Summary.ValidFiles = len(files) - invalidFiles

	// 输出结果
	printValidateResult(result, jsonOutput)

	if !result.Valid {
		return 1
	}
	return 0
}

// validateWithVM 使用 ViewModel 描述验证 DSL 文件。
func validateWithVM(files []string, vmDesc *vmdesc.Descriptor) []ValidateIssue {
	var issues []ValidateIssue

	// 使用 Inspect 获取 DSL 结构
	filesByDir := make(map[string][]string)
	for _, f := range files {
		dir := filepath.Dir(f)
		filesByDir[dir] = append(filesByDir[dir], filepath.Base(f))
	}

	for dir, baseFiles := range filesByDir {
		inspectResult, err := dsl.Inspect(os.DirFS(dir), baseFiles)
		if err != nil {
			issues = append(issues, ValidateIssue{
				Severity: "error",
				Message:  fmt.Sprintf("解析 DSL 失败: %v", err),
				File:     dir,
			})
			continue
		}

		// 验证每个视图
		for _, view := range inspectResult.Views {
			// 检查视图是否有关联的 ViewModel
			vm, ok := vmDesc.ViewModels[view.Name]
			if !ok {
				// 视图没有关联的 ViewModel，跳过 VM 验证
				continue
			}

			// 收集 DSL 中的引用
			refs := collectRefsFromInspect(&view)

			// 验证引用
			errs := vmDesc.ValidateDSL(view.Name, refs)
			for _, err := range errs {
				issue := parseErrorToIssue(err, dir)
				issue.Suggestion = generateVMSuggestion(issue.Message)
				issues = append(issues, issue)
			}

			// 检查 ViewModel 中未使用的字段（警告）
			usedFields := make(map[string]bool)
			for _, ref := range refs.Vars {
				usedFields[ref.Name] = true
			}
			for _, ref := range refs.VModels {
				usedFields[ref.Name] = true
			}
			for fieldName := range vm.Fields {
				if !usedFields[fieldName] {
					issues = append(issues, ValidateIssue{
						Severity: "warning",
						Message:  fmt.Sprintf("ViewModel %q 的字段 %q 未在视图 %q 中使用", vm.Type, fieldName, view.Name),
						File:     dir,
					})
				}
			}
		}
	}

	return issues
}

// collectRefsFromInspect 从 Inspect 结果中收集引用。
func collectRefsFromInspect(view *dsl.InspectView) *vmdesc.DSLRefs {
	refs := &vmdesc.DSLRefs{}
	collectRefsFromNode(view.Root, refs)
	return refs
}

// collectRefsFromNode 递归收集节点中的引用。
func collectRefsFromNode(node *dsl.InspectNode, refs *vmdesc.DSLRefs) {
	if node == nil {
		return
	}

	// 收集动态属性中的变量和函数
	for _, expr := range node.DynamicProps {
		collectRefsFromExpr(expr, node.Pos, refs)
	}

	// 收集事件中的动作（事件的值是动作名）
	for _, actionName := range node.Events {
		if actionName != "" {
			refs.Actions = append(refs.Actions, vmdesc.Ref{
				Name: actionName,
				Pos:  node.Pos,
			})
		}
	}

	// 收集 v-model 中的字段
	for _, fieldName := range node.VModels {
		if fieldName != "" {
			refs.VModels = append(refs.VModels, vmdesc.VModelRef{
				Name: fieldName,
				Pos:  node.Pos,
			})
		}
	}

	// 收集插值中的引用
	for _, expr := range node.Interpolations {
		collectRefsFromExpr(expr, node.Pos, refs)
	}

	// 收集 v-if/v-for 中的引用
	if node.VIf != "" {
		collectRefsFromExpr(node.VIf, node.Pos, refs)
	}
	if node.VFor != "" {
		collectRefsFromExpr(node.VFor, node.Pos, refs)
	}

	// 递归处理子节点
	for _, child := range node.Children {
		collectRefsFromNode(child, refs)
	}
}

// collectRefsFromExpr 从表达式中收集引用。
func collectRefsFromExpr(expr string, pos string, refs *vmdesc.DSLRefs) {
	// 简单的词法分析：提取标识符
	// 这是一个简化实现，实际应该使用完整的表达式解析器
	words := tokenizeExpr(expr)
	for i, word := range words {
		// 跳过关键字和字面量
		if isKeywordOrLiteral(word) {
			continue
		}
		// 第一个字符是小写字母，可能是变量或函数
		if len(word) > 0 && word[0] >= 'a' && word[0] <= 'z' {
			// 检查是否是函数调用（后面跟着 '('）
			isFunc := false
			if i+1 < len(words) && words[i+1] == "(" {
				isFunc = true
			}
			// 检查原始表达式中是否是函数调用
			if strings.Contains(expr, word+"(") {
				isFunc = true
			}
			
			if isFunc {
				refs.Functions = append(refs.Functions, vmdesc.Ref{
					Name: word,
					Pos:  pos,
				})
			} else {
				refs.Vars = append(refs.Vars, vmdesc.Ref{
					Name: word,
					Pos:  pos,
				})
			}
		}
	}
}

// tokenizeExpr 简单的表达式分词。
func tokenizeExpr(expr string) []string {
	var tokens []string
	var current strings.Builder
	inString := false
	stringChar := rune(0)
	
	for _, ch := range expr {
		// 处理字符串字面量
		if (ch == '"' || ch == '\'') && !inString {
			inString = true
			stringChar = ch
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			continue
		}
		if inString {
			if ch == stringChar {
				inString = false
			}
			continue // 跳过字符串内容
		}
		
		// 处理标识符和数字
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' {
			current.WriteRune(ch)
		} else {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			// 保留括号作为标记
			if ch == '(' || ch == ')' {
				tokens = append(tokens, string(ch))
			}
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

// isKeywordOrLiteral 检查是否是关键字或字面量。
func isKeywordOrLiteral(word string) bool {
	keywords := map[string]bool{
		"true": true, "false": true, "nil": true,
		"if": true, "else": true, "in": true,
		"and": true, "or": true, "not": true,
		"range": true, "len": true, "t": true, "icon": true,
	}
	return keywords[word]
}

// generateVMSuggestion 根据 ViewModel 相关错误生成修复建议。
func generateVMSuggestion(message string) string {
	msg := strings.ToLower(message)
	if strings.Contains(msg, "不在 viewmodel") {
		return "检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误"
	}
	if strings.Contains(msg, "只读") {
		return "只读字段不能用于 v-model，请移除 readonly 标记或使用其他字段"
	}
	if strings.Contains(msg, "类型不匹配") {
		return "检查 v-model 字段类型是否与组件期望的类型匹配"
	}
	return ""
}

// parseErrorToIssue 将错误解析为 ValidateIssue。
func parseErrorToIssue(err error, defaultFile string) ValidateIssue {
	issue := ValidateIssue{
		Severity: "error",
		Message:  err.Error(),
		File:     defaultFile,
	}

	// 尝试解析错误信息中的位置信息（格式：file:line:column: message）
	parts := strings.SplitN(err.Error(), ":", 4)
	if len(parts) >= 3 {
		// 尝试解析行号和列号
		if line := parseInt(parts[1]); line > 0 {
			issue.Line = line
		}
		if col := parseInt(parts[2]); col > 0 {
			issue.Column = col
		}
		if len(parts) >= 4 {
			issue.Message = strings.TrimSpace(parts[3])
		}
		// 第一部分是文件名
		issue.File = parts[0]
	}

	// 根据错误内容提供修复建议
	issue.Suggestion = generateSuggestion(issue.Message)

	return issue
}

// parseInt 安全地解析整数。
func parseInt(s string) int {
	s = strings.TrimSpace(s)
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// generateSuggestion 根据错误信息生成修复建议。
func generateSuggestion(message string) string {
	msg := strings.ToLower(message)
	
	if strings.Contains(msg, "未知组件") {
		return "检查组件名称是否正确，或使用 'mygo-dsl components' 查看可用组件列表"
	}
	if strings.Contains(msg, "未声明的属性") || strings.Contains(msg, "属性类型错误") {
		return "检查属性名称和类型是否正确，或使用 'mygo-dsl components' 查看组件的属性定义"
	}
	if strings.Contains(msg, "变量") && strings.Contains(msg, "不在 Schema 中") {
		return "检查变量名是否在 Schema 中声明，或检查拼写错误"
	}
	if strings.Contains(msg, "动作") && strings.Contains(msg, "不在 Schema 中") {
		return "检查动作名是否在 Schema 中声明，或检查拼写错误"
	}
	if strings.Contains(msg, "表达式语法错误") || strings.Contains(msg, "解析失败") {
		return "检查表达式语法是否正确，支持字面量、标识符、成员/方法调用、一元/二元/三元运算"
	}
	if strings.Contains(msg, "视图重名") {
		return "确保每个 <template> 的 name 属性唯一"
	}
	if strings.Contains(msg, "命名空间") {
		return "检查命名空间声明是否正确，或使用完整前缀（如 ui:button）"
	}
	
	return ""
}

// printValidateResult 输出验证结果。
func printValidateResult(result *ValidateResult, jsonOutput bool) {
	if jsonOutput {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "JSON 序列化失败: %v\n", err)
			return
		}
		fmt.Println(string(data))
		return
	}

	// 人类可读格式
	if len(result.Issues) == 0 {
		fmt.Printf("✓ 验证通过 (%d 个文件)\n", result.Summary.TotalFiles)
		return
	}

	fmt.Printf("✗ 验证失败 (%d 个文件, %d 错误, %d 警告)\n\n",
		result.Summary.TotalFiles,
		result.Summary.ErrorCount,
		result.Summary.WarningCount)

	for _, issue := range result.Issues {
		// 位置信息
		location := issue.File
		if issue.Line > 0 {
			location = fmt.Sprintf("%s:%d", issue.File, issue.Line)
			if issue.Column > 0 {
				location = fmt.Sprintf("%s:%d", location, issue.Column)
			}
		}

		// 严重性标记
		severity := "✗"
		if issue.Severity == "warning" {
			severity = "!"
		}

		fmt.Printf("%s %s: %s\n", severity, location, issue.Message)
		if issue.Suggestion != "" {
			fmt.Printf("  建议: %s\n", issue.Suggestion)
		}
	}
}

// generateVMCommand 处理 generate-vm 子命令：从 Go 代码生成 ViewModel 描述文件。
func generateVMCommand(args []string) int {
	var (
		output   string
		viewName string
	)

	// 解析选项
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--output", "-o":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--output 需要参数")
				return 1
			}
			i++
			output = args[i]
		case "--view", "-v":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "--view 需要参数")
				return 1
			}
			i++
			viewName = args[i]
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(os.Stderr, "未知选项: %s\n", arg)
				return 1
			}
			// 忽略包路径参数（当前版本不支持自动分析）
		}
	}

	if output == "" {
		fmt.Fprintln(os.Stderr, "用法: mygo-dsl generate-vm --output vm.json [--view viewName] <package-path>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "注意：当前版本需要手动创建 VM 描述文件。")
		fmt.Fprintln(os.Stderr, "请参考 docs/vm-descriptor-spec.md 了解文件格式。")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "示例 VM 描述文件：")
		fmt.Fprintln(os.Stderr, `{
  "version": 1,
  "viewModels": {
    "settings": {
      "type": "SettingsVM",
      "fields": {
        "autoStart": {"type": "boolean"},
        "query": {"type": "string"}
      },
      "actions": {
        "save": {},
        "search": {}
      },
      "functions": {
        "title": {"returns": "string"}
      }
    }
  }
}`)
		return 1
	}

	// 创建示例文件
	desc := vmdesc.NewDescriptor()
	if viewName != "" {
		desc.ViewModels[viewName] = &vmdesc.ViewModelDesc{
			Type:      "ExampleVM",
			Fields:    map[string]*vmdesc.FieldDesc{},
			Actions:   map[string]*vmdesc.MethodDesc{},
			Functions: map[string]*vmdesc.MethodDesc{},
		}
	}

	if err := desc.Save(output); err != nil {
		fmt.Fprintf(os.Stderr, "保存失败: %v\n", err)
		return 1
	}

	fmt.Printf("✓ 已生成 ViewModel 描述文件: %s\n", output)
	fmt.Println("请根据实际 ViewModel 结构编辑该文件。")
	return 0
}
