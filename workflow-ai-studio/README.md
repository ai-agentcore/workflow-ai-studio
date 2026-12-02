# Workflow AI Studio

这是一个工作流应用：AI Studio 画布连接 Go HTTP 服务，由后端内置的 `workflow` 包管理和执行 FnF 工作流。工作流和草稿保存在 FnF，无需部署数据库。

## 仓库边界与调用关系

```text
浏览器
  └─ 宿主前端：工作流列表 / 新建 / 详情 / 修改 / 编辑页
       └─ AI Studio 画布：按版本从 CDN 加载，不包含在本仓库中
            │
            ▼
       Go HTTP 服务
         ├─ 内部 workflow 包 → FnF：CRUDL / 草稿 / Invoke
         ├─ FnF OpenAPI 适配：画布 Debug / 执行查询 / 历史
         ├─ AgentCore SDK：工作空间 / Endpoint 查询
         └─ 通用 OpenAPI：ListAllAgents 及 AgentRun / FC / Devs 资源查询
```

**`frontend/` 是宿主页。**它提供列表、新建、删除、编辑入口和保存按钮，并挂载远程画布。画布的节点、策略、DSL 转换仍由远端 AI Studio 实现。

**`backend/` 包含 HTTP 服务和工作流实现。**`backend/internal/workflow` 与 HTTP 服务使用同一个 Go module、编译成同一个程序。HTTP 层负责读取配置、适配画布协议和查询资源，内部工作流包负责管理和执行 FnF 流程。

| 内容 | 是否包含源码 | 获取方式 |
| --- | --- | --- |
| 宿主前端、Go 服务、测试、脚本、说明 | 是 | 本目录 |
| AI Studio 画布源码与构建产物 | 否 | `widgetVersion` 指定已发布版本，浏览器从 CDN 加载 |
| 工作流实现、测试和示例 | 是 | `backend/internal/workflow/` |
| AgentCore SDK 源码 | 否 | `backend/go.mod` 引用 GitHub 官方 SDK |
| 真实 AK/SK、STS、执行角色配置 | 否 | 本机 `config.local.json`，已忽略 |
| node_modules、dist、可执行文件、日志、截图 | 否 | 安装、构建或运行时生成 |

## 目录结构

```text
workflow-ai-studio/
├── README.md
├── .gitignore
├── config.example.json        # 可提交的空白配置模板
├── config.local.json          # 本机配置与凭证，忽略提交
├── run.sh                     # 构建宿主页、构建 Go 服务、启动或停止
├── frontend/                  # 宿主页面
│   ├── package.json
│   ├── package-lock.json      # 锁住宿主页依赖
│   ├── vite.config.js
│   └── src/
│       ├── FlowManager.tsx    # 工作流列表、新建、详情、基本信息与路由
│       ├── main.tsx           # 挂载远端画布、保存草稿、接收工作流执行流
│       ├── api.ts             # 调用本地 HTTP 服务
│       ├── console-transport.ts # 控制台画布的本地 SSE URL 适配
│       └── style.css
└── backend/                   # Go HTTP 应用
    ├── go.mod / go.sum        # 后端统一管理外部依赖
    ├── main.go               # 启动服务、加载配置、提供静态页面
    └── internal/
        ├── lab/
        │   ├── config.go     # 读取配置，凭证只留在服务端
        │   ├── server.go     # HTTP 路由与内部 workflow 包调用
        │   ├── console.go    # 适配画布的 OneConsole 请求协议
        │   ├── debug.go      # FnF Debug / 历史接口
        │   ├── agentcore.go  # 调用 AgentCore 官方 SDK
        │   ├── resources.go  # 其他资源查询与 ListAllAgents 兼容调用
        │   └── *_test.go
        ├── mockfnf/          # 自动测试及显式 mock 模式的 FnF HTTP fixture
        └── workflow/         # 工作流管理、执行和转换服务调用
            ├── client.go / management.go / invoke.go
            ├── converter.go / converter_http.go
            ├── internal/    # FnF 适配、模型、转换等内部实现
            ├── examples/    # FnF 调用与 HTTP 转换示例
            └── *_test.go
```

`.cache/`、`.logs/`、`test-results/` 是本机运行产物，均不纳入版本管理。`mockfnf/` 是测试代码，正常 `cloud` 模式不启用它。

## 外部依赖如何固定

### AI Studio

在 `config.local.json` 设置：

```json
"widgetVersion": "0.0.222"
```

当前版本从以下已发布 manifest 加载：

`https://dev.g.alicdn.com/alfa/cloud-fnf-widget-module-ai-studio/0.0.222/ali-alfa-cloud-fnf-widget-ai-studio.manifest.json`

这是运行时加载的远端微应用依赖，不是写入 `frontend/package.json` 的 AI Studio npm 包。宿主页通过 npm 引入 ALFA 加载器 `@alicloud/alfa-react`，再由加载器按 `widgetVersion` 加载对应版本的 manifest 和画布资源；`0.0.222` 的 manifest 地址已显式固定。

不需要克隆或构建 `cloud-fnf-widget-module-ai-studio`。前端构建只包含宿主页。当前适配已核对 `0.0.222`；更换画布版本需确认发布渠道和接口协议兼容，不能假定所有历史版本使用同一组接口。

`0.0.222` 使用 `inFnf=true` 展示 MCP FunctionCalling、AgentRun、AgentCore 策略，并使用 `inAgentRun=true` 启用 HTTP 适配。`funagentApiBase` 指向本地 `/api`；AgentCore 查询仍走本地 OneConsole 适配。这里的标志不改变工作流的数据源，工作流始终保存在 FnF。

