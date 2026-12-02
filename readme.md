# Workflow AI Studio

在浏览器中编排 AI 工作流，连接 AgentCore Agent，并通过阿里云 CloudFlow（FnF）保存和执行流程。

[运行与配置](workflow-ai-studio/README.md) · [工作流 Go 接口](workflow-ai-studio/backend/internal/workflow/README.md) · [Dify DSL 转换](workflow-dsl-converter/README.md)

## 从这里开始

| 你想做什么 | 从哪里开始 |
| --- | --- |
| 启动工作流管理页面 | [快速开始](#快速开始) |
| 在画布中调用 AgentCore Agent | [使用 AgentCore 节点](#使用-agentcore-节点) |
| 配置地域、凭证和执行角色 | [配置](#配置) |
| 转换已有的 Dify 工作流 | [转换 Dify DSL](#转换-dify-dsl) |
| 扩展后端或运行测试 | [开发](#开发) |

## 功能

- **工作流管理**：创建、查看、编辑和删除 AI Studio 类型的工作流（`FDL-AI`）。
- **可视化编排**：在 AI Studio 画布中配置节点、连接流程、保存草稿和更新当前定义。
- **AgentCore 节点**：查询工作空间、Agent 和 Endpoint，通过 AG-UI 协议调用 Agent。
- **执行与调试**：传入 JSON 执行输入，查看流式响应、执行详情和执行历史。
- **Dify DSL 转换**：通过独立转换服务，将 Dify 工作流转换为 CloudFlow 流程定义。

工作流和草稿由 FnF 保存，流程由 FnF 执行，无需另外部署工作流数据库。Go 工作流包已内置在后端，与 HTTP 服务一起编译。

## 快速开始

### 1. 准备环境

- Go 1.24.5 或更高版本。
- Node.js 20 或更高版本，以及 npm。
- 阿里云账号及 AK/SK；也可以使用包含 SecurityToken 的 STS 临时凭证。
- 目标地域可用的 FnF AI 工作流能力，以及供 FnF 执行节点的 RAM 角色。

首次启动需要下载 Go 和 npm 依赖。浏览器需要能够访问阿里云 CDN，以加载 AI Studio 画布；默认画布版本为 `0.0.222`。

### 2. 下载与配置

```bash
git clone https://github.com/ai-agentcore/workflow-ai-studio.git
cd workflow-ai-studio/workflow-ai-studio
cp config.example.json config.local.json
chmod 600 config.local.json
```

编辑 `config.local.json`，填写凭证，并确认地域和 FnF 地址一致。以下以深圳地域为例：

```json
{
  "listen": "127.0.0.1:8088",
  "region": "cn-shenzhen",
  "endpoint": "cn-shenzhen.fnf.aliyuncs.com",
  "accessKeyId": "YOUR_ACCESS_KEY_ID",
  "accessKeySecret": "YOUR_ACCESS_KEY_SECRET",
  "securityToken": "",
  "executionRoleArn": "",
  "widgetVersion": "0.0.222"
}
```

`executionRoleArn` 留空时，页面会根据当前凭证所属账号预填 `aliyunfnfexecutionrole` 的 ARN。预填不会创建角色，请确认该角色已存在、允许 FnF 扮演，并具有节点所需权限。

### 3. 启动

```bash
./run.sh cloud
```

脚本会安装前端依赖、构建前后端并启动服务。打开 [工作流页面](http://127.0.0.1:8088/#/workflows)：

1. 点击新建，填写工作流名称、描述和执行角色。
2. 在列表中点击「编辑」，进入画布配置节点。
3. 点击「保存」，更新可执行的工作流定义。
4. 展开「执行工作流」，填写 JSON 输入并执行，查看流式输出。

服务在当前终端运行，按 `Ctrl+C` 停止。也可以在另一个终端进入相同目录，执行 `./run.sh stop`。

## 配置

配置文件位于 `workflow-ai-studio/config.local.json`，已加入 Git 忽略规则。AK/SK 由 Go 后端读取，不传给浏览器。

| 配置项 | 说明 |
| --- | --- |
| `listen` | 本地监听地址，默认 `127.0.0.1:8088`；当前服务仅允许绑定回环地址。 |
| `region` | 云资源地域，例如 `cn-shenzhen`。 |
| `endpoint` | FnF API 主机名，不带 `https://`，例如 `cn-shenzhen.fnf.aliyuncs.com`。 |
| `accessKeyId` / `accessKeySecret` | 后端调用云 API 的凭证。 |
| `securityToken` | 使用 STS 临时凭证时填写；普通 AK/SK 留空。 |
| `executionRoleArn` | 创建流程时预填的执行角色。留空或与凭证账号不匹配时，根据当前账号生成默认 ARN。 |
| `widgetVersion` | 从 CDN 加载的 AI Studio 画布版本，默认 `0.0.222`。 |

**调用凭证和执行角色用途不同**：AK/SK 用于管理工作流和查询资源，执行角色用于 FnF 运行节点时访问云资源。更换 AK/SK 不会修改已有工作流的执行角色；可以在工作流详情中编辑。

修改配置后需要重启服务。当前配置文件中的 STS 凭证不会自动刷新，过期后需更新凭证并重启。

## 使用 AgentCore 节点

先在目标地域准备好 AgentCore 工作空间、Agent，以及状态为 Ready、支持 AG-UI 的 Endpoint。

1. 在工作流画布中添加 Agent 节点，选择 AgentCore 策略。
2. 选择工作空间、Agent 和 Endpoint，配置节点输入。
3. 保存工作流，再发起执行。

页面使用后端配置的凭证查询 AgentCore 资源；FnF 使用工作流的执行角色访问 Endpoint 和 API Key。两者都需要相应权限。目标地域的 FnF 后端也需要支持 AgentCore 策略。

## 草稿与执行

| 操作 | 作用 |
| --- | --- |
| 保存草稿 | 保存当前画布，供下次继续编辑，不改变当前可执行定义。 |
| 保存 | 将当前画布保存为可执行定义。 |
| 重新加载草稿 | 重新读取已保存的草稿，替换当前画布。 |
| 从当前定义恢复草稿 | 用当前可执行定义覆盖草稿和画布。 |
| 执行工作流 | 执行已保存的当前定义。草稿中的修改需要先点击「保存」才会参与执行。 |

画布需要手动保存。更新当前定义或在详情中保存基本信息后，原草稿可能失效；需要保留草稿内容时，请先确认再保存。

## 转换 Dify DSL

`workflow-dsl-converter` 是独立的 Python + Node.js 服务，可以本地运行，也可以部署到函数计算（FC）。转换过程为：

```text
Dify DSL → AI Studio DSL → CloudFlow 流程定义
```

仅使用 AI Studio 画布新建和编辑工作流时，无需启动转换器。目前页面尚未接入 Dify 导入，可通过下面的 Go 示例调用转换服务。

### 启动转换服务

准备 Python 3.10 或更高版本、Node.js 和 npm。从仓库根目录执行：

```bash
cd workflow-dsl-converter
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
npm ci --registry=https://registry.npmjs.org
python src/server.py
```

默认 HTTP 转换接口为 `http://127.0.0.1:9000/invoke`。

### 调用转换服务

打开另一个终端，从仓库根目录执行。将 `-input` 替换为实际 Dify YAML 或 JSON 文件路径：

```bash
cd workflow-ai-studio/backend
go run ./internal/workflow/examples/converter \
  -endpoint http://127.0.0.1:9000/invoke \
  -input /path/to/dify.yaml \
  -output /tmp/converted-flow.json
```

Go 示例输出中的 `flow.definition` 是转换后的流程定义，`conversionPlan` 包含兼容性检查结果。示例只执行转换，不创建或执行云端工作流；使用转换结果前，需要根据报告补齐模型、工具和资源配置。

更多说明见 [转换器文档](workflow-dsl-converter/README.md)和 [FC 部署说明](workflow-dsl-converter/docs/FC_DEPLOY.md)。

## 项目结构

```text
workflow-ai-studio/
├── workflow-ai-studio/
│   ├── frontend/                # 工作流管理页面和 AI Studio 画布接入
│   ├── backend/
│   │   ├── main.go              # HTTP 服务入口
│   │   └── internal/
│   │       ├── lab/             # HTTP 接口、资源查询和调试适配
│   │       ├── workflow/        # 工作流 Go 包，直接访问 FnF
│   │       └── mockfnf/         # 本地测试使用的 FnF 模拟服务
│   ├── config.example.json      # 配置模板
│   └── run.sh                   # 构建、启动和停止脚本
├── workflow-dsl-converter/      # Dify DSL 转换服务
├── readme.md
└── LICENSE
```

`internal/workflow` 与 HTTP 服务共用一个 Go module。除页面使用的流程管理、草稿和执行接口外，该包还提供版本和 Alias 管理接口，详见[工作流 Go 接口](workflow-ai-studio/backend/internal/workflow/README.md)。页面尚未提供版本和 Alias 管理入口。

## 开发

在仓库根目录运行后端测试与静态检查：

```bash
cd workflow-ai-studio/backend
go test -race ./...
go vet ./...
```

在另一个终端，从仓库根目录安装前端依赖并构建：

```bash
cd workflow-ai-studio/frontend
npm ci --registry=https://registry.npmjs.org
npm run build
```

后端测试使用本地测试服务。需要验证云端接口时，参见 [FnF 测试示例](workflow-ai-studio/backend/internal/workflow/examples/smoke/README.md)。

## 使用提示

- 工作流列表展示当前凭证在目标账号、地域可见的 `FDL-AI` 流程，包括从其他入口创建的流程。编辑和删除会直接作用于对应的 FnF 资源。
- 当前服务使用一组配置凭证，未提供用户登录和多租户权限管理。
- 草稿不提供跨浏览器编辑冲突处理，避免多人同时编辑同一流程。
- 关闭流式连接只会结束本地接收，不保证停止云端执行。

## 许可证

见 [LICENSE](LICENSE)。
