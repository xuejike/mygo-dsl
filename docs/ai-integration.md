# AI 工具集成 validate 命令指南

## 概述

`validate` 命令的 JSON 输出格式专为 AI 工具设计，提供结构化的验证结果，方便 AI 解析并提供修复建议。支持 DSL 语法验证和 DSL 与 ViewModel 一致性验证。

## JSON 输出结构

```json
{
  "valid": boolean,           // 是否通过验证
  "issues": [                 // 问题列表
    {
      "severity": "error|warning",  // 严重性
      "message": "string",          // 问题描述
      "file": "string",             // 文件名
      "line": number,               // 行号
      "column": number,             // 列号
      "suggestion": "string"        // 修复建议（可选）
    }
  ],
  "summary": {                // 统计摘要
    "totalFiles": number,
    "validFiles": number,
    "invalidFiles": number,
    "errorCount": number,
    "warningCount": number
  }
}
```

## ViewModel 验证

使用 `--vm` 参数可以验证 DSL 和 ViewModel 的一致性：

```bash
mygo-dsl validate --json --vm settings.vm.json settings.mgv
```

ViewModel 描述文件（`.vm.json`）描述了 ViewModel 的字段、动作和函数，使检测程序可以在不运行 Go 代码的情况下验证 DSL 和 VM 的一致性。

### ViewModel 描述文件格式

```json
{
  "version": 1,
  "viewModels": {
    "viewName": {
      "type": "SettingsVM",
      "fields": {
        "fieldName": {
          "type": "string|number|boolean|array|object",
          "readonly": false,
          "goType": "string"
        }
      },
      "actions": {
        "actionName": {
          "params": [],
          "returns": ""
        }
      },
      "functions": {
        "funcName": {
          "params": [],
          "returns": "string"
        }
      }
    }
  }
}
```

### ViewModel 验证内容

使用 `--vm` 参数时，会验证以下内容：

1. **变量存在性**：DSL 中引用的变量必须在 ViewModel 的 fields 中声明
2. **动作存在性**：DSL 中引用的动作必须在 ViewModel 的 actions 中声明
3. **函数存在性**：DSL 中引用的函数必须在 ViewModel 的 functions 中声明
4. **v-model 类型匹配**：v-model 绑定的字段类型必须与组件期望的类型匹配
5. **只读检查**：v-model 不能绑定到 readonly 字段
6. **未使用字段**：ViewModel 中未在 DSL 中使用的字段会产生警告

### ViewModel 验证错误示例

```json
{
  "valid": false,
  "issues": [
    {
      "severity": "error",
      "message": "变量 \"unknownVar\" 不在 ViewModel \"SettingsVM\" 中",
      "file": "settings.mgv",
      "line": 3,
      "column": 5,
      "suggestion": "检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误"
    },
    {
      "severity": "error",
      "message": "v-model 字段 \"readonlyField\" 是只读的",
      "file": "settings.mgv",
      "line": 4,
      "column": 5,
      "suggestion": "只读字段不能用于 v-model，请移除 readonly 标记或使用其他字段"
    }
  ],
  "summary": {
    "totalFiles": 1,
    "validFiles": 0,
    "invalidFiles": 1,
    "errorCount": 2,
    "warningCount": 0
  }
}
```

## AI 工作流示例

### 1. 验证并解析结果

```python
import subprocess
import json

def validate_dsl_for_ai(file_path):
    """验证 DSL 文件并返回 AI 可处理的结构化数据"""
    result = subprocess.run(
        ["mygo-dsl", "validate", "--json", file_path],
        capture_output=True,
        text=True
    )
    
    data = json.loads(result.stdout)
    
    if data["valid"]:
        return {
            "status": "success",
            "message": "DSL 验证通过",
            "summary": data["summary"]
        }
    
    # 构建 AI 友好的错误报告
    ai_report = {
        "status": "error",
        "message": f"发现 {data['summary']['errorCount']} 个错误",
        "issues": []
    }
    
    for issue in data["issues"]:
        ai_issue = {
            "type": issue["severity"],
            "location": f"{issue['file']}:{issue['line']}:{issue['column']}",
            "problem": issue["message"],
            "fix": issue.get("suggestion", "需要手动检查")
        }
        ai_report["issues"].append(ai_issue)
    
    return ai_report
```

### 2. AI 辅助修复流程

```python
def ai_assisted_fix(file_path):
    """AI 辅助修复 DSL 文件"""
    # 1. 验证文件
    validation = validate_dsl_for_ai(file_path)
    
    if validation["status"] == "success":
        print("✓ 文件验证通过，无需修复")
        return
    
    # 2. 分析错误
    print(f"✗ 发现 {len(validation['issues'])} 个问题：\n")
    
    for i, issue in enumerate(validation["issues"], 1):
        print(f"{i}. {issue['type'].upper()} at {issue['location']}")
        print(f"   问题: {issue['problem']}")
        print(f"   建议: {issue['fix']}\n")
    
    # 3. AI 可以根据建议自动修复或提供修复代码
    # 这里可以集成 LLM 生成修复代码
    return validation["issues"]
```

### 3. 批量验证和报告

```python
def batch_validate(files):
    """批量验证多个 DSL 文件"""
    results = {
        "total": len(files),
        "passed": 0,
        "failed": 0,
        "issues": []
    }
    
    for file in files:
        validation = validate_dsl_for_ai(file)
        
        if validation["status"] == "success":
            results["passed"] += 1
        else:
            results["failed"] += 1
            results["issues"].extend([
                {**issue, "file": file} 
                for issue in validation["issues"]
            ])
    
    return results
```

