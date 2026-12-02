#!/usr/bin/env node
/**
 * CloudFlowConverter Wrapper for subprocess
 * 从 stdin 或文件读取 AIStudio DSL，输出 Flow Definition YAML 到 stdout
 * 
 * Usage:
 *   echo '<json>' | node converter_wrapper.js           # 从 stdin 读取（推荐，无中间文件）
 *   node converter_wrapper.js <input_file>               # 从文件读取（兼容旧接口）
 * 
 * 注意：不使用 process.exit() 以确保 stdout 完整刷出后再退出
 */

const fs = require('fs');
const yaml = require('yaml');
const crypto = require('crypto');

// 导入打包后的 CloudFlowConverter
const bundle = require('./cloudflow-converter.js');
const CloudFlowConverter = bundle.default || bundle.CloudFlowConverter || bundle;

/**
 * 转义花括号，用于 YAML 中嵌入 JSON
 * @param {string} str 
 * @returns {string}
 */
function escapeBraces(str) {
  return str.replace(/[{}]/g, (match) => `\\${match}`);
}

/**
 * 计算 MD5 校验和
 * @param {object} obj 
 * @returns {string}
 */
function calculateMD5(obj) {
  const jsonStr = JSON.stringify(obj);
  return crypto.createHash('md5').update(jsonStr, 'utf8').digest('hex');
}

/**
 * 输出 JSON 结果到 stdout，确保大数据完整刷出后再退出。
 * 不使用 process.exit() —— 用 callback 确保 write 完成。
 */
function writeOutput(data, exitCode) {
  const str = JSON.stringify(data) + '\n';
  process.stdout.write(str, () => {
    process.exitCode = exitCode;
  });
}

function writeError(data, exitCode) {
  const str = JSON.stringify(data) + '\n';
  process.stderr.write(str, () => {
    process.exitCode = exitCode;
  });
}

/**
 * 读取输入数据：从文件参数或 stdin pipe 读取
 * @returns {Promise<string>} 输入的 JSON 字符串
 */
function readInput() {
  return new Promise((resolve, reject) => {
    const inputFile = process.argv[2];
    
    if (inputFile) {
      if (!fs.existsSync(inputFile)) {
        reject(new Error(`Input file not found: ${inputFile}`));
        return;
      }
      resolve(fs.readFileSync(inputFile, 'utf-8'));
      return;
    }
    
    // 异步读取 stdin pipe（Node.js 的 libuv 要求 stdin 必须用异步 API）
    const chunks = [];
    process.stdin.setEncoding('utf-8');
    process.stdin.on('data', (chunk) => chunks.push(chunk));
    process.stdin.on('end', () => resolve(chunks.join('')));
    process.stdin.on('error', (err) => reject(err));
    process.stdin.resume();
  });
}

