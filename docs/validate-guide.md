# validate 命令使用指南

`validate` 命令提供详细的 DSL 验证和诊断信息，特别适合 AI 工具提前校验 DSL 是否正确。

## 基本用法

```bash
# 验证单个文件
mygo-dsl validate ui/settings.mgv

# 验证多个文件
mygo-dsl validate ui/settings.mgv ui/panel.mgv

# 验证整个目录
mygo-dsl validate ui/*.mgv
```

## JSON 输出（推荐用于 AI 工具）

使用 `--json` 参数输出结构化的 JSON 格式，方便 AI 工具解析：

```bash
mygo-dsl validate --json ui/settings.mgv
```

输出示例：

```json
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

## 带 Schema 验证

使用 `--schema` 参数指定 Schema 文件，验证变量和动作引用：

```bash
mygo-dsl validate --schema schema.json ui/settings.mgv
```

Schema 文件格式：

```json
{
  "vars": ["username", "email", "autoStart"],
  "actions": ["save", "cancel", "search"]
}
```

## 带 ViewModel 验证（推荐）

使用 `--vm` 参数指定 ViewModel 描述文件，验证 DSL 和 ViewModel 的一致性：

```bash
mygo-dsl validate --vm ui/settings.vm.json ui/settings.mgv
```

ViewModel 描述文件（`.vm.json`）描述了 ViewModel 的字段、动作和函数，使检测程序可以在不运行 Go 代码的情况下验证 DSL 和 VM 的一致性。

### ViewModel 描述文件示例

```json
{
  "version": 1,
  "viewModels": {
    "settings": {
      "type": "SettingsVM",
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

### 验证内容

使用 `--vm` 参数时，会验证以下内容：

1. **变量存在性**：DSL 中引用的变量必须在 ViewModel 的 fields 中声明
2. **动作存在性**：DSL 中引用的动作必须在 ViewModel 的 actions 中声明
3. **函数存在性**：DSL 中引用的函数必须在 ViewModel 的 functions 中声明
4. **v-model 类型匹配**：v-model 绑定的字段类型必须与组件期望的类型匹配
5. **只读检查**：v-model 不能绑定到 readonly 字段
6. **未使用字段**：ViewModel 中未在 DSL 中使用的字段会产生警告

### 常见 ViewModel 验证错误

#### 变量未声明

```
✗ settings.mgv:3:5: 变量 "unknownVar" 不在 ViewModel "SettingsVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
```

**修复**：在 VM 描述文件的 fields 中添加该字段，或检查 DSL 中的拼写。

#### 动作未声明

```
✗ settings.mgv:5:5: 动作 "unknownAction" 不在 ViewModel "SettingsVM" 中
  建议: 检查变量/动作/函数名是否在 ViewModel 中声明，或检查拼写错误
```

**修复**：在 VM 描述文件的 actions 中添加该动作，或检查 DSL 中的拼写。

#### v-model 绑定只读字段

```
✗ settings.mgv:4:5: v-model 字段 "readonlyField" 是只读的
  建议: 只读字段不能用于 v-model，请移除 readonly 标记或使用其他字段
```

**修复**：移除字段的 readonly 标记，或使用其他可写字段。

#### 未使用的字段（警告）

```
! ViewModel "SettingsVM" 的字段 "unusedField" 未在视图 "settings" 中使用
```

**说明**：这是警告，不影响验证通过。可能表示字段已不再需要。

### 生成 ViewModel 描述文件

使用 `generate-vm` 命令生成 VM 描述文件模板：

```bash
mygo-dsl generate-vm --output ui/settings.vm.json --view settings
```

然后手动编辑填充字段、动作、函数信息。

详细格式说明请参考 [ViewModel 描述文件格式规范](vm-descriptor-spec.md)。

## 输出字段说明

### JSON 输出字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `valid` | boolean | 是否通过验证 |
| `issues` | array | 问题列表 |
| `issues[].severity` | string | 严重性："error" 或 "warning" |
| `issues[].message` | string | 问题描述 |
| `issues[].file` | string | 文件名 |
| `issues[].line` | number | 行号 |
| `issues[].column` | number | 列号 |
| `issues[].suggestion` | string | 修复建议（可选） |
| `summary.totalFiles` | number | 总文件数 |
| `summary.validFiles` | number | 有效文件数 |
| `summary.invalidFiles` | number | 无效文件数 |
| `summary.errorCount` | number | 错误总数 |
| `summary.warningCount` | number | 警告总数 |

## 人类可读输出

不带 `--json` 参数时，输出人类可读的格式：

```
✗ 验证失败 (2 个文件, 1 错误, 1 警告)

✗ settings.mgv:3:5: 未知组件 "unknown-component"
  建议: 检查组件名称是否正确，或使用 'mygo-dsl components' 查看可用组件列表
! panel.mgv:5:10: 组件 "button" 未声明属性 "unknown-prop"，该属性不会生效
  建议: 检查属性名称和类型是否正确，或使用 'mygo-dsl components' 查看组件的属性定义
```

## 常见错误及修复建议

### 1. 未知组件

```
✗ settings.mgv:3:5: 未知组件 "unknown-component"
  建议: 检查组件名称是否正确，或使用 'mygo-dsl components' 查看可用组件列表
```

**修复方法**：
- 检查组件名称拼写
- 运行 `mygo-dsl components` 查看可用组件列表
- 确认是否需要导入扩展库（如 `ui:button`）

### 2. 未声明的属性

```
! settings.mgv:5:10: 组件 "button" 未声明属性 "unknown-prop"
  建议: 检查属性名称和类型是否正确，或使用 'mygo-dsl components' 查看组件的属性定义
```

**修复方法**：
- 检查属性名称拼写
- 运行 `mygo-dsl components` 查看组件支持的属性
- 确认属性类型是否正确

### 3. 变量不在 Schema 中

```
✗ settings.mgv:7:15: 变量 "undefinedVar" 不在 Schema 中
  建议: 检查变量名是否在 Schema 中声明，或检查拼写错误
```

**修复方法**：
- 确认变量名拼写正确
- 在 Schema 中声明该变量
- 检查 ViewModel 中是否有对应字段

### 4. 动作不在 Schema 中

```
✗ settings.mgv:9:20: 动作 "undefinedAction" 不在 Schema 中
  建议: 检查动作名是否在 Schema 中声明，或检查拼写错误
```

**修复方法**：
- 确认动作名拼写正确
- 在 Schema 中声明该动作
- 检查 ViewModel 中是否有对应方法

### 5. 表达式语法错误

```
✗ settings.mgv:11:25: 表达式语法错误
  建议: 检查表达式语法是否正确，支持字面量、标识符、成员/方法调用、一元/二元/三元运算
```

**修复方法**：
- 检查表达式语法
- 确认使用的运算符和函数是否支持
- 避免使用赋值、箭头函数、对象字面量等不支持的语法

## 与 check 命令的区别

| 特性 | check | validate |
|------|-------|----------|
| 输出格式 | 简单文本 | 结构化 JSON / 详细文本 |
| 修复建议 | 无 | 有 |
| 位置信息 | 基础 | 精确（文件:行:列） |
| 统计信息 | 无 | 有 |
| 适用场景 | 快速检查 | AI 工具集成、详细诊断 |

## AI 工具集成示例

### 在 AI 工作流中使用

```bash
# 1. 验证 DSL 文件
result=$(mygo-dsl validate --json ui/settings.mgv)

# 2. 解析 JSON 结果
valid=$(echo "$result" | jq -r '.valid')

if [ "$valid" = "false" ]; then
    # 3. 提取错误信息
    errors=$(echo "$result" | jq -r '.issues[] | select(.severity == "error") | .message')
    echo "验证失败: $errors"
    
    # 4. 提取修复建议
    suggestions=$(echo "$result" | jq -r '.issues[] | select(.suggestion != null) | .suggestion')
    echo "修复建议: $suggestions"
fi
```

### 在 CI/CD 中使用

```yaml
# .github/workflows/validate.yml
name: Validate DSL

on: [push, pull_request]

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Validate DSL
        run: |
          go run ./cmd/mygo-dsl validate --json ui/*.mgv > validation.json
          if [ $(jq -r '.valid' validation.json) = "false" ]; then
            echo "DSL 验证失败"
            jq '.issues[]' validation.json
            exit 1
          fi
```

## 最佳实践

1. **在提交前验证**：在提交代码前运行 `validate` 确保 DSL 正确
2. **使用 JSON 输出**：AI 工具和自动化脚本应使用 `--json` 参数
3. **提供 Schema**：使用 `--schema` 参数验证变量和动作引用
4. **关注警告**：警告虽然不阻止运行，但可能表示潜在问题
5. **定期更新**：保持 mygo-dsl 版本最新，获得更好的验证能力
