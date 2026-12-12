# DSL 与 ViewModel 交叉验证指南

## 概述

mygo-dsl 现在支持 DSL 与 ViewModel 的交叉验证，可以在不运行 Go 代码的情况下验证 DSL 模板中引用的变量、动作、函数是否在 ViewModel 中正确声明。

## 快速开始

### 1. 创建 ViewModel 描述文件

创建 `.vm.json` 文件描述 ViewModel 结构：

```json
{
  "version": 1,
  "viewModels": {
    "settings": {
      "type": "SettingsVM",
      "package": "main",
      "fields": {
        "autoStart": {
          "type": "boolean",
          "readonly": false,
          "goType": "bool"
        },
        "query": {
          "type": "string",
          "readonly": false,
          "goType": "string"
        }
      },
      "actions": {
        "save": {},
        "search": {}
      },
      "functions": {
        "title": {
          "returns": "string"
        }
      }
    }
  }
}
```

### 2. 运行验证

```bash
# 仅验证 DSL 语法
mygo-dsl validate ui/settings.mgv

# 同时验证 DSL 和 ViewModel
mygo-dsl validate --vm ui/settings.vm.json ui/settings.mgv

# JSON 输出（适合 AI 工具）
mygo-dsl validate --json --vm ui/settings.vm.json ui/settings.mgv
```

## ViewModel 描述文件格式

### 顶层结构

```json
{
  "version": 1,
  "viewModels": {
    "viewName": { ... }
  }
}
```

- `version`: 文件格式版本，当前为 1
- `viewModels`: 视图名到 ViewModel 描述的映射

### ViewModel 描述

```json
{
  "type": "SettingsVM",
  "package": "main",
  "fields": { ... },
  "actions": { ... },
  "functions": { ... }
}
```

- `type`: Go 结构体类型名
- `package`: Go 包名（可选）
- `fields`: 字段描述
- `actions`: 动作描述（无返回值或仅返回 error 的方法）
- `functions`: 函数描述（有返回值的方法）

### 字段描述

```json
{
  "fieldName": {
    "type": "string",
    "readonly": false,
    "goType": "string",
    "tag": "mgv:\"fieldName\""
  }
}
```

- `type`: DSL 类型（string/number/boolean/array/object）
- `readonly`: 是否只读
- `goType`: Go 类型（可选）
- `tag`: mgv tag 原始值（可选）

### 动作/函数描述

```json
{
  "actionName": {
    "params": [
      {"name": "param1", "type": "int"}
    ],
    "returns": "error"
  }
}
```

- `params`: 参数列表
- `returns`: 返回类型

## 验证规则

### 1. 变量存在性

DSL 中引用的变量必须在 ViewModel 的 fields 中声明。

```vue
<!-- DSL -->
<text>{{ username }}</text>
```

```json
// VM 描述
{
  "fields": {
    "username": {"type": "string"}
  }
}
```

### 2. 动作存在性

DSL 中引用的动作必须在 ViewModel 的 actions 中声明。

```vue
<!-- DSL -->
<button @click="save">保存</button>
```

```json
// VM 描述
{
  "actions": {
    "save": {}
  }
}
```

### 3. 函数存在性

DSL 中引用的函数必须在 ViewModel 的 functions 中声明。

```vue
<!-- DSL -->
<text>{{ title() }}</text>
```

```json
// VM 描述
{
  "functions": {
    "title": {"returns": "string"}
  }
}
```

### 4. v-model 类型匹配

v-model 绑定的字段类型必须与组件期望的类型匹配。

| 组件 | 期望类型 |
|------|----------|
| switch | boolean |
| tabs | number |
| text-input | string |
| number-input | number |

### 5. 只读检查

v-model 不能绑定到 readonly 字段。

```vue
<!-- 错误：readonlyField 是只读的 -->
<switch v-model="readonlyField" />
```

```json
{
  "fields": {
    "readonlyField": {
      "type": "boolean",
      "readonly": true
    }
  }
}
```

