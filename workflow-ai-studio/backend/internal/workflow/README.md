# 工作流内部包

本包使用 `backend/go.mod`，与 HTTP 服务一起编译，没有独立的 Go module、版本标签或安装步骤。以下 API 供本后端内部调用。

## 能力与边界

| 能力 | Go API / 实际数据源 |
|---|---|
| 流程管理 | `CreateFlow`、`ListFlows`、`GetFlow`、`UpdateFlow`、`DeleteFlow` → FnF |
| 资源组 | `ChangeFlowResourceGroup` → FnF；独立于更新定义的操作 |
| 草稿 | `UpdateFlowDraft`、`GetFlowDraft` → FnF `UpdateFlowDraft` / `DescribeFlowDraft` |
| 版本 | `PublishFlowVersion`、`ListFlowVersions`、`GetFlowVersion`、`DeleteFlowVersion` → FnF |
| 端点 | `CreateFlowEndpoint`、`ListFlowEndpoints`、`GetFlowEndpoint`、`UpdateFlowEndpoint`、`DeleteFlowEndpoint` → FnF Alias |
| 执行 | `InvokeFlow`：Native、Dify Workflow、Dify Chatflow、OpenAI 兼容协议，返回原始响应流 |
| Dify DSL 转换 | `Converter.ConvertFlowDSL` → HTTP 转换服务或宿主提供的 Invoker；支持 Dify JSON、base64、base64+gzip |

创建固定使用 `Type=FDL-AI`、`ExecutionMode=Express`。列表过滤 `Type=FDL-AI`，对指定流程的操作也会读取 FnF 检查类型。实际 AI 执行能力取决于目标地域的 Serverless Express 后端。

支持管理和调用包含 Function Calling、AgentRun 策略或 AgentCore AG-UI 的 FDL-AI。定义中的节点、工具集引用、`agentRunCredentialName`、`RegisterAgentRunService` 等配置原样交给 FnF；本包不根据策略类型限制创建、更新、草稿、发布、Alias 绑定或执行。实际节点和协议支持情况由 FnF 后端决定，AgentCore 的 AG-UI 限制也由 FnF 校验。AgentCore 节点中的 `workspaceId` 用于定位 AgentCore 资源。

FnF API 访问凭证由宿主提供。本包不创建 SLR、不自动 AssumeRole，不查询或创建 AgentRun ModelService，不解析或补全 AgentRun 凭证和工具集，也不主动调用 AgentRun 注册接口。显式模型地址/API Key 和资源引用均保留；FnF 负责解析、鉴权和执行。入口只检查定义大小、YAML 文档格式和解析深度，不重写节点配置；完整 DSL 校验由 FnF 执行。

执行 AgentRun 节点或处理定义中的 AgentRun 注册标记时，FnF 需要访问相应 AgentRun 资源。调用方应为执行角色配置所需权限；服务错误通过 FnF 返回。

## 数据与权限

FnF 是工作流、草稿、版本和 Alias 的数据源。资源范围由账号和地域决定，列表可包含其他入口创建的 FDL-AI 工作流。分页使用 `Limit` / `NextToken`，按名称读取单个流程使用 `GetFlow`。

账号与权限由传入的 AK/SK 或 STS 凭证决定。多账号服务可分别创建 Client，或使用凭证回调提供认证信息。工作流执行角色由调用方配置，业务入口的用户鉴权由宿主负责。

日志可通过 `Config.Logger` / `ConverterConfig.Logger` 配置。FnF 调用失败保留底层错误链，可用 `errors.As` 检查错误类型。

## 后端内部调用

Go 1.24.5 或更高版本。本包使用官方 FnF Go SDK v3.0.1，通过 OpenAPI 调用草稿和资源组接口，并读写流程的日志、追踪和外部存储配置。依赖由 `backend/go.mod` 统一管理。

HTTP 服务直接导入本包。输入分两层：`Config` 提供地域、连接地址和认证信息；每个方法的 Input 提供该次操作的流程名、definition、环境变量或执行输入。

```go
import workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"

client, err := workflow.NewClient(workflow.Config{
    Region: region,
    Endpoint: fnfEndpoint, // API 主机名，不带 https://
    AccessKeyID: ak,
    AccessKeySecret: sk,
    // SecurityToken: token, // 使用 STS 临时凭证时填写
})
if err != nil { return err }

flow, err := client.CreateFlow(ctx, workflow.CreateFlowInput{
    FlowName: "my-flow",
    Definition: definition,
    ExecutionRoleArn: &executionRoleArn,
})
```

普通 AK/SK 填写两个凭证字段；STS 还需填写 SecurityToken。构造函数只检查配置并初始化 Client，不访问网络。本包不隐式读取环境变量，调用方可以自行用 `os.Getenv` 或配置文件读取后传入。

`Config.HTTPClient` 可注入网络配置，`Config.Logger` 可选。默认使用 HTTPS。执行角色是工作流的请求参数，与 Client 的 AK/SK 分开；前者供 FnF 执行节点，后者用来调用 FnF API。

需要自动刷新 STS 时，可选用动态凭证回调。它与直接传 AK/SK/Token 互斥：