async function main() {
  try {
    // 1. 读取并解析 AIStudio DSL（stdin 或文件）
    const fileContent = await readInput();
    const aiStudioDsl = JSON.parse(fileContent);

    // 4. 提取转换所需的数据
    const workflow = aiStudioDsl.workflow || {};
    const graph = workflow.graph || {};
    const nodes = graph.nodes || [];
    const edges = graph.edges || [];
    const conversationVariables = workflow.conversation_variables || [];
    const environmentVariables = workflow.environment_variables || [];
    
    // 提取 flowName（用于状态机 Name 字段）
    const app = aiStudioDsl.app || {};
    const flowName = app.name || 'converted-workflow';

    // 5. 验证至少有一个节点
    if (nodes.length === 0) {
      writeError({ success: false, error: 'No nodes found in AIStudio DSL. At least one node is required.' }, 1);
      return;
    }

    // 6. 创建转换器实例并执行转换
    // 注意：CloudFlowConverter 构造函数参数顺序是 (edges, nodes, ...)
    // 注意：构造函数会自动调用 toCloudFlow()
    const converter = new CloudFlowConverter(
      edges,      // 第1个参数
      nodes,      // 第2个参数
      conversationVariables,
      environmentVariables,
      false       // debug = false
    );

    // 7. 获取转换结果
    const flowObject = converter.outputData;

    // 8. 将状态机 Name 替换为 flowName（确保幂等性）
    if (flowObject && flowObject.Name) {
      flowObject.Name = flowName;
    }

    // 9. 生成 DraggableFlowSpec（前端拖拽编辑器所需的节点布局信息）
    const mapCtx = {
      nodes: nodes,
      edges: edges,
    };
    
    // 添加会话变量（如果存在）
    if (conversationVariables && conversationVariables.length > 0) {
      mapCtx.conversation_variables = conversationVariables;
    }

    // 初始化 Annotations 对象（如果不存在）
    if (!flowObject.Annotations) {
      flowObject.Annotations = {};
    }

    // 设置 DraggableFlowSpec（需要转义花括号）
    flowObject.Annotations.DraggableFlowSpec = escapeBraces(JSON.stringify(mapCtx));
    // 标记需要注册 AgentRun 服务（供下游识别）
    flowObject.Annotations.RegisterAgentRunService = 'true';

    // 计算 CheckSum（用于校验 Flow 是否被修改）
    const checkSumObj = {
      States: flowObject.States || [],
      Annotations: escapeBraces(JSON.stringify(mapCtx)),
    };
    flowObject.Annotations.CheckSum = calculateMD5(checkSumObj);

    // 10. 转换为 YAML 字符串
    const yamlDefinition = yaml.stringify(flowObject);

    // 11. 收集模型引用信息（供 funagent-core 后处理补充 baseUrl/apiKey；VPC/凭据由 FC 已写入 definition）
    // 仅包含使用模型的 Task 节点，通过 stateName 精准定位 definition 中的 State
    const MODEL_ACTIONS = new Set([
      'OpenAI:ChatCompletions',
      'Extensions:Agent',
      'Extensions:QuestionClassifier',
      'Extensions:ParameterExtract',
    ]);

    // 构建 title → modelInfo 映射（从 AIStudio DSL 节点的 _agentrun_model_service_name 字段读取）
    const titleToModelInfo = {};
    for (const node of nodes) {
      const data = node.data || {};
      const title = data.title;
      // LLM / QuestionClassifier / ParameterExtract 节点：model 字段直接包含 _agentrun_model_service_name
      const model = data.model || {};
      if (title && model._agentrun_model_service_name) {
        titleToModelInfo[title] = {
          modelName: model.name || model.mode || '',
          modelServiceName: model._agentrun_model_service_name,
          vpcEndpoint: model.vpc_endpoint || '',
          credentialName: model.agentrun_credential_name || '',
        };
      }
      // Agent 节点：model-selector 在 agent_parameters.model.value（constant），顶层 model-selector/agentModel 为兼容路径
      let agentModel = null;
      const agentParams = data.agent_parameters || {};
      const wrappedModel = agentParams.model || {};
      if (wrappedModel.type === 'constant' && wrappedModel.value && typeof wrappedModel.value === 'object' &&
          wrappedModel.value._agentrun_model_service_name) {
        agentModel = wrappedModel.value;
      } else {
        const top = data['model-selector'] || data.agentModel || {};
        if (top._agentrun_model_service_name) {
          agentModel = top;
        }
      }
      if (title && agentModel && agentModel._agentrun_model_service_name) {
        titleToModelInfo[title] = {
          modelName: agentModel.model || agentModel.name || '',
          modelServiceName: agentModel._agentrun_model_service_name,
          vpcEndpoint: agentModel.vpc_endpoint || '',
          credentialName: agentModel.agentrun_credential_name || '',
        };
      }
    }

    // 递归遍历所有 States（含 Parallel/Foreach 嵌套分支），为包含模型的 Task State 生成 modelReference
    const modelReferences = [];
    function collectModelRefs(states) {
      for (const state of (states || [])) {
        if (state.Type === 'Task' && MODEL_ACTIONS.has(state.Action)) {
          const info = titleToModelInfo[state.Name];
          if (info && info.modelServiceName) {
            modelReferences.push({
              stateName: state.Name,
              action: state.Action,
              modelName: info.modelName,
              modelServiceName: info.modelServiceName,
              vpcEndpoint: info.vpcEndpoint || '',
              agentRunCredentialName: info.credentialName || '',
            });
          }
        }
        // 递归处理 Parallel/Foreach 分支内的嵌套 States
        for (const branch of (state.Branches || [])) {
          collectModelRefs(branch.States || []);
        }
      }
    }
    collectModelRefs(flowObject.States);

    // 12. 输出结果到 stdout（通过 writeOutput 确保大数据完整刷出）
    writeOutput({
      success: true,
      definition: yamlDefinition,
      flowName: flowName,
      modelReferences: modelReferences,
      environmentVariables: environmentVariables,
    }, 0);

  } catch (error) {
    writeError({
      success: false,
      error: error.message || 'Unknown error',
      stack: error.stack,
    }, 1);
  }
}

// 执行主函数
main();
