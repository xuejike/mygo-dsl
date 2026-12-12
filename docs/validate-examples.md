# validate 命令示例

## 示例 1: 基本验证

```bash
$ mygo-dsl validate examples/views/settings.mgv
✓ 验证通过 (1 个文件)
```

## 示例 2: JSON 输出

```bash
$ mygo-dsl validate --json examples/views/settings.mgv
{
  "valid": true,
  "issues": [],
  "summary": {
    "totalFiles": 1,
    "validFiles": 1,
    "invalidFiles": 0,
    "errorCount": 0,
    "warningCount": 0
  }
}
```

## 示例 3: 验证多个文件

```bash
$ mygo-dsl validate examples/views/*.mgv
✓ 验证通过 (4 个文件)
```

## 示例 4: 带 Schema 验证

创建 schema.json:
```json
{
  "vars": ["query", "autoStart"],
  "actions": ["save", "search"]
}
```

```bash
$ mygo-dsl validate --schema schema.json examples/views/settings.mgv
✓ 验证通过 (1 个文件)
```

## 示例 5: 错误检测

创建 test_error.mgv:
```vue
<template name="test_error">
  <column>
    <unknown-component />
    <button invalid-prop="value">测试</button>
  </column>
</template>
```

```bash
$ mygo-dsl validate test_error.mgv
✗ 验证失败 (1 个文件, 1 错误, 0 警告)

✗ test_error.mgv:3:5: 未知组件 "unknown-component"
  建议: 检查组件名称是否正确，或使用 'mygo-dsl components' 查看可用组件列表
```

## 示例 6: JSON 格式错误输出

```bash
$ mygo-dsl validate --json test_error.mgv
{
  "valid": false,
  "issues": [
    {
      "severity": "error",
      "message": "未知组件 \"unknown-component\"",
      "file": "test_error.mgv",
      "line": 3,
      "column": 5,
      "suggestion": "检查组件名称是否正确，或使用 'mygo-dsl components' 查看可用组件列表"
    }
  ],
  "summary": {
    "totalFiles": 1,
    "validFiles": 0,
    "invalidFiles": 1,
    "errorCount": 1,
    "warningCount": 0
  }
}
```

## 示例 7: 在脚本中使用

```bash
#!/bin/bash
# validate_all.sh

# 验证所有 DSL 文件
result=$(mygo-dsl validate --json examples/views/*.mgv)

# 检查验证结果
valid=$(echo "$result" | jq -r '.valid')

if [ "$valid" = "true" ]; then
    echo "✓ 所有文件验证通过"
    exit 0
else
    echo "✗ 验证失败"
    echo "$result" | jq -r '.issues[] | "\(.file):\(.line):\(.column): \(.message)"'
    exit 1
fi
```

## 示例 8: 与 AI 工具集成

```python
# validate_with_ai.py
import subprocess
import json

def validate_dsl(files):
    """验证 DSL 文件并返回结构化结果"""
    cmd = ["mygo-dsl", "validate", "--json"] + files
    result = subprocess.run(cmd, capture_output=True, text=True)
    
    try:
        data = json.loads(result.stdout)
        return data
    except json.JSONDecodeError:
        return {"valid": False, "error": "无法解析输出"}

# 使用示例
result = validate_dsl(["examples/views/settings.mgv"])

if result["valid"]:
    print("✓ DSL 验证通过")
else:
    print("✗ DSL 验证失败")
    for issue in result["issues"]:
        print(f"  {issue['file']}:{issue['line']}:{issue['column']}: {issue['message']}")
        if issue.get("suggestion"):
            print(f"    建议: {issue['suggestion']}")
```

## 示例 9: 带 ViewModel 验证

创建 settings.vm.json:
```json
{
  "version": 1,
  "viewModels": {
    "settings": {
      "type": "SettingsVM",
      "fields": {
        "appName": {"type": "string"},
        "autoStart": {"type": "boolean"},
        "saved": {"type": "boolean", "readonly": true}
      },
      "actions": {
        "save": {},
        "cancel": {}
      },
      "functions": {
        "title": {"returns": "string"}
      }
    }
  }
}
```

```bash
$ mygo-dsl validate --vm settings.vm.json settings.mgv
✓ 验证通过 (1 个文件)
```

## 示例 10: ViewModel 验证错误检测

创建 test_vm.mgv:
```vue
<template name="test_vm">
  <column>
    <text>{{ unknownVar }}</text>
    <switch v-model="saved" />
    <button @click="unknownAction">测试</button>
  </column>
</template>
```

创建 test_vm.vm.json:
```json
{
  "version": 1,
  "viewModels": {
    "test_vm": {
      "type": "TestVM",
      "fields": {
        "knownVar": {"type": "string"},
        "saved": {"type": "boolean", "readonly": true}
      },
      "actions": {
        "knownAction": {}
      },
      "functions": {}
    }
  }
}
```

```bash
$ mygo-dsl validate --vm test_vm.vm.json test_vm.mgv
✗ 验证失败 (1 个文件, 3 错误, 1 警告)

✗ test_vm.mgv:3:5: 变量 "unknownVar" 不在 ViewModel "TestVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
✗ test_vm.mgv:5:5: 动作 "unknownAction" 不在 ViewModel "TestVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
✗ test_vm.mgv:4:5: v-model 字段 "saved" 是只读的
  建议: 只读字段不能用于 v-model，请移除 readonly 标记或使用其他字段
! ViewModel "TestVM" 的字段 "knownVar" 未在视图 "test_vm" 中使用
```

## 示例 11: 生成 ViewModel 描述文件模板

```bash
$ mygo-dsl generate-vm --output settings.vm.json --view settings
✓ 已生成 ViewModel 描述文件: settings.vm.json
请根据实际 ViewModel 结构编辑该文件。
```

然后编辑生成的文件，填充字段、动作、函数信息。

## 示例 12: 完整的 DSL + ViewModel 验证工作流

```bash
#!/bin/bash
# 完整的验证工作流

# 1. 验证 DSL 语法
echo "步骤 1: 验证 DSL 语法..."
mygo-dsl validate settings.mgv
if [ $? -ne 0 ]; then
    echo "DSL 语法验证失败"
    exit 1
fi

# 2. 验证 DSL 和 ViewModel 一致性
echo "步骤 2: 验证 DSL 和 ViewModel 一致性..."
mygo-dsl validate --vm settings.vm.json settings.mgv
if [ $? -ne 0 ]; then
    echo "DSL 和 ViewModel 一致性验证失败"
    exit 1
fi

# 3. JSON 格式输出（用于 CI/CD）
echo "步骤 3: 生成 JSON 报告..."
mygo-dsl validate --json --vm settings.vm.json settings.mgv > validation-report.json

echo "✓ 所有验证通过"
```
