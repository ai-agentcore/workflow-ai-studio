# Dify DSL 转换工具使用指南

以下命令均从 `workflow-dsl-converter/` 目录执行。先按 [README](../README.md) 安装依赖，使用虚拟环境时先激活。

`src/verify_conversion.py` 只完成 Dify DSL → AI Studio DSL。需要 CloudFlow 可执行定义时，调用 HTTP 转换服务的 `convert` 接口，见[接口说明](DESIGN.md#转换接口)。

## 📖 快速使用

### 方式1: 使用内置测试数据

如果你只是想快速测试工具功能：

```bash
python3 src/verify_conversion.py
```

这会：
- 自动创建测试数据 (`test_input.yaml`)
- 转换为 AIStudio DSL (`test_output.yaml`)
- 显示转换结果统计

---

### 方式2: 转换指定的 Dify YAML 文件

#### 基本用法（自动命名输出文件）

```bash
python3 src/verify_conversion.py -i your_dify_workflow.yaml
```

输出文件会自动命名为：`aistudio_your_dify_workflow.yaml`

#### 指定输入和输出文件

```bash
python3 src/verify_conversion.py -i input.yaml -o output.yaml
```

#### 显示详细信息

```bash
python3 src/verify_conversion.py -i input.yaml -v
```

添加 `-v` 或 `--verbose` 参数会显示：
- 并行区域详细信息
- 每个区域的触发节点、分支数、节点数
- 使用提示和验证命令

---

## 📋 命令行参数说明

### 参数列表

| 参数 | 简写 | 说明 | 是否必需 |
|-----|------|------|---------|
| `--input` | `-i` | 输入的 Dify DSL YAML 文件路径 | 否 |
| `--output` | `-o` | 输出的 AIStudio DSL YAML 文件路径 | 否 |
| `--verbose` | `-v` | 显示详细信息 | 否 |
| `--no-compat-check` | — | 跳过兼容性报告，仍执行转换 | 否 |
| `--help` | `-h` | 显示帮助信息 | 否 |

### 参数详解

#### `-i, --input`
- **说明**: 指定要转换的 Dify DSL YAML 文件
- **默认**: 不指定时使用内置测试数据
- **示例**: `-i /path/to/dify_workflow.yaml`

#### `-o, --output`
- **说明**: 指定输出的 AIStudio DSL YAML 文件
- **默认**: `aistudio_<输入文件名>.yaml`
- **示例**: `-o /path/to/aistudio_output.yaml`

#### `-v, --verbose`
- **说明**: 显示详细的转换信息
- **包含**: 并行区域详情、使用提示等
- **示例**: `-v`

---

## 💡 使用示例

### 示例1: 快速测试

```bash
# 使用内置测试数据
python3 src/verify_conversion.py
```

**输出**:
```
============================================================
Dify DSL 到 AIStudio DSL 转换工具
============================================================

💡 未指定输入文件，使用内置测试数据

📝 创建测试数据...
✅ 已创建测试输入文件: test_input.yaml
   - 节点数: 4
   - 边数: 3

🔄 开始转换...
   输入文件: test_input.yaml
   输出文件: test_output.yaml
识别到 1 个并行区域

✅ 转换完成!
   - 并行区域: 1
   - 输出节点数: 8
   - 输出边数: 7

📊 转换后节点类型统计:
   - code: 2
   - end: 1
   - llm: 1
   - parallel: 1
   - parallel-start: 2
   - start: 1

✅ 已生成输出文件: test_output.yaml
   - 文件大小: 8.5 KB

============================================================
✅ 转换成功完成！
============================================================
```

---

### 示例2: 转换自己的文件

假设你有一个 Dify 工作流文件 `my_workflow.yaml`：

```bash
# 基本转换（自动命名输出）
python3 src/verify_conversion.py -i my_workflow.yaml
```

**生成的文件**: `aistudio_my_workflow.yaml`

---

### 示例3: 指定输出路径

```bash
# 将文件转换到特定位置
mkdir -p ./aistudio_workflows
python3 src/verify_conversion.py \
  -i ./dify_workflows/my_workflow.yaml \
  -o ./aistudio_workflows/converted_workflow.yaml
```

---

### 示例4: 详细模式

```bash
# 查看详细的转换信息
python3 src/verify_conversion.py \
  -i my_workflow.yaml \
  -v
```

**额外输出**:
```
📊 并行区域详情:
   区域 1:
     - 触发节点: 2
     - 分支数: 2
     - 区域节点数: 3

💡 提示:
   - 查看输出: cat aistudio_my_workflow.yaml
   - 验证格式: python3 -c "import yaml; yaml.safe_load(open('aistudio_my_workflow.yaml'))"
```

---

### 示例5: 批量转换

如果你有多个文件需要转换，可以使用 shell 循环：

```bash
# 转换目录中的所有 Dify YAML 文件
for file in dify_workflows/*.yaml; do
    echo "转换: $file"
    python3 src/verify_conversion.py -i "$file"
done
```

或者创建一个脚本：

```bash
#!/bin/bash
# batch_convert.sh

input_dir="dify_workflows"
output_dir="aistudio_workflows"

mkdir -p "$output_dir"

for file in "$input_dir"/*.yaml; do
    filename=$(basename "$file")
    echo "转换: $filename"
    python3 src/verify_conversion.py \
        -i "$file" \
        -o "$output_dir/aistudio_$filename"
done

echo "批量转换完成！"
```

---

## 🔍 输出说明

### 转换信息

转换过程会显示以下信息：

1. **输入信息**
   - 文件路径
   - 节点数量
   - 边数量

2. **转换过程**
   - 识别的并行区域数量
   - （详细模式）每个区域的详情

3. **输出结果**
   - 输出文件路径
   - 输出节点数量
   - 输出边数量
   - 节点类型统计
   - 文件大小

### 节点类型统计

转换后会显示各类型节点的数量：

```
📊 转换后节点类型统计:
   - start: 1          # 开始节点
   - llm: 1            # LLM 节点
   - code: 2           # 代码节点
   - parallel: 1       # 并行容器（新增）
   - parallel-start: 2 # 并行起点（新增）
   - end: 1            # 结束节点（新增）
```

**新增节点说明**:
- `parallel`: 并行容器节点（每个并行区域1个）
- `parallel-start`: 并行分支起点（每个分支1个）
- `end`: 工作流结束节点（1个）

---

## ⚠️ 错误处理

### 文件不存在

```bash
python3 src/verify_conversion.py -i nonexistent.yaml
```

**输出**:
```
❌ 错误: 输入文件不存在: nonexistent.yaml
```

### 文件格式错误

如果输入文件不是有效的 YAML：

```
❌ 错误: 无法读取输入文件: ...
```

### 转换失败

如果转换过程出错：

```
❌ 转换失败: [错误信息]
```

使用 `-v` 参数可以看到详细的错误堆栈：

```bash
python3 src/verify_conversion.py -i file.yaml -v
```

---

## 📊 查看转换前后结构

使用仓库内的最小 HTTP 样例提取 Dify DSL，再执行画布转换：

```bash
python3 - <<'PY'
import json
import yaml
from pathlib import Path

event = json.loads(Path('tests/fc-invoke.json').read_text())
Path('/tmp/dify-example.yaml').write_text(
    yaml.safe_dump(event['params']['difyDsl'], allow_unicode=True)
)
PY
python3 src/verify_conversion.py \
  -i /tmp/dify-example.yaml \
  -o /tmp/aistudio-example.yaml
```

输入和输出都通过 `workflow.graph.nodes` 读取节点，通过 `workflow.graph.edges` 读取连线。普通节点的外层类型为 `custom`，实际业务类型在 `data.type` 中。以下命令显示转换前后的节点和边：

```bash
python3 - <<'PY'
import yaml
from pathlib import Path

for name in ('/tmp/dify-example.yaml', '/tmp/aistudio-example.yaml'):
    graph = yaml.safe_load(Path(name).read_text())['workflow']['graph']
    print(name)
    print('节点:', [(node['id'], node['data']['type']) for node in graph['nodes']])
    print('连线:', [(edge['source'], edge['target']) for edge in graph['edges']])
PY
```

包含并行分支时，转换器会生成容器和分支起始节点，并调整连线与父子关系。可以使用[并行转换测试](../tests/test_converter.py)查看这种结构，具体规则见[转换实现说明](DESIGN.md#并行迭代与循环)。

---

## 🎯 最佳实践

### 1. 先备份原文件

```bash
# 备份 Dify DSL
cp my_workflow.yaml my_workflow.yaml.bak

# 然后转换
python3 src/verify_conversion.py -i my_workflow.yaml
```

### 2. 验证输出文件

转换后验证 YAML 格式：

```bash
python3 -c "
import yaml
with open('aistudio_output.yaml') as f:
    data = yaml.safe_load(f)
    print('✅ YAML 格式正确')
    print(f'节点数: {len(data[\"workflow\"][\"graph\"][\"nodes\"])}')
"
```

### 3. 使用详细模式调试

遇到问题时使用 `-v` 参数：

```bash
python3 src/verify_conversion.py -i my_workflow.yaml -v
```

### 4. 分步骤转换复杂工作流

对于复杂的工作流：
1. 先转换简单部分验证
2. 逐步添加复杂节点
3. 每次转换后验证结果

---

## 📞 获取帮助

### 查看帮助信息

```bash
python3 src/verify_conversion.py --help
```

### 查看更多文档

- [快速开始与部署入口](../README.md)
- [转换实现与接口说明](DESIGN.md)
- [FC 部署与验证](FC_DEPLOY.md)
- [测试说明](../tests/README.md)

### 运行测试

```bash
# 并行转换测试
PYTHONPATH=src python3 tests/test_converter.py

# 快速验证
python3 src/verify_conversion.py
```

---

## ⚡ 快速参考

```bash
# 快速测试
python3 src/verify_conversion.py

# 转换文件（自动命名）
python3 src/verify_conversion.py -i input.yaml

# 转换文件（指定输出）
python3 src/verify_conversion.py -i input.yaml -o output.yaml

# 详细模式
python3 src/verify_conversion.py -i input.yaml -v

# 查看帮助
python3 src/verify_conversion.py -h
```

---