## 生成 ViewModel 描述文件

### 方法 1: 手动创建

根据 Go 代码手动创建 JSON 文件。

### 方法 2: 使用 generate-vm 命令

```bash
# 生成模板文件
mygo-dsl generate-vm --output vm.json --view settings

# 然后手动编辑填充字段、动作、函数
```

### 方法 3: AI 辅助生成

AI 工具可以读取 Go 代码并生成 VM 描述文件：

```go
// settings_vm.go
type SettingsVM struct {
    AutoStart bool   `mgv:"autoStart"`
    Query     string `mgv:"query"`
}

func (vm *SettingsVM) Save()   {}
func (vm *SettingsVM) Search() {}
func (vm *SettingsVM) Title() string { return "设置" }
```

AI 可以生成：

```json
{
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
}
```

## 错误示例

### 1. 变量未声明

```
✗ settings.mgv:3:5: 变量 "unknownVar" 不在 ViewModel "SettingsVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
```

**修复**: 在 VM 描述中添加字段声明，或检查 DSL 中的拼写。

### 2. 动作未声明

```
✗ settings.mgv:5:5: 动作 "unknownAction" 不在 ViewModel "SettingsVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
```

**修复**: 在 VM 描述中添加动作声明，或检查 DSL 中的拼写。

### 3. v-model 绑定只读字段

```
✗ settings.mgv:4:5: v-model 字段 "readonlyField" 是只读的
  建议: 只读字段不能用于 v-model，请移除 readonly 标记或使用其他字段
```

**修复**: 移除字段的 readonly 标记，或使用其他可写字段。

### 4. 未使用的字段（警告）

```
! ViewModel "SettingsVM" 的字段 "unusedField" 未在视图 "settings" 中使用
```

**说明**: 这是警告，不影响验证通过。可能表示字段已不再需要。

## AI 工具集成

### 工作流

1. **读取 Go 代码**：AI 读取 ViewModel 结构体定义
2. **生成 VM 描述**：AI 生成 `.vm.json` 文件
3. **生成 DSL**：AI 根据 VM 描述生成 DSL 模板
4. **验证一致性**：运行 `mygo-dsl validate --vm` 验证

### 示例代码

```python
import subprocess
import json

def validate_dsl_with_vm(dsl_file, vm_file):
    """验证 DSL 和 ViewModel 的一致性"""
    result = subprocess.run(
        ["mygo-dsl", "validate", "--json", "--vm", vm_file, dsl_file],
        capture_output=True,
        text=True
    )
    
    data = json.loads(result.stdout)
    
    if data["valid"]:
        return {"status": "success", "message": "验证通过"}
    
    # 返回详细的错误信息
    return {
        "status": "error",
        "errors": [
            {
                "file": issue["file"],
                "line": issue["line"],
                "message": issue["message"],
                "suggestion": issue.get("suggestion", "")
            }
            for issue in data["issues"]
            if issue["severity"] == "error"
        ]
    }
```

## 最佳实践

1. **保持同步**：修改 ViewModel 后及时更新 VM 描述文件
2. **使用 AI**：让 AI 工具自动生成和更新 VM 描述文件
3. **CI 集成**：在 CI 流程中添加 `validate --vm` 检查
4. **类型安全**：确保 v-model 字段类型与组件期望类型匹配
5. **避免只读**：不要将需要双向绑定的字段标记为 readonly

## 类型映射表

| Go 类型 | DSL 类型 |
|---------|----------|
| string | string |
| bool | boolean |
| int/int8/.../int64 | number |
| uint/uint8/.../uint64 | number |
| float32/float64 | number |
| []T | array |
| map[K]V | object |
| struct | object |
| *T | T 的类型 |

## 内置函数

以下函数在 DSL 中始终可用，无需在 VM 描述中声明：

- `t(key, ...args)`: 翻译函数
- `len(x)`: 获取长度
- `range(n)`: 生成 0 到 n-1 的序列
- `icon(name)`: 获取图标
