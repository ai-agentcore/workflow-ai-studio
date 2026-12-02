# DSL 转换实现与接口

转换器分两阶段处理 Dify 工作流：Python 将 Dify DSL 转为 AI Studio 画布 DSL，Node.js 将画布 DSL 转为 CloudFlow 可执行定义。转换只生成配置，不创建工作流、不安装工具集，也不执行模型或工具节点。

## 组件与调用关系

```text
POST /invoke
  └─ server.py → index.handler
       ├─ plan → DifySLCompatibilityChecker.check_compatibility
       └─ convert → DifyToAIStudioConverter.convert
                     └─ TypeScriptBridge.convert_to_flow_definition
                          └─ converter_wrapper.js → cloudflow-converter.js
```

| 文件 | 职责 |
| --- | --- |
| [server.py](../src/server.py) | Flask HTTP 入口，将请求交给 Python Handler |
| [index.py](../src/index.py) | 解析请求、处理编码、分发 plan/convert、组织响应 |
| [dsl_compatibility_checker.py](../src/dsl_compatibility_checker.py) | 检查节点能力和需要补充的配置，生成兼容性报告 |
| [dify_to_aistudio_converter.py](../src/dify_to_aistudio_converter.py) | 节点、边、变量、并行区域和容器布局转换 |
| [plugin_extractor.py](../src/plugin_extractor.py) / [toolset_generator.py](../src/toolset_generator.py) | 提取插件依赖，生成工具集安装配置及错误报告 |
| [typescript_bridge.py](../src/typescript_bridge.py) | 启动 Node.js 子进程，通过 stdin/stdout 交换 JSON |
| [converter_wrapper.js](../src/converter_wrapper.js) / [cloudflow-converter.js](../src/cloudflow-converter.js) | 将 AI Studio 图结构转换为 CloudFlow 状态机 |
| [verify_conversion.py](../src/verify_conversion.py) | 本地命令行入口，只执行 Python 阶段 |

## DSL 结构

| 项目 | Dify 输入 | AI Studio 中间结果 | CloudFlow 定义 |
| --- | --- | --- | --- |
| 顶层类型 | `kind: app` | `kind: workflow`、`type: ai-studio` | `Type: StateMachine` |
| 画布节点 | `workflow.graph.nodes` | `workflow.graph.nodes` | `States` |
| 画布连线 | `workflow.graph.edges` | `workflow.graph.edges` | 状态跳转及嵌套状态结构 |
| 节点业务类型 | `node.data.type` | `node.data.type` | 状态的 `Type`、`Action` 等字段 |

AI Studio 中间结果的核心字段如下；节点还会包含位置、大小和容器关系等画布数据：

```yaml
version: "0.0.1"
kind: workflow
type: ai-studio
app:
  name: example
workflow:
  graph:
    nodes:
      - id: start
        type: custom
        data:
          type: start
          title: Start
          variables: []
    edges: []
```

普通节点的外层 `type` 通常为 `custom`，业务类型在 `data.type` 中。不能把 `node.type` 当作 LLM、工具等业务类型，也不能用 `spec.nodes` 读取当前画布结构。

## 转换流程

`DifyToAIStudioConverter.convert` 执行以下步骤：

1. 读取 Dify YAML，按配置执行兼容性检查。
2. 收集会话变量，提取插件依赖并生成工具集配置。
3. 初始化 AI Studio DSL，分析图中的并行分支和汇聚节点。
4. 转换普通节点，并为并行区域创建容器及分支起始节点。
5. 转换连线，维护并行、迭代和循环中的父子关系。
6. 调整容器和后继节点的位置，必要时补充结束节点。
7. 返回画布 DSL；传入输出路径时，同时写入 YAML 文件。

HTTP `convert` 接口随后调用 Node.js 桥接，生成 CloudFlow 定义。Python 阶段产生临时 YAML 文件，调用结束后清理；Python 与 Node.js 之间通过管道传输 JSON。

