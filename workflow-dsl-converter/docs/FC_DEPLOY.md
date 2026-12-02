# FC ZIP 部署与验证

上传 `workflow-dsl-converter-fc.zip`。此包包含转换源码、通用 FC HTTP 入口、Linux x86_64 / Python 3.10 依赖和锁定的 npm 依赖。

## 函数配置

| 项目 | 值 |
| --- | --- |
| 运行环境 | 自定义运行时 Debian 10：`custom.debian10` |
| 架构 | x86_64 |
| 启动命令 | `/code/bootstrap` |
| 监听端口 | `9000` |
| 测试建议规格 | 1 vCPU、1024 MB、超时 120 秒 |
| 额外依赖层 / AK / SK | 本包无需配置 |

在 FC 创建或选择函数，设置上述运行环境，然后通过“上传 ZIP 包”上传并部署。ZIP 根目录直接包含 `bootstrap` 和 `src/`，没有多包一层目录。

`bootstrap` 已设置 FC 内置 Python 3.10 和 Node.js 20 的查找路径，以及包内 Python 依赖路径。启动时不会执行 pip/npm 安装，不需要为安装依赖开启公网出口。

HTTP 服务使用 Flask 启动，转换接口为 `POST /invoke`，另有 `POST /initialize` 和 `GET /health`。没有配置 Initializer 时无需启用初始化回调。

## 控制台测试

将 ZIP 中 `fc-invoke.json` 的完整内容粘贴为 FC 测试事件，执行同步调用。它是一个不含模型、工具或凭据的最小 Dify 工作流。

验收结果需要同时满足：

1. `success` 为 `true`。
2. `data.flowName` 为 `fc-converter-smoke`。
3. `data.flowDefinition` 为非空 YAML，包含 `Name`、`States`、`Annotations`。
4. `data.conversionError` 为 `null`。

把事件中的 `function` 改成 `plan` 可单独验证兼容性报告。对于真实业务 DSL，应继续检查兼容性报告以及目标工作流的模型和工具配置。

HTTP 触发器向 `/invoke` POST 相同 JSON。业务转换失败仍以响应体中的 `success`、`errorMsg`、`conversionError` 判断。根路径 `/` 返回服务信息，不执行转换。

## 从干净源码重新构建

```bash
python3 -m venv .venv
make package
```

构建机需有 Python、pip、npm，并能访问公共包源。脚本指定下载 Linux x86_64 / CPython 3.10 wheel，因此可在 macOS 上构建；不会复制本机的原生依赖到 FC。

构建会遵循 pip 的包源配置；若公共 PyPI 下载较慢，可使用 `PIP_INDEX_URL=https://mirrors.aliyun.com/pypi/simple make package`。该设置只影响构建机下载依赖。

`make package-source` 另行生成不含安装产物和 Git 历史的源码 ZIP，包含 MANIFEST 列出的源码文件；部署到 FC 请使用运行包。

官方说明：[Custom Runtime 环境](https://help.aliyun.com/zh/functioncompute/custom-runtime/)、[启动机制](https://www.alibabacloud.com/help/en/functioncompute/principles-1)。