### 工作流内部包

工作流代码在 `backend/internal/workflow`，使用后端的 `go.mod` 和 `go.sum`。API 和示例见[内部包说明](backend/internal/workflow/README.md)。

在本项目根目录运行以下命令即可构建后端：

```bash
cd backend
go build ./...
```

### AgentCore SDK

HTTP 服务直接引用官方模块 `github.com/alibabacloud-go/agentcore-20260804/v3 v3.3.0`，用于 `ListWorkspaces`、`ListServiceEndpoints` 和 `GetServiceEndpoint`。该版本没有生成 `ListAllAgents` 方法，这个查询继续走通用 OpenAPI。AgentCore 资源查询保留在 HTTP 层，内部工作流包负责 FnF 调用。

## 配置与运行

需要 Node.js 20+、npm、Go 1.24.5+。调用云 API 的凭证在 `config.local.json` 中配置。

首次运行前：

```bash
cp config.example.json config.local.json
chmod 600 config.local.json
```

如果已有 `config.local.json`，直接编辑，不要用模板覆盖。

| 字段 | 含义 |
| --- | --- |
| `listen` | 保持 `127.0.0.1:8088`，服务仅监听回环地址 |
| `region` | 当前为 `cn-shenzhen`，资源查询使用相同地域 |
| `endpoint` | 深圳线上 FnF：`cn-shenzhen.fnf.aliyuncs.com`，不带协议或路径 |
| `accessKeyId` / `accessKeySecret` | 调用 FnF 和资源目录的 AK/SK，仅 Go 服务读取 |
| `securityToken` | STS 临时凭证必填；长期 AK/SK 留空，不自动刷新 STS |
| `executionRoleArn` | 可选。新建工作流时，服务用当前凭证查询 STS 账号并预填该账号的 `aliyunfnfexecutionrole`。若配置了同账号的自定义角色，优先预填该角色。创建时可以手动修改。 |
| `widgetVersion` | 当前为 `0.0.222` |

切换 AK/SK 后重启服务，再打开新建工作流页面即可获取新账号的默认角色。

```bash
./run.sh cloud
# 打开 http://127.0.0.1:8088

./run.sh stop
```

不传参数的 `./run.sh` 也使用真实云模式。服务端不会把配置中的 AK/SK/STS 返回浏览器；云模式的创建、修改、删除和执行会作用于真实 FnF。资源目录使用对应产品的正式控制面；FnF Endpoint 即使改为预发，也不自动把 AgentCore 切到预发。

仅在明确需要离线模拟验证时执行 `./run.sh mock`：它不读取真实凭证，FnF 数据仅保存在内存中，重启清空；资源目录返回未接入错误，不返回伪造的成功空列表。该模式不解释 DSL，也不能验证真实节点执行。

## 已接入的功能与边界

| 能力 | 实现 |
| --- | --- |
| FDL-AI 创建、列表、详情、基本信息修改、删除 | 内部 `workflow` 包 |
| FnF 草稿读取、保存、更新当前定义 | 内部 `workflow` 包 |
| 流式执行当前定义 | `workflow.Client.InvokeFlow`，逐段转发 SSE |
| 画布全流程调试、执行列表、详情、历史 | `debug.go` 直接适配 FnF OpenAPI |
| AgentCore 工作空间、Agent、Endpoint 资源选择 | `agentcore.go` + `ListAllAgents` 通用调用 |
| AgentRun 模型、工具、知识库、runtime、endpoint、凭证查询 | `resources.go` |
| FC 函数、别名、版本查询 | FC OpenAPI，STS GetCallerIdentity 获取调用账号 |
| Devs ModelSet / Toolset 查询 | Devs OpenAPI |

画布顶部的“保存草稿”更新草稿，“保存”更新当前可执行定义。更多菜单中的“重新加载草稿”读取上次保存的草稿，“从当前定义恢复草稿”用当前生效的定义、描述、执行角色和环境变量覆盖草稿。列表中的“编辑”进入画布，详情中的“编辑”修改基本信息。

工作流保存是手动保存；“执行工作流”使用当前定义，不执行尚未应用的草稿。FnF 更新当前定义会使旧草稿失效。同一流程建议只打开一个编辑器，本应用没有跨浏览器写入冲突控制。

未覆盖的接口返回明确错误，不伪装成空数据。远端 `0.0.222` 自身仍有部分失败后返回空列表的逻辑，并在 FnF 模式限制工具列表；本项目没有改动这些画布行为。MCP 子工具列举、资源创建/上传、Dify 导入、单节点调试、版本/Alias 管理面板未完整接通。内部工作流包已有版本/Alias 和转换服务调用能力，页面入口尚未接通。

FnF StopExecution 不支持 Express；断开本地响应流只取消 HTTP 接收，不能保证终止云端执行。服务仅监听本机地址，未提供用户登录或多租户隔离。

## 开发验证

```bash
# 从项目根目录执行，覆盖 HTTP 服务及内部工作流包的测试
(cd backend && GOWORK=off go test -race ./... && GOWORK=off go vet ./...)
(cd frontend && npm ci --registry=https://registry.npmjs.org && npm run build)
```

自动测试通过内部工作流包和官方 FnF SDK 连接本地 TLS FnF fixture，覆盖 CRUD、草稿、版本/Alias、流式接收、取消、字段编码、错误和凭证边界；资源测试验证签名请求、查询参数、分页和失败透传；转换测试覆盖 HTTP 请求和结果解析。这些测试不会修改云端资源。