### 并行、迭代与循环

并行分析按触发节点和出边的 handle 区分分支，识别汇聚节点，生成 `parallel` 容器、分支起始节点及对应连线。节点通过 `parentId` 和画布元数据记录容器归属，布局转换负责子节点坐标和容器大小。

迭代、循环及其子节点会保留相应关系，并由转换逻辑补充容器信息。循环子节点不是统一删除或转为占位节点。主要实现见 `_analyze_parallel_patterns`、`_convert_nodes`、`_convert_edges`。

### 节点与变量

转换逻辑按 `data.type` 处理节点，例如开始、结束、LLM、HTTP、Agent、条件、代码、迭代、循环、知识检索、变量赋值、参数提取和问题分类等。模型配置、Prompt、变量引用、重试与异常分支各有对应转换逻辑，不能仅修改节点类型后原样复制全部字段。

节点被转换为画布结构，并不意味着其模型凭证、知识库或工具资源已可运行。需结合兼容性报告和目标地域的资源配置检查结果。

### 工具节点

工具节点根据 provider 和提取后的插件表分别处理：

| 输入情况 | 转换结果 |
| --- | --- |
| `provider_type=mcp` | 保留为工具节点，provider 类型设为 `mcpTool` |
| `provider_type=builtin`，且插件在提取后的插件表中存在 | 保留为工具节点，provider 类型设为 `difyTool`，引用对应的工具集名称 |
| `provider_type=builtin`，没有可识别的插件 ID | 保留工具节点，同时记录无法安装工具集的原因 |
| `provider_type=builtin` 且指定了插件 ID，但提取后的插件表中没有该插件 | 记录插件错误，转换为 `pass` 占位节点 |
| 其他不支持的工具类型 | 转换为 `pass` 占位节点 |

兼容性检查中明确要求转换为 `pass` 的节点也会采用占位处理。具体实现见 `_convert_single_node` 和 `_convert_tool_node`。插件表同时从顶层 `dependencies` 和工具节点提取，不能仅凭是否声明依赖判断节点是否保留。生成工具集安装配置还需要对应依赖来源；应检查 `toolsetInstallations` 和 `pluginErrors`。转换服务不会自动安装工具集。

## 转换接口

本地服务默认监听 `9000`，转换入口为 `POST /invoke`，请求体是 JSON。FC 的事件调用也可以将同一 JSON 传给 `handler(event, context)`。

通用请求包含 `function` 和 `params`。以下命令从 `workflow-dsl-converter/` 目录执行：

```bash
curl -X POST http://127.0.0.1:9000/invoke \
  -H 'Content-Type: application/json' \
  --data-binary @tests/fc-invoke.json
```

[fc-invoke.json](../tests/fc-invoke.json) 是完整的最小请求，使用开始和回复节点，不包含模型、工具或凭证。将其中的 `function` 从 `convert` 改为 `plan`，即可只生成兼容性报告。

### 请求参数

| 参数 | 适用接口 | 含义 |
| --- | --- | --- |
| `function` | 全部 | `plan` 或 `convert` |
| `params.difyDsl` | 全部 | Dify DSL 对象，或包含 YAML/JSON 的字符串 |
| `params.difyDslBase64` | 全部 | Base64 编码的 Dify DSL；提供时优先于 `difyDsl` |
| `params.compressed` | 全部 | Base64 内容是否经过 gzip 压缩，默认 `false` |
| `params.compatibilityCheck` | convert | 是否生成兼容性报告，默认 `true` |
| `params.includeAiStudioDsl` | convert | 是否返回中间画布 DSL，默认 `true` |
| `params.vpcEndpoint` | convert | 注入节点配置的全局 VPC Endpoint 名称 |
| `params.vpcEndpoints` | convert | 按节点标题／状态名指定 Endpoint，优先于全局配置 |
| `params.agentrunCredentialName` | convert | 注入支持该配置的模型节点，供 FnF 解析凭证引用 |

