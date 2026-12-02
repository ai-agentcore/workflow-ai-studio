# 测试文件

本目录包含 DSL 转换工具的测试文件。

## 测试文件分类

### 节点类型测试
- `test_llm_*.yaml` - LLM 节点转换测试
- `test_http_*.yaml` - HTTP 请求节点测试
- `test_agent_*.yaml` - Agent 节点测试
- `test_code_*.yaml` - Code 执行节点测试
- `test_question_classifier_*.yaml` - 问题分类器测试
- `test_knowledge_retrieval_*.yaml` - 知识检索测试
- `test_template_transform_*.yaml` - 模板转换测试
- `test_parameter_extractor_*.yaml` - 参数提取器测试
- `test_assigner_*.yaml` - 变量赋值测试
- `test_iteration_*.yaml` - 迭代节点测试

### 特殊功能测试
- `test_parallel_*.yaml` - 并行区域转换测试
- `test_compatibility_*.yaml` - 兼容性检查测试
- `test_input.yaml` / `test_output.yaml` - 基础转换测试

### 测试脚本
- `test_converter.py` - 转换器单元测试
- `test_compatibility_feature.py` - 兼容性功能测试
- `test_llm_http_conversion.py` - LLM/HTTP 转换测试
- `test_prompt_template.py` - Prompt 模板测试

## 运行测试

```bash
# 在 workflow-dsl-converter 目录下运行，先安装 requirements.txt 中的依赖

# 单个测试文件
python3 src/verify_conversion.py -i tests/test_llm_complete.yaml -o /tmp/test_llm_complete_output.yaml

# 并行转换测试
PYTHONPATH=src python3 tests/test_converter.py
```

测试脚本会在当前目录生成 YAML 样例和输出文件。其他脚本也需要设置 `PYTHONPATH=src`；依赖已有 YAML 样例的测试需要从 `tests/` 目录运行，并改用 `PYTHONPATH=../src`。

## 测试文件命名规范

- 输入文件: `test_<feature>.yaml`
- 输出文件: `test_<feature>_output.yaml`
- 测试脚本: `test_<feature>.py`