```go
client, err := workflow.NewClient(workflow.Config{
    Region: region,
    Endpoint: fnfEndpoint,
    CredentialProvider: workflow.CredentialProviderFunc(
        func(ctx context.Context) (workflow.Credentials, error) {
            return credentialService.GetCurrentCredentials(ctx)
        },
    ),
})
```

回调在实际操作时调用，不在构造时调用。凭证服务负责缓存/刷新；并发使用 Client 时，回调也应支持并发。取消的 context 不会触发凭证获取或网络请求。

## 列表与草稿

FnF ListFlows 没有 Type 筛选参数，所以 本包对每一页过滤 FDL-AI。`Limit` 是 FnF 原始页大小，范围 1..100，0 默认 20。**过滤后这一页为空但 NextToken 非空时，必须继续查询**。三个列表接口都使用原始游标，没有自动扫描全部资源或额外逐项查询。

```go
input := workflow.ListFlowsInput{Limit: 50}
for {
    flows, page, err := client.ListFlows(ctx, input)
    if err != nil { return err }
    consume(flows)
    if !page.HasMore { break }
    input.NextToken = page.NextToken
}
```

草稿保存是完整快照，不是部分更新：

```go
_, err = client.UpdateFlowDraft(ctx, "my-flow", workflow.UpdateFlowDraftInput{
    Definition: editedDefinition, // 必填，不能只传环境变量
    Description: editedDescription,
    ExecutionRoleArn: executionRoleArn,
    EnvironmentConfiguration: workflow.EnvironmentConfiguration{
        Variables: variables,
    },
})
```

空 description / role 和空变量集合表示显式清空。编辑器应携带全部当前编辑值。这样不会触发 FnF 在字段缺失时以当前流程覆盖上一份草稿的行为。并发保存仍可能相互覆盖，需要宿主协调编辑请求。

`GetFlowDraft` 遵循 FnF 语义：当前流程更新后，旧草稿可能失效，读取回到当前流程。`PublishFlowVersion` 只发布当前定义，不发布草稿；需要先 `UpdateFlow`，再发布版本，必要时更新 Alias。各步骤不构成跨请求事务。

版本发布和列表接口返回版本摘要；要取历史定义，调用 `GetFlowVersion`。其 `FlowDescription` 是历史流程描述，版本备注 `Description` 由发布/列表接口返回。未能保证历史快照语义的 external storage/tracing 字段不出现在版本输出中。

## 同步与流式执行

```go
resp, err := client.InvokeFlow(ctx, "my-flow", workflow.InvokeOptions{
    Qualifier: "Default", // 空或 Default：当前定义；其他值：FnF Alias
    Protocol: workflow.ProtocolNative,
    Stream: true,
    Input: json.RawMessage(`{"query":"你好"}`),
})
if err != nil { return err }
defer resp.Body.Close()
_, err = io.Copy(destination, resp.Body)
```

不累计完整 SSE，调用者读取并关闭 Body。HTTP 转发由宿主写入响应头、状态码并及时 Flush。取消 context 会取消网络读取；关闭流不等于停止远端执行。Dify/OpenAI 的流式开关由输入中的 `response_mode` / `stream` 决定。

执行前检查目标流程为 FDL-AI；Alias 路由、版本存在性和节点配置由 FnF 处理，不读取各路由版本来拦截 AgentRun。Dify Chatflow 未显式指定 `Qualifier` / `SessionID` 时原样透传请求体，保留其中的 `workflow_id` / `conversation_id`。显式指定 `Qualifier` 时，已有非空 `workflow_id` 必须与其一致；`Qualifier: "Default"` 在检查后删除 `workflow_id`，让 FnF 执行当前定义，其他 Alias 才注入该字段。仅指定 `SessionID` 不会改动 `workflow_id`。Dify Workflow 请求体始终透传，Alias 通过请求头指定。类型预检和执行并非原子操作，宿主仍需控制外部并发修改。

`InvokeOptions.SessionID` 按协议传递：Native 使用 FnF `SessionId`；Dify Chatflow 使用输入的 `conversation_id`（同时提供且非空时必须一致）；OpenAI 使用 `x-fnf-openai-chat-completion-compatible-session-id` 请求头。Native 的 `sys.conversation_id` 一致性检查由 FnF 负责。Dify Workflow 没有会话续接参数，传入非空 `SessionID` 会返回参数错误；多轮对话应使用 Dify Chatflow。未指定会话 ID 时遵循 FnF 的生成规则。

写 API 和执行请求不自动重试；读 API 保留有限、可取消的重试。宿主传入合理的 context deadline。FnF 网络超时可能出现写入结果不确定，应查询确认后再决定是否重试。

## DSL 转换

转换器独立于工作流 Client，可以直接配置转换服务的完整 HTTP(S) 地址：

```go
converter, err := workflow.NewConverter(workflow.ConverterConfig{
    Endpoint: "http://127.0.0.1:9000/invoke",
    // HTTPClient: &http.Client{Timeout: 60 * time.Second},
    // Headers: http.Header{"Authorization": {"Bearer " + token}},
})
if err != nil {
    return err
}
result, err := converter.ConvertFlowDSL(ctx, &workflow.ConvertFlowDSLInput{
    DSLSource: workflow.DSLSource{
        Provider: "dify",
        Content:  difyJSON,
    },
})
```

