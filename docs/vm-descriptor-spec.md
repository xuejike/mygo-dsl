# ViewModel 描述文件格式规范

## 概述

ViewModel 描述文件（`.vm.json`）用于描述 DSL 视图关联的 ViewModel 结构，使检测程序可以在不运行 Go 代码的情况下验证 DSL 和 VM 的一致性。

## 文件格式

```json
{
  "version": 1,
  "viewModels": {
    "viewName": {
      "type": "SettingsVM",
      "package": "main",
      "fields": {
        "fieldName": {
          "type": "string",
          "readonly": false,
          "goType": "string",
          "tag": "mgv:\"fieldName\""
        }
      },
      "actions": {
        "actionName": {
          "params": [
            {"name": "param1", "type": "int"}
          ],
          "returns": "error"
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

## 字段说明

### 顶层字段

- `version`: 文件格式版本（当前为 1）
- `viewModels`: 视图名到 ViewModel 描述的映射

### ViewModel 描述

- `type`: Go 结构体类型名
- `package`: Go 包名（可选）
- `fields`: 字段描述映射
- `actions`: 动作（无返回值或仅返回 error 的方法）描述映射
- `functions`: 函数（有返回值的方法）描述映射

### 字段描述

- `type`: DSL 类型（string/number/boolean/array/object）
- `readonly`: 是否只读
- `goType`: Go 类型（可选，用于更精确的检查）
- `tag`: mgv tag 原始值（可选）

### 动作/函数描述

- `params`: 参数列表
  - `name`: 参数名
  - `type`: 参数类型
- `returns`: 返回类型（动作通常为 "error" 或空，函数为具体类型）

## 类型映射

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

## 使用示例

### 1. 生成 VM 描述文件

使用 `mygo-dsl` 工具从 Go 代码生成：

```bash
mygo-dsl generate-vm --output vm.json ./path/to/package
```

### 2. 在 DSL 中引用

在 `.mgv` 文件中使用注释声明关联的 VM 描述：

```vue
<!-- @vm:./settings.vm.json -->
<template name="settings" theme="onevra">
  <column>
    <text>{{ title() }}</text>
    <switch v-model="autoStart" label="开机自启" />
    <button @click="save">保存</button>
  </column>
</template>
```

### 3. 验证 DSL 和 VM

```bash
mygo-dsl validate --vm vm.json settings.mgv
```

## 验证规则

1. **字段存在性**：DSL 中引用的变量必须在 VM 的 fields 中声明
2. **动作存在性**：DSL 中引用的动作必须在 VM 的 actions 中声明
3. **函数存在性**：DSL 中引用的函数必须在 VM 的 functions 中声明
4. **类型匹配**：v-model 绑定的字段类型必须与组件期望的类型匹配
5. **只读检查**：v-model 不能绑定到 readonly 字段
6. **参数匹配**：动作/函数调用的参数数量和类型必须匹配

## AI 工具集成

AI 工具可以：
1. 读取 VM 描述文件了解可用的字段、动作、函数
2. 在生成 DSL 时确保引用的变量/动作/函数存在
3. 在修改 VM 后检查 DSL 是否需要同步更新
4. 提供智能补全和错误提示