### 4. 与 LLM 集成

```python
def llm_fix_suggestion(issue):
    """使用 LLM 生成更详细的修复建议"""
    prompt = f"""
DSL 文件验证发现以下问题：

位置: {issue['location']}
问题: {issue['problem']}
初步建议: {issue['fix']}

请提供：
1. 问题的详细解释
2. 具体的修复代码
3. 如何避免类似问题
"""
    
    # 调用 LLM API
    # response = llm.generate(prompt)
    # return response
```

### 5. CI/CD 集成示例

```yaml
# .github/workflows/ai-validate.yml
name: AI-Powered DSL Validation

on: [push, pull_request]

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.27'
      
      - name: Build mygo-dsl
        run: go build -o mygo-dsl ./cmd/mygo-dsl
      
      - name: Validate DSL files
        id: validate
        run: |
          ./mygo-dsl validate --json ui/*.mgv > validation.json
          echo "result=$(cat validation.json)" >> $GITHUB_OUTPUT
      
      - name: AI Analysis (if failed)
        if: fromJSON(steps.validate.outputs.result).valid == false
        run: |
          # 使用 AI 分析错误并提供修复建议
          python ai_analyzer.py validation.json
      
      - name: Comment on PR
        if: github.event_name == 'pull_request' && fromJSON(steps.validate.outputs.result).valid == false
        uses: actions/github-script@v6
        with:
          script: |
            const fs = require('fs');
            const result = JSON.parse(fs.readFileSync('validation.json', 'utf8'));
            
            let comment = '## DSL 验证失败\n\n';
            comment += `发现 ${result.summary.errorCount} 个错误，${result.summary.warningCount} 个警告\n\n`;
            
            for (const issue of result.issues) {
              comment += `### ${issue.severity === 'error' ? '❌' : '⚠️'} ${issue.file}:${issue.line}:${issue.column}\n`;
              comment += `${issue.message}\n\n`;
              if (issue.suggestion) {
                comment += `**建议**: ${issue.suggestion}\n\n`;
              }
            }
            
            github.rest.issues.createComment({
              issue_number: context.issue.number,
              owner: context.repo.owner,
              repo: context.repo.repo,
              body: comment
            });
```

### 6. VS Code 扩展集成

```typescript
// extension.ts
import * as vscode from 'vscode';
import { exec } from 'child_process';

export function activate(context: vscode.ExtensionContext) {
    // 保存时自动验证
    vscode.workspace.onDidSaveTextDocument(async (document) => {
        if (document.fileName.endsWith('.mgv')) {
            const result = await validateFile(document.fileName);
            showDiagnostics(document, result);
        }
    });
}

async function validateFile(filePath: string): Promise<any> {
    return new Promise((resolve) => {
        exec(`mygo-dsl validate --json "${filePath}"`, (error, stdout) => {
            resolve(JSON.parse(stdout));
        });
    });
}

function showDiagnostics(document: vscode.TextDocument, result: any) {
    const collection = vscode.languages.createDiagnosticCollection('mygo-dsl');
    const diagnostics: vscode.Diagnostic[] = [];
    
    for (const issue of result.issues) {
        const range = new vscode.Range(
            issue.line - 1, issue.column - 1,
            issue.line - 1, issue.column - 1
        );
        
        const diagnostic = new vscode.Diagnostic(
            range,
            issue.message,
            issue.severity === 'error' 
                ? vscode.DiagnosticSeverity.Error 
                : vscode.DiagnosticSeverity.Warning
        );
        
        if (issue.suggestion) {
            diagnostic.message += `\n建议: ${issue.suggestion}`;
        }
        
        diagnostics.push(diagnostic);
    }
    
    collection.set(document.uri, diagnostics);
}
```

## 最佳实践

1. **始终使用 `--json` 参数**：AI 工具应该始终使用 JSON 输出，便于解析
2. **优先处理错误**：先处理所有 `error` 级别的问题，再处理 `warning`
3. **利用修复建议**：`suggestion` 字段提供了针对性的修复建议，应该优先展示给用户
4. **批量验证**：对于大型项目，可以批量验证多个文件，提高效率
5. **缓存结果**：对于未修改的文件，可以缓存验证结果，避免重复验证
6. **增量验证**：只验证修改过的文件，而不是整个项目

## 错误处理

```python
def safe_validate(file_path):
    """安全的验证函数，处理各种异常情况"""
    try:
        result = subprocess.run(
            ["mygo-dsl", "validate", "--json", file_path],
            capture_output=True,
            text=True,
            timeout=30
        )
        
        if result.returncode not in [0, 1]:
            return {
                "status": "error",
                "message": f"命令执行失败: {result.stderr}"
            }
        
        return json.loads(result.stdout)
    
    except subprocess.TimeoutExpired:
        return {
            "status": "error",
            "message": "验证超时"
        }
    except json.JSONDecodeError:
        return {
            "status": "error",
            "message": "无法解析验证结果"
        }
    except Exception as e:
        return {
            "status": "error",
            "message": f"未知错误: {str(e)}"
        }
```

## 总结

`validate` 命令的 JSON 输出为 AI 工具提供了强大的 DSL 验证能力，通过结构化的数据格式，AI 可以轻松：

- 解析验证结果
- 定位问题位置
- 提供修复建议
- 生成修复代码
- 集成到各种工作流中

这使得 AI 能够在用户编写 DSL 时提供实时的验证和修复建议，大大提升开发效率。