`Endpoint` 包含协议、域名/端口和路径，本包原样向该地址 POST JSON，不自动追加 `/invoke`。本地服务可用 HTTP，FC 部署后可填写 HTTP 触发器或自定义域名的 HTTPS 地址。请求使用 `function: "convert"` / `params` 协议，支持 Base64 编码、结果解析、兼容性报告和流程名覆盖。

也可以提供自定义 Invoker，例如通过 FC InvokeFunction API 调用：

```go
converter, err := workflow.NewConverter(workflow.ConverterConfig{
    Invoker: hostFunctionInvoker, // InvokeFunctionSync(ctx, functionName, payload)
    // FunctionName: "my-dsl-converter",
})
```

`Endpoint` 与 `Invoker` / `FunctionName` 互斥；`HTTPClient`、`Headers` 和 `MaxResponseBytes` 仅用于 HTTP 接入。FnF Client 的 `Config.HTTPClient` 不影响此 Converter。

HTTP 接入约定：

- 默认 HTTP Client 超时 120 秒，也尊重请求 context；传入自定义 Client 后保留其 Transport、Timeout 和 CookieJar，且不修改原 Client。
- Header 在创建时复制，`Content-Type` 和 `Accept` 固定为 `application/json`。静态认证可通过 `Headers` 传入；动态签名可由自定义 RoundTripper 实现。本包不读取 FnF 凭证，也不自动为 FC HTTP 触发器签名。FC 权限认证应由接入方配置对应签名，或通过自定义 Invoker 调用 FC API。
- 本包不重试转换请求，不跟随重定向（含自定义 Client），避免更换目标地址或发送方式。
- 响应读取默认最多 64 MiB，可通过 `MaxResponseBytes` 调整；超限可用 `errors.Is(err, workflow.ErrConverterResponseTooLarge)` 判断。
- 非 2xx 返回 `*workflow.ConverterHTTPError`，可用 `errors.As` 取得 `StatusCode`、`RequestID`（读取 FC / ACS 请求 ID 响应头）。错误不附带原始响应体或 URL。HTTP 200 中的 `success: false` 仍按业务错误规则处理。

本地 converter 启动后，在 `backend/internal/workflow` 目录使用附带示例执行真实 HTTP 转换：

```sh
go run ./examples/converter \
  -endpoint http://127.0.0.1:9000/invoke \
  -input /path/to/dify.yaml \
  -output /tmp/converted-flow.json
```

示例将原始 YAML / JSON 文件编码为 Base64 后发送，仅转换 DSL，不创建或执行 FnF 工作流。直接使用 本包时，未指定 `Encoding` 的 `Content` 要求 JSON 对象；YAML 可使用 `Encoding: "base64"` 传入。

宿主提供转换服务身份和网络访问。库保留编码处理、流程名覆盖、兼容性报告和原始节点配置，允许转换结果包含 AgentRun 策略、凭证或工具集引用；不查询 ModelService，不自动补全模型认证，不把 `needs_config` 改为 `compatible`。返回的 `toolsetInstallations`、转换标签仅为报告信息，不自动安装或保存。

转换入口尊重 context 取消和超时；取消、超时及 FC SDK 错误保留错误链，调用方可用 `errors.Is` / `errors.As` 判断。宿主负责决定向最终用户展示哪些错误细节。

本库的 `ConvertFlowDSL` 当前只接受 Dify 输入。AI Studio 画布转换仍由前端或独立 converter 的 JavaScript 转换器负责，生成的 FDL-AI definition 可以直接传入本库。Dify 核心转换算法在独立的 `workflow-dsl-converter` 服务中，不在本包内；可在本地运行或部署到 FC。

## 验证

真实环境的可运行示例见 [examples/smoke/README.md](examples/smoke/README.md)，从 `backend/internal/workflow` 目录运行。复制配置模板并填写地域、FnF Endpoint 和 AK/SK 后，先用 `-mode list` 验证连接，再用 `-mode lifecycle` 验证临时流程的管理与执行，或用 `-mode invoke` 调用已有工作流。程序不会自动选择本机 CLI 账号。

在 `backend` 目录执行以下命令，统一检查 HTTP 服务与工作流包：

```sh
go test ./...
go test -race ./...
go vet ./...
```

TLS fixture 使用真实 FnF SDK 验证请求序列化和响应解析，覆盖管理生命周期、外部创建资源可见性、分页过滤、完整草稿保存与清空、版本/Alias、四种执行协议及会话字段、流式取消、直接 AK/SK/STS 初始化、动态凭证签名刷新、AgentRun 配置透传和 FDL-AI 类型保护；Dify 转换测试覆盖配置保留、取消和底层错误链。

自动化测试使用本地服务验证 HTTP/TLS 请求、认证 Header、错误链、超时取消、响应限额和并发复用。调用转换服务可运行上述示例；本地验证不代表已完成 FC 云端部署验收。
