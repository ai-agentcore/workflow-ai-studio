# FunFlowDSLConverter

Dify DSL 转换服务，支持完整的双阶段转换流程：
1. **Dify DSL** → **AIStudio DSL** (Python)
2. **AIStudio DSL** → **CloudFlow 流程定义** (TypeScript)

## 🚀 快速开始

```bash
# 1. 安装本地依赖
npm ci
pip3 install -r requirements.txt

# 2. 转换 Dify DSL 为 AI Studio DSL
python3 src/verify_conversion.py -i tests/test_input.yaml -o /tmp/aistudio-output.yaml

# 3. 构建包含运行依赖的 FC ZIP
make package
```

将 `dist/workflow-dsl-converter-fc.zip` 上传到 FC，配置步骤见 [FC 部署与验证](docs/FC_DEPLOY.md)。
构建过程不创建云资源。

### Makefile 目标

```text
make build / package    构建 FC ZIP（使用 ./build.sh）
make package-source     按 MANIFEST 导出源码 ZIP
make verify             检查 FC ZIP 完整性
make clean              清理构建产物
make test-file FILE=xxx  本地转换为 AI Studio DSL
```

## 📁 项目结构

```text
workflow-dsl-converter/
├── src/
│   ├── index.py                       # Python Handler
│   ├── typescript_bridge.py           # TypeScript 桥接
│   ├── converter_wrapper.js           # Node.js CLI Wrapper
│   ├── cloudflow-converter.js          # CloudFlow 转换 bundle
│   ├── dify_to_aistudio_converter.py   # Dify → AIStudio 转换器
│   ├── dsl_compatibility_checker.py    # DSL 兼容性检查器
│   ├── verify_conversion.py           # 本地转换命令
│   └── server.py                      # Flask HTTP Server
├── bootstrap                          # FC Custom Runtime 启动脚本
├── package.json / package-lock.json   # Node.js 依赖声明与锁文件
├── requirements.txt                   # Python 依赖声明
├── build.sh                           # 构建入口
├── scripts/package.py                 # 独立 ZIP 打包
├── scripts/smoke_fc.py                # FC HTTP 验收
├── MANIFEST                           # 源码包文件清单
├── docs/                              # 转换设计、使用指南及 FC 部署说明
└── tests/                             # 转换样例
```

## 🧪 测试

### 本地转换

```bash
python3 src/verify_conversion.py -i tests/test_input.yaml -o /tmp/aistudio-output.yaml
```

### FC HTTP 验收

```bash
python3 scripts/smoke_fc.py --base-url http://127.0.0.1:9000
```

也可将 `tests/fc-invoke.json` 作为 FC 控制台测试事件。样例不调用模型和工具，也不创建工作流。

## 🏗️ 架构

```
┌──────────────────────────────────────────────────┐
│  Dify DSL (JSON)                                │
└──────────────────────────────────────────────────┘
                    ↓
┌──────────────────────────────────────────────────┐
│  Python Handler (index.py)                      │
│  - DSL validation                               │
│  - Compatibility check                          │
│  - Plugin extraction                            │
│  - Dify → AIStudio conversion                   │
└──────────────────────────────────────────────────┘
                    ↓
┌──────────────────────────────────────────────────┐
│  AIStudio DSL (ReactFlow Graph)                 │
└──────────────────────────────────────────────────┘
                    ↓
┌──────────────────────────────────────────────────┐
│  TypeScript Bridge (subprocess)                 │
│  - Python → Node.js                             │
│  - CloudFlowConverter           │
│  - Graph → State Machine                        │
└──────────────────────────────────────────────────┘
                    ↓
┌──────────────────────────────────────────────────┐
│  CloudFlow Definition (YAML)                │
│  Type: StateMachine                             │
│  States: [...]                                  │
└──────────────────────────────────────────────────┘
```

## 🔧 配置

### 环境变量

- `PYTHONUNBUFFERED=1`: Python 立即输出
- `NODE_ENV=production`: Node.js 生产模式
- `FC_SERVER_PORT=9000`: HTTP 服务器端口

### FC Custom Runtime

- **Runtime**: `custom.debian10`
- **Entry**: `/code/bootstrap`
- **Memory**: 1024MB
- **Timeout**: 120s
- **CPU**: 0.5 vCPU

## 📦 依赖

运行依赖由 `requirements.txt`、`package.json` 和 `package-lock.json` 声明。
ZIP 构建下载 Linux x86_64 / Python 3.10 依赖，并使用 `npm ci` 安装锁定的 Node.js 依赖。

## 🚢 部署

```bash
make package
make verify
```

构建产物 `dist/workflow-dsl-converter-fc.zip` 根目录包含：

- `src/`：转换源码及 HTTP 服务。
- `bootstrap`：FC 启动入口。
- `python/`：Linux Python 依赖。
- `node_modules/`：Node.js 运行依赖。
- `fc-invoke.json`：最小转换测试事件。

上传 ZIP 并按 [FC 部署与验证](docs/FC_DEPLOY.md) 配置运行环境。源码包由 `make package-source` 按 `MANIFEST` 中的文件清单生成。

## 📝 Makefile 命令

```bash
make help          # 查看所有命令
make build         # 构建部署包
make verify        # 验证构建产物
make clean         # 清理构建产物
make test-file     # 测试指定文件 (FILE=path/to/dify.yaml)
```

## 🤝 集成

使用 `function / params` 请求格式，通过 `POST /invoke` 调用：

```bash
curl -X POST http://127.0.0.1:9000/invoke \
  -H 'Content-Type: application/json' \
  --data-binary @tests/fc-invoke.json
```

也可以调用 Python 入口 `handler(event, context)`。转换结果及参数结构见 [设计文档](docs/DESIGN.md)。

## 🔍 监控

服务日志输出到标准输出/标准错误；部署到 FC 后可通过函数日志查看。

## 📈 性能

| 场景 | 节点数 | 预期时长 |
|------|--------|---------|
| 简单 | 3 | ~300ms |
| 中等 | 10 | ~500ms |
| 复杂 | 30 | ~1s |

## 🐛 故障排查

部署与验收见 [FC 部署与验证](docs/FC_DEPLOY.md)，转换使用说明见 [使用指南](docs/USAGE_GUIDE.md)。

## 📝 License

MIT

## 👥 贡献者

- AIStudio Team
- FunAgent Core Team
