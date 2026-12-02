# 工作流包手动测试

从 `workflow-ai-studio/backend/internal/workflow` 目录运行以下命令。程序通过内部包的 `workflow.NewClient` 和操作方法调用真实 FnF，不读取阿里云 CLI 账号配置。

先复制并填写配置：

```sh
cp examples/smoke/config.example.json examples/smoke/config.json
```

| 配置项 | 填什么 |
|---|---|
| `region` | 测试地域，例如 `cn-hangzhou` |
| `endpoint` | 对应环境的 FnF API 主机名，不带 `https://`，不是控制台网址 |
| `accessKeyId` / `accessKeySecret` | 测试账号 AK/SK |
| `securityToken` | STS 时填写，否则留空 |
| `executionRoleArn` | 生命周期测试的执行角色，按环境需要填写；纯 Pass 节点不访问其他产品 |

`config.json` 已加入 `.gitignore`。程序不打印配置中的凭证。

## 1. 验证连接与读取权限

```sh
go run ./examples/smoke -mode list
```

仅查询第一页 FDL-AI 流程，不创建或执行资源。返回 0 条不一定有问题：账号可能没有流程，也可能当前页都是其他类型；程序会显示 `hasMore`。

## 2. 验证完整生命周期

```sh
go run ./examples/smoke -mode lifecycle
```

程序生成唯一的 `sdk-smoke-…` 名称，然后验证：

1. 创建 FDL-AI / Express 流程并读取。
2. 保存、读取草稿。
3. 发布版本并确认发布的是当前定义，而不是草稿。
4. 创建、查询、列举 Alias，再通过 Alias 同步执行。
5. 更新当前定义，确认当前执行使用新内容、旧 Alias 仍执行旧版本。
6. 发布新版本、更新 Alias，再执行确认新输出。
7. 删除 Alias、版本和临时流程。

测试流程只有 Pass 节点，不调用模型、AgentCore 或其他云资源；FnF 自身执行按目标环境规则计量。成功步骤输出 `PASS`，清理输出 `CLEAN`；任何操作或清理失败返回非零退出码。HTTP 200 仍会检查执行 `Status`，不能将执行失败当成测试成功。

便于在控制台检查时，可以保留临时流程：

```sh
go run ./examples/smoke -mode lifecycle -keep
```

默认发生错误或 Ctrl-C 也会尝试清理已成功创建的资源。创建/发布请求超时可能出现结果不确定，进程被强制杀死也无法保证清理；按程序打印的流程名到控制台核对。`-keep` 模式需要自行删除测试资源。

## 3. 测试已有 AgentCore / AI 工作流

先在控制台准备好工作流和节点参数，然后运行：

```sh
go run ./examples/smoke -mode invoke \
  -flow '你的流程名' \
  -input '{"query":"你好"}'
```

需要 Alias 时加 `-qualifier '别名'`。输入字段以你的工作流定义为准；该模式不会修改、删除流程，但会真实执行其节点。

查看实时流式输出：

```sh
go run ./examples/smoke -mode invoke \
  -flow '你的流程名' \
  -input '{"query":"你好"}' \
  -stream -timeout 5m
```

流式模式直接转发原始响应，不累计完整内容。流结束只代表读完响应，需检查实际终止事件判断业务是否成功；取消读取不保证停止远端执行。非流式模式会检查执行状态并打印 output。

可以使用 `-config /绝对路径/config.json` 指定其他配置文件。操作默认总超时 2 分钟，清理另有 1 分钟。

## 本地测试

```sh
go test -count=1 -race ./...
go vet ./...
```

这些测试使用本地 HTTP fixture，不访问真实 FnF。手动程序未配置和运行前，不能据此认为真实账号、地域、RAM 权限、AgentCore 节点和外部 Dify FC 已验证可用。

本程序不测试 Dify DSL 转换；转换服务可通过 HTTP Endpoint 或自定义 `FunctionInvoker` 调用，见[转换示例](../../README.md#dsl-转换)。普通 lifecycle 测试不覆盖 AgentCore 的 AG-UI 事件。