`plan` 检查兼容性，不执行节点和边的转换。`convert` 完成两阶段转换。公共业务字段使用 camelCase；节点原始配置及部分插件错误详情保留各自的数据结构。

### 通用响应

HTTP Handler 的响应包含以下字段：

| 字段 | 含义 |
| --- | --- |
| `success` | Handler 是否成功处理请求 |
| `data` | 成功结果；Handler 失败时为 `null` |
| `errorMsg` | 错误说明，成功时为空字符串 |
| `errorStack` | 错误堆栈，成功时为空字符串 |
| `errorType` | Handler 失败时的错误分类 |

业务错误可能随 HTTP 200 返回，应读取 `success` 和错误字段。完整转换还需检查 `data.flowDefinition` 和 `data.conversionError`：Node.js 阶段失败时，响应可能仍为 `success: true`，但定义为空并带有转换错误。

### plan 的 data

| 字段 | 含义 |
| --- | --- |
| `summary.totalNodes` | 输入节点数 |
| `summary.compatibleNodes` | 检查器统计的完全兼容节点数 |
| `summary.nodesNeedConfig` | 需要补充配置的统计值 |
| `summary.nodesNeedConversion` | 需要转换处理的统计值 |
| `summary.unsupportedNodes` | 不支持项的统计值 |
| `issues` | 节点问题列表 |
| `recommendations` | 转换建议 |

每项 issue 使用 `nodeId`、`nodeType`、`nodeTitle`、`level`、`issueType`、`description`、`suggestion` 和 `details`。`level` 可为 `compatible`、`needs_config`、`needs_conversion` 或 `not_supported`。

### convert 的 data

| 字段 | 含义 |
| --- | --- |
| `flowDefinition` | CloudFlow 定义 YAML；第二阶段失败时可能为 `null` |
| `flowName` | 转换后的流程名 |
| `conversionError` | 第二阶段错误；成功时为 `null` |
| `conversionDurationMs` | Node.js 转换耗时 |
| `aiStudioDsl` | 中间画布 DSL，受 `includeAiStudioDsl` 控制 |
| `conversionPlan` | 兼容性报告；关闭检查时为 `null` |
| `toolsetInstallations` / `pluginErrors` | 工具集配置与插件处理问题 |
| `modelReferences` | Node.js 成功转换时返回的模型引用信息 |
| `flowDescription` / `flowMode` | 输入工作流的描述与模式 |
| `flowEnvironmentVariables` | 环境变量，条目包含 `key`、JSON 字符串形式的 `value` 和 `description` |
| `statistics` | 节点、边、并行区域、插件和工具集数量 |

`statistics` 包含 `parallelRegions`、`totalNodes`、`totalEdges`、`pluginsFound`、`toolsetsGenerated`、`pluginErrors`。

## Go 调用结果

后端的 `Converter.ConvertFlowDSL` 会解析上述 HTTP 响应，返回 `*ConvertFlowDSLData`。Go 示例直接序列化这个对象，因此输出文件使用：

- `flow.definition`：CloudFlow 定义。
- `flow.flowName`：流程名。
- `conversionPlan`：兼容性报告。
- `toolsetInstallations`、`pluginErrors`：工具配置与问题。

Go 示例输出没有外层 `data`。直接调用 HTTP 接口时，则使用 `data.flowDefinition`，两者不可混用。调用方式见[工作流包转换示例](../../workflow-ai-studio/backend/internal/workflow/README.md#dsl-转换)。

## 使用与验证

- [命令行使用指南](USAGE_GUIDE.md)：生成 AI Studio 画布 DSL。
- [测试说明](../tests/README.md)：运行转换测试。
- [FC 部署与验证](FC_DEPLOY.md)：部署完整 HTTP 转换服务。

转换成功只表示生成了定义。调用方仍需检查兼容性报告、补齐资源配置，并在 FnF 中验证实际执行。
