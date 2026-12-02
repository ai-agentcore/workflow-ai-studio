/******/ (() => { // webpackBootstrap
/******/ 	var __webpack_modules__ = ({

/***/ 554
(module) {

// Stub for ~/cache/common (前端缓存模块)
module.exports = {
  DEFAULT_VARIABLE_BLOCK_WIDTH: 250,
  ASSIGNER_NODE_WIDTH: 280,
  CODE_NODE_WIDTH: 320,
  WEBHOOK_NODE_WIDTH: 320,
  getMapFlattenEnabled: function getMapFlattenEnabled() {
    return false;
  },
  getWorkflowLLMNeedHandleURL: function getWorkflowLLMNeedHandleURL() {
    return false;
  },
  getExecutionMode: function getExecutionMode() {
    return 'Express';
  } // AIStudio 固定值（与 Python 转换器保持一致）
};

/***/ },

/***/ 349
(module) {

// Stub for ~/service/common
module.exports = {
  getToolProviderInfo: function getToolProviderInfo(provider, tool) {
    return {
      provider: provider,
      tool: tool
      // Stub 数据
    };
  },
  MODELS_WITH_THINKING: ['qwen-plus-latest', 'qwen-max-latest', 'deepseek-chat']
};

/***/ },

/***/ 522
(module) {

// Stub for ~/utils/helper
module.exports = {
  camelize: function camelize(str) {
    return str.replace(/[-_\s]+(.)?/g, function (_, c) {
      return c ? c.toUpperCase() : '';
    });
  },
  isJSON: function isJSON(str) {
    try {
      JSON.parse(str);
      return true;
    } catch (e) {
      return false;
    }
  }
};

/***/ },

/***/ 337
(module) {

// Stub for ~/utils
module.exports = {
  isConversationVar: function isConversationVar(id) {
    return id && id.startsWith('sys.conversation_variables.');
  },
  isEnvVar: function isEnvVar(id) {
    return id && id.startsWith('sys.environment_variables.');
  },
  safeJsonParse: function safeJsonParse(json) {
    try {
      return JSON.parse(json);
    } catch (e) {
      return null;
    }
  }
};

/***/ },

/***/ 171
(module) {

// Stub for ~/components/workflow/types and workflow/nodes/*/types
var VarType = {
  string: 'string',
  number: 'number',
  object: 'object',
  array: 'array',
  arrayString: 'arrayString',
  arrayNumber: 'arrayNumber',
  arrayObject: 'arrayObject',
  arrayBoolean: 'arrayBoolean',
  arrayFile: 'arrayFile'
};
var NodeRunningStatus = {
  Running: 'running',
  Succeeded: 'succeeded',
  Failed: 'failed'
};
var ComparisonOperator = {
  contains: 'contains',
  notContains: 'not contains',
  startWith: 'start with',
  endWith: 'end with',
  is: 'is',
  isNot: 'is not',
  empty: 'empty',
  notEmpty: 'not empty',
  equal: '=',
  notEqual: '!=',
  largerThan: '>',
  lessThan: '<',
  largerThanOrEqual: '>=',
  lessThanOrEqual: '<=',
  isNull: 'is null',
  isNotNull: 'is not null'
};
var LogicalOperator = {
  and: 'and',
  or: 'or'
};

// Matches src/components/workflow/nodes/assigner/types.ts WriteMode enum
var WriteMode = {
  overwrite: 'over-write',
  clear: 'clear',
  append: 'append',
  extend: 'extend',
  set: 'set',
  removeFirst: 'removeFirst',
  removeLast: 'removeLast',
  increment: '+=',
  decrement: '-=',
  multiply: '*=',
  divide: '/='
};

// Keep in sync with src/components/workflow/types.ts InputVarType enum
var InputVarType = {
  textInput: 'text-input',
  paragraph: 'paragraph',
  select: 'select',
  number: 'number',
  url: 'url',
  files: 'files',
  json: 'json',
  jsonObject: 'json_object',
  jsonArray: 'json_array',
  contexts: 'contexts',
  iterator: 'iterator',
  singleFile: 'file',
  multiFiles: 'file-list',
  loop: 'loop',
  String: 'string',
  Number: 'number',
  Object: 'object',
  Array: 'array'
};
module.exports = {
  VarType: VarType,
  NodeRunningStatus: NodeRunningStatus,
  ComparisonOperator: ComparisonOperator,
  LogicalOperator: LogicalOperator,
  WriteMode: WriteMode,
  InputVarType: InputVarType
};

/***/ },

/***/ 692
(__unused_webpack_module, exports, __webpack_require__) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.INVOKE_TYPE_MAP = exports.OUTPUT_CONFIG = exports.NODE_TYPE = exports.logicMap = exports.PROTOCOL_PROVIDER_MAP = exports.operatorMap = void 0;
const tslib_1 = __webpack_require__(203);
const types_1 = __webpack_require__(171);
const common_1 = tslib_1.__importDefault(__webpack_require__(554));
exports.operatorMap = {
    [types_1.ComparisonOperator.largerThan]: '>',
    [types_1.ComparisonOperator.lessThan]: '<',
    [types_1.ComparisonOperator.equal]: '==',
    [types_1.ComparisonOperator.notEqual]: '!=',
    [types_1.ComparisonOperator.is]: '==',
    [types_1.ComparisonOperator.isNot]: '!=',
    [types_1.ComparisonOperator.lessThanOrEqual]: '<=',
    [types_1.ComparisonOperator.largerThanOrEqual]: '>=',
    [types_1.ComparisonOperator.notEmpty]: 'NE', // 不为空
    [types_1.ComparisonOperator.empty]: 'IE', // 为空
    [types_1.ComparisonOperator.in]: 'in',
    [types_1.ComparisonOperator.notIn]: '!in',
    [types_1.ComparisonOperator.startWith]: 'startWith',
    [types_1.ComparisonOperator.endWith]: 'endWith',
    [types_1.ComparisonOperator.contains]: 'contains',
    [types_1.ComparisonOperator.notContains]: '!contains',
    [types_1.ComparisonOperator.exists]: 'NE',
    [types_1.ComparisonOperator.notExists]: 'IE',
};
exports.PROTOCOL_PROVIDER_MAP = {
    'bailian': 'Bailian',
    'openai': 'OpenAI',
    'azure': 'Azure',
    'vllm': 'VLLM',
};
exports.logicMap = {
    [types_1.LogicalOperator.and]: '&&',
    [types_1.LogicalOperator.or]: '||',
};
var NODE_TYPE;
(function (NODE_TYPE) {
    NODE_TYPE["MAP_NODE"] = "iteration";
    NODE_TYPE["BRANCH_NODE"] = "branchNode";
    NODE_TYPE["OUTPUT_NODE"] = "outputNode";
    NODE_TYPE["PARALLEL_NODE"] = "parallel";
    NODE_TYPE["HTTP_NODE"] = "http-request";
    NODE_TYPE["CLOUD_NODE"] = "cloudNode";
    NODE_TYPE["CODE_NODE"] = "code";
    NODE_TYPE["FAIL_NODE"] = "failNode";
    NODE_TYPE["LOOP_START_NODE"] = "loop-start";
    NODE_TYPE["LOOP_NODE"] = "loop";
    NODE_TYPE["LOOP_STOP_NODE"] = "loop-end";
    NODE_TYPE["SUB_START_NODE"] = "iteration-start";
    NODE_TYPE["PARALLEL_SUB_START_NODE"] = "parallel-start";
    NODE_TYPE["SUCCEED_NODE"] = "succeedNode";
    NODE_TYPE["WAIT_NODE"] = "waitNode";
    NODE_TYPE["PASS_NODE"] = "passNode";
    NODE_TYPE["LLM_NODE"] = "llm";
    NODE_TYPE["CHOICE_NODE"] = "if-else";
    NODE_TYPE["CLASSIFIER_NODE"] = "question-classifier";
    NODE_TYPE["START_NODE"] = "start";
    NODE_TYPE["TEMPLATE_TRANSFORM_NODE"] = "template-transform";
    NODE_TYPE["END_NODE"] = "end";
    NODE_TYPE["FC_NODE"] = "fc";
    NODE_TYPE["TOOL_NODE"] = "tool";
    NODE_TYPE["AGENT_NODE"] = "agent";
    NODE_TYPE["NOTE"] = "";
    NODE_TYPE["KNOWLEDGE_RETRIEVAL"] = "knowledge-retrieval";
    NODE_TYPE["ANSWER"] = "answer";
    NODE_TYPE["ASSIGNER"] = "assigner";
    NODE_TYPE["PARAMETER_EXTRACTOR"] = "parameter-extractor";
    NODE_TYPE["DOCUMENT_EXTRACTOR"] = "document-extractor";
    NODE_TYPE["VARIABLE_AGGREGATOR"] = "variable-aggregator";
    NODE_TYPE["LIST_OPERATOR"] = "list-operator";
    NODE_TYPE["WORKFLOW"] = "workflow";
})(NODE_TYPE || (exports.NODE_TYPE = NODE_TYPE = {}));
exports.OUTPUT_CONFIG = {
    [NODE_TYPE.HTTP_NODE]: (node) => [
        {
            name: 'body',
            type: 'string',
            key: 'body',
            value: '$Output.Body',
        },
        {
            name: 'status_code',
            key: 'status_code',
            type: 'number',
            value: '$Output.Code',
        },
        {
            header: 'headers',
            key: 'headers',
            type: 'object',
            value: '$Output.Header',
        },
    ],
    [NODE_TYPE.FC_NODE]: (node) => [
        {
            name: 'body',
            type: 'string',
            key: 'body',
            value: '$Output.Body',
        },
        {
            header: 'headers',
            key: 'headers',
            type: 'object',
            value: '$Output.Header',
        },
    ],
    [NODE_TYPE.LLM_NODE]: (node) => {
        const base = node.data.structured_output_enabled && !node.data?.model?.features?.includes('not-support-structured-output')
            ? [
                { name: 'text', key: 'text', type: 'string', value: '$Output.choices[0].message.content' },
                { name: 'structured_output', key: 'structured_output', type: 'object', value: '$Output.structured_output' },
            ]
            : [{ name: 'text', key: 'text', type: 'string', value: '$Output.choices[0].message.content' }];
        const withThinking = node.data?.enableReasoningContent;
        if (withThinking) {
            base.push({ name: 'reasoning_content', key: 'reasoning_content', type: 'string', value: '$Output.choices[0].message.reasoning_content' });
        }
        return base;
    },
    [NODE_TYPE.CLASSIFIER_NODE]: (node) => [
        {
            name: 'class_name',
            key: 'class_name',
            type: 'string',
            value: '$Output.ClassName',
        },
    ],
    [NODE_TYPE.TEMPLATE_TRANSFORM_NODE]: (node) => [
        {
            name: 'output',
            key: 'output',
            type: 'string',
            value: '$Output.output',
        },
    ],
    [NODE_TYPE.CODE_NODE]: (node) => {
        const { outputs } = node.data;
        if (!outputs)
            return [];
        const keys = Object.keys(outputs);
        if (keys.length === 0)
            return [];
        return keys.map((key) => {
            return {
                name: key,
                key,
                type: outputs[key].type,
                value: `$Output.output.${key}`,
            };
        });
    },
    [NODE_TYPE.MAP_NODE]: (node) => {
        const outputType = node.data?.output_type || 'array[object]';
        // Only use new logic if map flatten feature is enabled
        if (common_1.default.getMapFlattenEnabled()) {
            const cleanOutputMode = node.data?.clean_output_mode === true;
            const objectFlattening = node.data?.object_flattening === true;
            let value = '$Output.Items';
            // If clean output mode is enabled, wrap with unwrapMapArray
            if (cleanOutputMode) {
                value = 'unwrapMapArray($Output.Items)';
                // If object flattening is also enabled, wrap with flatten
                if (objectFlattening) {
                    value = `flatten(${value})`;
                }
            }
            return [
                {
                    name: 'output',
                    key: 'output',
                    type: outputType,
                    value,
                },
            ];
        }
        // Fallback to old logic when feature is disabled
        return [
            {
                name: 'output',
                key: 'output',
                type: 'array[object]',
                value: '$Output.Items',
            },
        ];
    },
    [NODE_TYPE.TOOL_NODE]: (node) => {
        if (node.data.provider_type === 'mcpTool' || node.data.provider_type === 'customMcpTool') {
            return [
                {
                    name: 'text',
                    type: 'string',
                    key: 'text',
                    value: '$Output.text',
                },
                {
                    name: 'content',
                    type: 'array[object]',
                    key: 'content',
                    value: '$Output.content',
                },
                {
                    name: 'isError',
                    type: 'boolean',
                    key: 'isError',
                    value: '$Output.isError',
                },
            ];
        }
        if (node.data.provider_type === 'difyTool') {
            return [
                {
                    name: 'text',
                    type: 'string',
                    key: 'text',
                    value: '$Output.text',
                },
                {
                    name: 'files',
                    key: 'files',
                    type: 'array[file]',
                    value: '$Output.files',
                },
                {
                    name: 'json',
                    key: 'json',
                    type: 'array[object]',
                    value: '$Output.json',
                },
            ];
        }
        return [
            {
                name: 'body',
                type: 'string',
                key: 'body',
                value: '$Output.Response.Body',
            },
            {
                name: 'status_code',
                key: 'status_code',
                type: 'number',
                value: '$Output.Response.Code',
            },
            {
                header: 'headers',
                key: 'headers',
                type: 'object',
                value: '$Output.Response.Header',
            },
        ];
    },
    [NODE_TYPE.AGENT_NODE]: () => [
        { name: 'message', type: 'string', key: 'message', value: '$Output.message' },
    ],
    [NODE_TYPE.KNOWLEDGE_RETRIEVAL]: (node) => [
        {
            name: 'result',
            type: 'array[object]',
            key: 'result',
            value: '$Output.result',
        },
    ],
    [NODE_TYPE.DOCUMENT_EXTRACTOR]: (node) => [
        {
            name: 'text',
            type: 'array[string]',
            key: 'text',
            value: '$Output.text',
        },
    ],
    [NODE_TYPE.PARAMETER_EXTRACTOR]: (node) => {
        const output = [];
        const { parameters } = node.data;
        if (parameters && parameters.length > 0) {
            parameters.forEach((param) => {
                output.push({
                    name: param.name,
                    type: param.type,
                    key: param.name,
                    value: `$Output.${param.name}`,
                });
            });
        }
        const static_output = [
            {
                name: '__is_success',
                type: 'number',
                key: '__is_success',
                value: '$Output.IsSuccess',
            },
            {
                name: '__reason',
                type: 'string',
                key: '__reason',
                value: '$Output.Reason',
            },
        ];
        return output.concat(static_output);
    },
    [NODE_TYPE.VARIABLE_AGGREGATOR]: (node) => {
        let output = [];
        const { advanced_settings } = node.data;
        if (advanced_settings && advanced_settings.group_enabled) {
            advanced_settings.groups.forEach((param) => {
                output.push({
                    name: param.group_name,
                    type: param.output_type,
                    key: param.group_name,
                    value: `$Output.${param.group_name}.output`,
                });
            });
            return output;
        }
        output = [
            {
                name: 'output',
                key: 'output',
                type: 'string',
                value: '$Output.output',
            }
        ];
        return output;
    },
    [NODE_TYPE.LIST_OPERATOR]: (node) => {
        return [
            {
                name: 'result',
                type: 'array[string]',
                key: 'result',
                value: '$Output.result',
            },
            {
                name: 'first_record',
                type: 'string',
                key: 'first_record',
                value: '$Output.firstRecord'
            },
            {
                name: 'last_record',
                type: 'string',
                key: 'last_record',
                value: '$Output.lastRecord'
            }
        ];
    },
    [NODE_TYPE.WORKFLOW]: (node) => {
        const { executionMode } = node.data.parameters;
        if (executionMode === "Standard") {
            return [
                {
                    name: 'ExecutionName',
                    type: 'string',
                    key: 'ExecutionName',
                    value: '$Output.ExecutionName',
                },
            ];
        }
        return [
            {
                name: 'output',
                type: 'string',
                key: 'output',
                value: '$Output.Output',
            },
        ];
    },
};
exports.INVOKE_TYPE_MAP = {
    sync: 'Sync',
    async: 'Async',
};


/***/ },

/***/ 648
(__unused_webpack_module, exports, __webpack_require__) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.processFileInput = exports.getDocumentExtractorNode = void 0;
const util_1 = __webpack_require__(608);
const getDocumentExtractorNode = (data, id, constructor, nodes) => {
    const { variable_selector } = data;
    const files = (0, exports.processFileInput)(variable_selector, nodes);
    return [{
            Name: id,
            Action: 'Extensions:DocumentExtractor',
            Type: 'Task',
            TaskMode: 'RequestComplete',
            Parameters: files,
            ...constructor,
        }];
};
exports.getDocumentExtractorNode = getDocumentExtractorNode;
const processFileInput = (variable_selector, nodes) => {
    const node = nodes.find((n) => n.id === variable_selector[0]);
    if ((0, util_1.isStartNode)(node)) {
        return {
            ['files.$']: `$Global["${variable_selector.join('.')}"]`,
        };
    }
    return null;
};
exports.processFileInput = processFileInput;


/***/ },

/***/ 179
(__unused_webpack_module, exports) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.getListOperatorNode = void 0;
const toHump = (name) => name.replace(/_(\w)/g, (all, letter) => letter.toUpperCase());
const convertObjectKeysToHump = (obj) => {
    if (obj === null || typeof obj !== 'object') {
        return obj;
    }
    if (Array.isArray(obj)) {
        return obj.map(item => convertObjectKeysToHump(item));
    }
    const result = {};
    for (const key in obj) {
        if (obj.hasOwnProperty(key)) {
            const newKey = toHump(key);
            result[newKey] = convertObjectKeysToHump(obj[key]);
        }
    }
    return result;
};
const getListOperatorNode = (data, id, constructor, nodes, converter) => {
    const { variable, var_type } = data;
    const params = {
        variable: `{{#${variable.join('.')}#}}`,
        filterBy: convertObjectKeysToHump(data.filter_by),
        extractBy: convertObjectKeysToHump(data.extract_by),
        orderBy: convertObjectKeysToHump(data.order_by),
        limit: data.limit
    };
    const listOperatorParams = converter.transformTemplateString(params, nodes, id, converter.debug);
    if (var_type === 'array[file]') {
        listOperatorParams['variable.$'] = `files_from_url($Global["${variable.join('.')}"])`;
    }
    //   listOperatorParams['variable.$'] = `$Global["${variable.join('.')}"]`
    return [{
            Name: id,
            Action: 'Extensions:ListOperator',
            Type: 'Task',
            TaskMode: 'RequestComplete',
            Parameters: listOperatorParams,
            ...constructor,
        }];
};
exports.getListOperatorNode = getListOperatorNode;


/***/ },

/***/ 186
(__unused_webpack_module, exports, __webpack_require__) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.getLoopStopNode = exports.getLoopSubStartNode = exports.getLoopNode = void 0;
const lodash_es_1 = __webpack_require__(551);
const util_1 = __webpack_require__(608);
const constant_1 = __webpack_require__(692);
const types_1 = __webpack_require__(171);
const getLoopVariableDefaultValue = (variableLabel, loop_variables, conversationVariables = []) => {
    const variable = loop_variables.find(item => item.label === variableLabel);
    if (variable) {
        const type = variable?.value_type;
        if (type === 'constant') {
            if (variable.var_type === types_1.VarType.string) {
                return `"${variable.value}"`;
            }
            else if (variable.var_type === types_1.VarType.number) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.object) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.array) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.arrayString) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.arrayNumber) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.arrayObject) {
                return variable.value;
            }
            else if (variable.var_type === types_1.VarType.arrayBoolean) {
                return JSON.stringify(variable.value);
            }
            return variable.value;
        }
        // 引用变量的情况
        const variableSelector = variable.value;
        if ((0, util_1.isConversationVar)(variableSelector[0])) {
            // 会话变量
            const conversationVariable = conversationVariables.find(item => item.name === variableSelector[1]);
            let defaultValue = conversationVariable?.value;
            if (!(0, lodash_es_1.isNil)(defaultValue)) {
                if (conversationVariable?.value_type === 'string') {
                    defaultValue = `"${defaultValue}"`;
                }
                else if (conversationVariable?.value_type === 'number') {
                    // 保持原值
                }
                else {
                    defaultValue = JSON.stringify(defaultValue);
                }
            }
            if (defaultValue) {
                return `getSessionVariable("${variableSelector[1]}", ${defaultValue})`;
            }
            return `getSessionVariable("${variableSelector[1]}")`;
        }
        return `$Global["${variableSelector.join('.')}"]`;
    }
    return undefined;
};
const getDefaultValueBasedOnType = (type) => {
    if (type === types_1.VarType.string) {
        return '""';
    }
    if (type === types_1.VarType.number) {
        return '0';
    }
    if (type === types_1.VarType.object) {
        return '{}';
    }
    if (type === types_1.VarType.array) {
        return '[]';
    }
    if (type === types_1.VarType.arrayString) {
        return '[]';
    }
    if (type === types_1.VarType.arrayNumber) {
        return '[]';
    }
    if (type === types_1.VarType.arrayObject) {
        return '[]';
    }
    if (type === types_1.VarType.arrayFile) {
        return '[]';
    }
    return '""';
};
const getLoopNode = (data, id, constructor, nodes, createCloudFlowNode, getBranchNodes, conversationVariables, debug, transformTemplateString) => {
    const { loop_variables = [], loop_count, break_conditions = [] } = data;
    const BreakConditions = [`getGlobalVarWithDefault("${id}.SYS_BREAK", false) == true`];
    if (break_conditions && break_conditions.length > 0) {
        break_conditions.forEach(condition => {
            // 若未设置 varType（例如终止条件选的是循环变量），从循环变量定义中解析类型
            let varType = condition.varType;
            if (varType == null && condition.variable_selector?.[0] === id) {
                const loopVar = loop_variables.find((item) => item.label === condition.variable_selector[1]);
                if (loopVar?.var_type != null) {
                    varType = loopVar.var_type;
                }
            }
            // 构建右值
            let rightValue = condition.value;
            if (varType === types_1.VarType.string) {
                rightValue = `"${rightValue}"`;
            }
            if (varType === types_1.VarType.arrayString) {
                if ((0, util_1.isJSON)(rightValue)) {
                    rightValue = rightValue;
                }
                else {
                    rightValue = `"${rightValue}"`;
                }
            }
            // 构建左值
            let leftValue;
            if (debug) {
                const defaultValue = getDefaultValueBasedOnType(varType);
                leftValue = `getWithDefault($Input, "#${condition.variable_selector.join('.')}#", ${defaultValue})`;
            }
            else if (condition.variable_selector[0] === id) {
                // 使用循环变量，有默认值
                const variable = loop_variables.find(item => item.label === condition.variable_selector[1]);
                if (variable) {
                    leftValue = `getGlobalVarWithDefault("${condition.variable_selector.join('.')}", ${getLoopVariableDefaultValue(condition.variable_selector[1], loop_variables, conversationVariables)})`;
                }
                else {
                    return; // 变量不存在，跳过
                }
            }
            else if ((0, util_1.isConversationVar)(condition.variable_selector[0])) {
                const conversationVariable = conversationVariables.find(item => item.name === condition.variable_selector[1]);
                let defaultValue = conversationVariable?.value;
                if (!(0, lodash_es_1.isNil)(defaultValue)) {
                    if (conversationVariable?.value_type === 'string') {
                        defaultValue = `"${defaultValue}"`;
                    }
                    else if (conversationVariable?.value_type === 'number') {
                        // 保持原值
                    }
                    else {
                        defaultValue = JSON.stringify(defaultValue);
                    }
                }
                if (defaultValue) {
                    leftValue = `getSessionVariable("${condition.variable_selector[1]}", ${defaultValue})`;
                }
                else {
                    leftValue = `getSessionVariable("${condition.variable_selector[1]}")`;
                }
            }
            else {
                leftValue = `getGlobalVarWithDefault("${condition.variable_selector.join('.')}", ${getDefaultValueBasedOnType(varType)})`;
            }
            // 使用公共函数构建条件表达式
            BreakConditions.push((0, util_1.buildConditionExpression)(leftValue, rightValue, condition.comparison_operator, varType));
        });
    }
    const MaxRounds = loop_count;
    const subStartNodes = nodes.filter((item) => item.parentId === id && (0, lodash_es_1.get)(item, 'data.type') === constant_1.NODE_TYPE.LOOP_START_NODE);
    const _branches = (0, lodash_es_1.map)(subStartNodes, (item) => getBranchNodes(item.id));
    const Processor = (0, lodash_es_1.map)(_branches, (item) => {
        return {
            StartAt: (0, util_1.getNodeName)(item[0], nodes),
            States: (0, lodash_es_1.map)(item, (i) => createCloudFlowNode(nodes.find((node) => node.id === i))[0]),
        };
    })[0];
    const OutputConstructor = {};
    if (loop_variables) {
        loop_variables.map(item => {
            OutputConstructor[`${item.label}.$`] = `getGlobalVarWithDefault("${id}.${item.label}", ${getLoopVariableDefaultValue(item.label, loop_variables, conversationVariables)})`;
        });
    }
    return [
        {
            Name: id,
            Type: 'Loop',
            BreakConditions: transformTemplateString(BreakConditions),
            MaxRounds,
            Processor,
            ...constructor,
            OutputConstructor,
        },
    ];
};
exports.getLoopNode = getLoopNode;
const getLoopSubStartNode = (data, id, constructor, nodes, node, conversationVariables = []) => {
    const loopNode = nodes.find((n) => n.id === node.parentId);
    if (loopNode) {
        const loop_variables = loopNode.data?.loop_variables || [];
        let globalConstructor = {
            [`${loopNode.id}.SYS_BREAK`]: false,
        };
        let outputConstructor = {};
        if (loop_variables) {
            loop_variables.map(item => {
                const key = item?.label;
                const defaultValue = getLoopVariableDefaultValue(key, loop_variables, conversationVariables);
                globalConstructor[`${loopNode.id}.${key}.$`] = `getGlobalVarWithDefault("${loopNode.id}.${key}", ${defaultValue})`;
                outputConstructor[`${key}.$`] = `getGlobalVarWithDefault("${loopNode.id}.${key}", ${defaultValue})`;
            });
        }
        return [{
                Type: 'Pass',
                ...constructor,
                Name: node.id,
                GlobalConstructor: globalConstructor,
                OutputConstructor: outputConstructor,
            }];
    }
    return [{
            Type: 'Pass',
            ...constructor,
            Name: node.id,
        }];
};
exports.getLoopSubStartNode = getLoopSubStartNode;
const getLoopStopNode = (data, id, constructor, nodes, node) => {
    const loopNode = nodes.find((n) => n.id === node.parentId);
    if (loopNode) {
        return [{
                Name: id,
                Type: 'Pass',
                ...constructor,
                GlobalConstructor: {
                    [`${loopNode.id}.SYS_BREAK`]: true,
                },
            }];
    }
    return [{
            Name: id,
            Type: 'Pass',
            ...constructor,
        }];
};
exports.getLoopStopNode = getLoopStopNode;


/***/ },

/***/ 228
(__unused_webpack_module, exports) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.getVariableAggregatorNode = void 0;
const toHump = (name) => name.replace(/_(\w)/g, (all, letter) => letter.toUpperCase());
const convertObjectKeysToHump = (obj) => {
    if (obj === null || typeof obj !== 'object') {
        return obj;
    }
    if (Array.isArray(obj)) {
        return obj.map((item) => convertObjectKeysToHump(item));
    }
    const result = {};
    for (const key in obj) {
        if (obj.hasOwnProperty(key)) {
            const newKey = toHump(key);
            result[newKey] = convertObjectKeysToHump(obj[key]);
        }
    }
    return result;
};
const getVariableAggregatorNode = (data, id, constructor, nodes, getParamsInString, debug) => {
    const { variables, advanced_settings } = data;
    let params;
    if (advanced_settings && advanced_settings.group_enabled) {
        const convertedGroups = {};
        advanced_settings.groups.forEach((group) => {
            const groupName = group.group_name;
            convertedGroups[groupName] = {
                ['variables.$']: `toArray(${group.variables
                    .map((variable) => getParamsInString(`{{#${variable.join('.')}#}}`, nodes, id, debug))
                    .join(', ')})`
            };
            params = {
                advancedSettings: {
                    groupEnabled: advanced_settings.group_enabled || true,
                    groups: convertedGroups,
                },
            };
        });
    }
    else {
        params = {
            ['variables.$']: `toArray(${variables
                .map((variable) => getParamsInString(`{{#${variable.join('.')}#}}`, nodes, id, debug))
                .join(', ')})`,
        };
    }
    return [
        {
            Name: id,
            Action: 'Extensions:VariableAggregator',
            Type: 'Task',
            TaskMode: 'RequestComplete',
            Parameters: params,
            ...constructor,
        },
    ];
};
exports.getVariableAggregatorNode = getVariableAggregatorNode;


/***/ },

/***/ 279
(__unused_webpack_module, exports, __webpack_require__) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.getWorkflowNode = void 0;
const util_1 = __webpack_require__(608);
const getWorkflowNode = (data, id, constructor, nodes, converterInstance // 添加转换器实例以访问transformTemplateString方法
) => {
    // 从数据中提取参数
    const { parameters } = data;
    const resourceArn = parameters?.resourceArn;
    const sessionId = parameters?.sessionId;
    const enableSessionReuse = parameters?.enableSessionReuse;
    const executionMode = parameters?.executionMode;
    const executionName = parameters?.executionName;
    const input = parameters?.input;
    const qualifier = parameters?.qualifier;
    // 构建执行参数
    const executionParams = {};
    // 设置资源ARN
    if (resourceArn) {
        executionParams.resourceArn = resourceArn;
    }
    // 只有当 executionMode 是 "Express" 时，才包含 enableSessionReuse 和 sessionId
    if (executionMode === "Express") {
        if (enableSessionReuse) {
            executionParams.enableSessionReuse = true; // 启用会话复用，不设置sessionId
        }
        else if (sessionId && sessionId !== "") {
            executionParams.sessionId = sessionId;
        }
    }
    // 如果指定了执行模式，则添加到参数中
    if (executionMode && executionMode !== "") {
        executionParams.executionMode = executionMode;
    }
    // 如果指定了执行名称，则添加到参数中
    if (executionName && executionName !== "") {
        executionParams.executionName = executionName;
    }
    if (qualifier && qualifier !== "") {
        executionParams.qualifier = qualifier;
    }
    // 如果指定了输入数据，则添加到参数中
    if (input) {
        const { value, isParam } = (0, util_1.parseObjectContent)(input, converterInstance, nodes, id);
        if (isParam) {
            executionParams["input.$"] = value;
        }
        else {
            executionParams.input = value;
        }
    }
    // 构建返回结果，匹配示例格式
    const result = {
        Name: id, // 使用节点标题作为Name
        Type: 'Task',
        Action: executionMode === 'Express' ? 'FNF:StartSyncExecution' : 'FNF:StartExecution', // 根据示例修改为同步调用
        TaskMode: 'RequestComplete',
        Parameters: converterInstance.transformTemplateString(executionParams, nodes, id, converterInstance.debug),
        ...constructor,
    };
    return [result];
};
exports.getWorkflowNode = getWorkflowNode;


/***/ },

/***/ 608
(__unused_webpack_module, exports, __webpack_require__) {

"use strict";

Object.defineProperty(exports, "__esModule", ({ value: true }));
exports.removeEmptyKeyValue = exports.getNodeName = exports.isFromStreamableNode = exports.isReasoningContent = exports.isGettingFileMetaData = exports.getFileVarType = exports.isFileVar = exports.processVisionInput = exports.isStartNode = exports.isEnvVar = exports.isConversationVar = exports.isInAnswerNode = exports.isStructuredOutput = exports.parseObjectContent = exports.isKnowledgeNode = exports.isParam = exports.ASSIGNER_TYPE_MAP = exports.ASSIGNER_NO_VALUE_OPERATION_TYPES = exports.ASSIGNER_OPERATION_MAP = exports.isStringNumber = exports.SYS_INPUT = exports.GLOBAL_INPUT_NAME = exports.PARAM_REGEX = void 0;
exports.isJSON = isJSON;
exports.generateRandomString = generateRandomString;
exports.convertMultiLineToSingleLine = convertMultiLineToSingleLine;
exports.escapeBraces = escapeBraces;
exports.unescapeBraces = unescapeBraces;
exports.isEndNode = isEndNode;
exports.getOutputConstructor = getOutputConstructor;
exports.getLLMEnableThinking = getLLMEnableThinking;
exports.getGlobalConstructor = getGlobalConstructor;
exports.getRetryConfig = getRetryConfig;
exports.getNextMap = getNextMap;
exports.getInMap = getInMap;
exports.buildConditionExpression = buildConditionExpression;
const lodash_1 = __webpack_require__(551);
const constant_1 = __webpack_require__(692);
const types_1 = __webpack_require__(171);
const types_2 = __webpack_require__(171);
exports.PARAM_REGEX = /\{\{\#([\w.\[\]%#]+)\#\}\}/g;
exports.GLOBAL_INPUT_NAME = 'GLOBAL_WORKFLOW_INPUT';
exports.SYS_INPUT = 'sys.Input';
/**
 * 规范化 JSON 字符串，使 JSON.parse 能正确解析：
 * - 替换 JSON 不允许的 Unicode 换行符（U+2028/U+2029）、去除 BOM
 * - 将非标准空白字符（如不换行空格 U+00A0）替换为普通空格，避免 "Expected property name or '}' in JSON at position 2"
 */
function normalizeJsonString(str) {
    return str
        .replace(/\uFEFF/g, '') // BOM
        .replace(/\u2028/g, '\n') // Line Separator
        .replace(/\u2029/g, '\n') // Paragraph Separator
        .replace(/\u00A0/g, ' ') // Non-breaking space (常见于表单/粘贴) -> 普通空格
        .replace(/\u3000/g, ' '); // Ideographic space -> 普通空格
}
function isJSON(str) {
    if (typeof str == 'string') {
        try {
            const normalized = normalizeJsonString(str);
            var obj = JSON.parse(normalized);
            if (typeof obj == 'object' && obj) {
                return true;
            }
            else {
                return false;
            }
        }
        catch (e) {
            return false;
        }
    }
    return false;
}
const isStringNumber = (str) => {
    // 使用 Lodash 的 isNaN 函数来判断字符串是否可以转换为数字
    return !(0, lodash_1.isNaN)((0, lodash_1.toNumber)(str));
};
exports.isStringNumber = isStringNumber;
exports.ASSIGNER_OPERATION_MAP = {
    [types_1.WriteMode.append]: 'append',
    [types_1.WriteMode.clear]: 'clear',
    [types_1.WriteMode.overwrite]: 'overwrite',
    [types_1.WriteMode.decrement]: 'subtract',
    [types_1.WriteMode.divide]: 'divide',
    [types_1.WriteMode.multiply]: 'multiply',
    [types_1.WriteMode.set]: 'assign',
    [types_1.WriteMode.extend]: 'extend',
    [types_1.WriteMode.increment]: 'add',
    [types_1.WriteMode.removeFirst]: 'removeFirst',
    [types_1.WriteMode.removeLast]: 'removeLast'
};
exports.ASSIGNER_NO_VALUE_OPERATION_TYPES = [types_1.WriteMode.removeLast, types_1.WriteMode.removeFirst, types_1.WriteMode.clear];
exports.ASSIGNER_TYPE_MAP = {
    [types_2.VarType.object]: 'Object',
    [types_2.VarType.arrayObject]: 'Array[object]',
    [types_2.VarType.arrayNumber]: 'Array[number]',
    [types_2.VarType.arrayString]: 'Array[string]',
    [types_2.VarType.number]: 'Number',
    [types_2.VarType.string]: 'String',
};
function generateRandomString(length, randomString = '') {
    randomString += Math.random().toString(20).substr(2, length);
    if (randomString.length > length)
        return randomString.slice(0, length);
    return generateRandomString(length, randomString);
}
/** 多行转单行，并将 \n \t \r 等转义序列替换为空格，便于嵌入模板字符串 */
function convertMultiLineToSingleLine(str, replaceNewline = true) {
    const escapedStr = JSON.stringify(str).slice(1, -1);
    if (replaceNewline) {
        return escapedStr
            .replace(/\\n/g, ' ')
            .trim();
    }
    else {
        return escapedStr;
    }
}
const isParam = (str) => {
    if ((0, lodash_1.isString)(str)) {
        const placeholders = str.match(exports.PARAM_REGEX) || [];
        return placeholders.length > 0;
    }
    return false;
};
exports.isParam = isParam;
function escapeBraces(str) {
    // 构建正则表达式，匹配 `{` 和 `}`
    const regex = /[{}]/g;
    // 使用 `replace` 方法进行替换
    return str.replace(regex, (match) => `\\${match}`);
}
function unescapeBraces(str) {
    // 构建正则表达式，匹配 `\{` 和 `\}`
    const regex = /\\([{}])/g;
    // 使用 `replace` 方法进行替换
    return str.replace(regex, '$1');
}
const isKnowledgeNode = (id, nodes) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    if (id === 'context') {
        return true;
    }
    const node = nodes.find((n) => n.id === id);
    if (node && node.data.type === constant_1.NODE_TYPE.KNOWLEDGE_RETRIEVAL) {
        return true;
    }
    return false;
};
exports.isKnowledgeNode = isKnowledgeNode;
// 渲染必须为 Object 或 Array 类型的参数
const parseObjectContent = (transformedString, converterInstance, nodes, id) => {
    try {
        // 检查input是否是字符串，只有字符串才进行JSON解析
        if (typeof transformedString === 'string') {
            // 先 trim，再规范化 JSON 不允许的 Unicode 字符（U+2028/U+2029 等）
            const trimmedString = transformedString.trim();
            const normalizedString = normalizeJsonString(trimmedString);
            // 检查是否是有效的 JSON 格式
            if (isJSON(normalizedString)) {
                const res = JSON.parse(normalizedString);
                return {
                    value: res,
                    isParam: false,
                };
            }
            else {
                // 如果不是有效的 JSON，抛出错误进入 catch 块处理
                throw new Error('Not a valid JSON string');
            }
        }
        else {
            // 如果input不是字符串，直接使用该值
            return {
                value: transformedString,
                isParam: false,
            };
        }
    }
    catch (error) {
        // 确保 transformedString 是字符串类型
        const stringValue = typeof transformedString === 'string' ? transformedString : String(transformedString);
        const trimmedString = stringValue.trim();
        const isFullVariableReference = /^\{\{#[\w.\[\]%#]+#\}\}$/.test(trimmedString);
        if (isFullVariableReference) {
            // 如果是完整的变量引用，则直接使用转换后的模板字符串
            return {
                value: converterInstance.transformTemplateString(trimmedString, nodes, id, converterInstance.debug),
                isParam: true,
            };
        }
        else {
            // 否则，使用 stringToJson 包裹
            return {
                value: `stringToJson(${converterInstance.transformTemplateString(trimmedString, nodes, id, converterInstance.debug, true, true, false, true)})`,
                isParam: true,
            };
        }
    }
};
exports.parseObjectContent = parseObjectContent;
// 如果是结构化输出
const isStructuredOutput = (id, nodes, secondParam) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    if (id === 'context') {
        return true;
    }
    const node = nodes.find((n) => n.id === id);
    if (node && node.data.type === constant_1.NODE_TYPE.LLM_NODE && secondParam === 'structured_output') {
        return true;
    }
    return false;
};
exports.isStructuredOutput = isStructuredOutput;
// 节点是不是Answer节点
const isInAnswerNode = (id, nodes) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    const node = nodes.find((n) => n.id === id);
    if (node && node.data.type === constant_1.NODE_TYPE.ANSWER) {
        return true;
    }
    return false;
};
exports.isInAnswerNode = isInAnswerNode;
const isConversationVar = (id) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    if (id === "conversation") {
        return true;
    }
    return false;
};
exports.isConversationVar = isConversationVar;
// 是否为环境变量
const isEnvVar = (id) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    if (id.startsWith('env')) {
        return true;
    }
    return false;
};
exports.isEnvVar = isEnvVar;
const isStartNode = (node) => {
    if (!node) {
        return false;
    }
    return node.data.type === constant_1.NODE_TYPE.START_NODE;
};
exports.isStartNode = isStartNode;
const processVisionInput = (vision, nodes) => {
    const { configs, enabled } = vision;
    if (!enabled) {
        return null;
    }
    const { detail, variable_selector } = configs;
    const node = nodes.find((n) => n.id === variable_selector[0]);
    if ((0, exports.isStartNode)(node)) {
        const variable = node.data.variables.find((v) => v.variable === variable_selector[1]);
        if (variable.type === types_2.InputVarType.singleFile) {
            return {
                detail: detail,
                ['resources.$']: `toArray($Global["${variable_selector.join('.')}"])`,
            };
        }
        else if (variable.type === types_2.InputVarType.multiFiles) {
            return {
                detail: detail,
                ['resources.$']: `$Global["${variable_selector.join('.')}"]`,
            };
        }
        return null;
    }
    else if (node.data.type === constant_1.NODE_TYPE.TOOL_NODE && node.data.provider_type === "difyTool") {
        return {
            detail: detail,
            ['resources.$']: `$Global["${node.id}.files"]`,
        };
    }
    return null;
};
exports.processVisionInput = processVisionInput;
const isFileVar = (id, variableName, nodes) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    const node = nodes.find((n) => n.id === id);
    if (node && (0, exports.isStartNode)(node)) {
        const variable = node.data.variables.find((v) => v.variable === variableName);
        if (variable && (variable.type === types_2.InputVarType.singleFile || variable.type === types_2.InputVarType.multiFiles)) {
            return true;
        }
        else {
            return false;
        }
    }
    return false;
};
exports.isFileVar = isFileVar;
const getFileVarType = (id, variableName, nodes) => {
    const node = nodes.find((n) => n.id === id);
    if (node && (0, exports.isStartNode)(node)) {
        const variable = node.data.variables.find((v) => v.variable === variableName);
        return variable?.type;
    }
    return null;
};
exports.getFileVarType = getFileVarType;
const isGettingFileMetaData = (param) => {
    if ((0, lodash_1.isEmpty)(param)) {
        return false;
    }
    if (param.split('.').length > 2) {
        return true;
    }
    return false;
};
exports.isGettingFileMetaData = isGettingFileMetaData;
const isReasoningContent = (paramArray, nodes) => {
    if (!paramArray || paramArray[1] !== 'reasoning_content')
        return false;
    const node = nodes.find((n) => n.id === paramArray[0]);
    if (!node)
        return false;
    return node.data.type === constant_1.NODE_TYPE.LLM_NODE && !!node.data.enableReasoningContent;
};
exports.isReasoningContent = isReasoningContent;
const isFromStreamableNode = (id, nodes) => {
    if ((0, lodash_1.isEmpty)(id)) {
        return false;
    }
    const node = nodes.find((n) => n.id === id);
    if (node && (node.data.type === constant_1.NODE_TYPE.LLM_NODE || node.data.type === constant_1.NODE_TYPE.AGENT_NODE)) {
        return true;
    }
    return false;
};
exports.isFromStreamableNode = isFromStreamableNode;
const getNodeName = (id, nodes) => {
    const node = nodes.find((item) => item.id === id);
    return node?.data?.title || id;
};
exports.getNodeName = getNodeName;
function isEndNode(node, edges) {
    return edges.filter((edge) => edge.source === node.id).length === 0;
}
/**
 * 向上递归查找第一个 MAP_NODE 类型的父节点
 * @param nodeId 起始节点 ID
 * @param nodes 所有节点列表
 * @returns 返回 MAP_NODE 父节点，如果没找到返回 null
 */
function findMapNodeParent(nodeId, nodes) {
    if (!nodeId)
        return null;
    let currentNode = nodes.find((i) => i.id === nodeId);
    while (currentNode?.parentId) {
        const parentNode = nodes.find((i) => i.id === currentNode.parentId);
        if (parentNode?.data.type === constant_1.NODE_TYPE.MAP_NODE) {
            return parentNode;
        }
        currentNode = parentNode;
    }
    return null;
}
// 输出构建
function getOutputConstructor(outputArray, id, nodes, node, edges) {
    if ((0, lodash_1.isEmpty)(outputArray) || (0, lodash_1.isEmpty)(nodes)) {
        return {};
    }
    const res = {};
    // 向上递归查找第一个 MAP_NODE 类型的父节点
    const parentNode = findMapNodeParent(node?.id, nodes);
    const parentId = parentNode?.id;
    if (parentId && parentNode) {
        // 判断当前节点的直接父节点是否是 PARALLEL 节点
        const currentNodeDirectParent = nodes.find((i) => i.id === node?.parentId);
        const isInParallel = currentNodeDirectParent?.data.type === constant_1.NODE_TYPE.PARALLEL_NODE;
        const indexVariable = isInParallel ? `$Global["map_${parentId}_index"]` : '$Context.Scope.MapIterationIndex';
        if (isEndNode(node, edges) &&
            parentNode.data.output_selector?.length > 0 &&
            parentNode.data.output_selector[0] !== id) {
            const sel = parentNode.data.output_selector;
            const outputKeyPath = sel.length > 2 ? sel.slice(1).join('.') : sel[1];
            let finalKey = `${outputKeyPath}.$`;
            // const outputNode = nodes.find((i) => i.id === sel[0])
            // if (outputNode.data.type === NODE_TYPE.VARIABLE_AGGREGATOR) {
            //   finalKey = '$' // 变量聚合节点，直接取输出变量
            // }
            const globalObjKey = `format("${parentId}_{}_${sel[0]}.${sel[1]}", ${indexVariable})`;
            if (sel.length > 2) {
                res[finalKey] = `getWithDefault($Global[${globalObjKey}], "$.${sel[2]}", "")`;
            }
            else {
                res[finalKey] = `$Global[${globalObjKey}]`;
            }
        }
        else if (
        // 如果取最后一个节点的值作为输出，直接取输出变量（支持结构化输出字段路径）
        isEndNode(node, edges) &&
            parentNode.data.output_selector?.length > 0 &&
            parentNode.data.output_selector[0] === id) {
            const sel = parentNode.data.output_selector;
            const vars_id = sel[1];
            const output = outputArray.find((item) => item.key === vars_id);
            const outputKeyPath = sel.length > 2 ? sel.slice(1).join('.') : sel[1];
            let finalKey = `${outputKeyPath}.$`;
            // if (node.data.type === NODE_TYPE.VARIABLE_AGGREGATOR) {
            //   finalKey = '$' // 变量聚合节点，直接取输出变量
            // }
            if (sel.length > 2) {
                res[finalKey] = `getWithDefault(${output.value}, "$.${sel[2]}", "")`;
            }
            else {
                res[finalKey] = output.value;
            }
        }
        else {
            const arr = [];
            for (const item of outputArray) {
                arr.push(`[format("${parentId}_{}_${id}.${item.key}", ${indexVariable}), ${item.value}]`);
            }
            res['$'] = `fromPairs([${arr.join(',')}])`;
        }
    }
    else {
        for (const item of outputArray) {
            res[`${item.key}.$`] = item.value;
        }
    }
    return res;
}
function getLLMEnableThinking(model) {
    // 检查 enable_thinking 是否被设置（不是 null/undefined）
    if (!(0, lodash_1.isNil)(model?.completion_params?.enable_thinking)) {
        return model?.completion_params?.enable_thinking;
    }
    else if (model?.features?.includes('need-disable-thinking-to-structured-output')) {
        return false;
    }
    else {
        return undefined;
    }
}
function getGlobalConstructor(outputArray, id, nodes) {
    if ((0, lodash_1.isEmpty)(outputArray) || (0, lodash_1.isEmpty)(nodes)) {
        return {};
    }
    const res = {};
    const node = nodes.find((item) => item.id === id);
    // 向上递归查找第一个 MAP_NODE 类型的父节点
    const parentNode = findMapNodeParent(node?.id, nodes);
    const parentId = parentNode?.id;
    if (parentId && parentNode) {
        // 判断当前节点的直接父节点是否是 PARALLEL 节点
        const currentNodeDirectParent = nodes.find((i) => i.id === node?.parentId);
        const isInParallel = currentNodeDirectParent?.data.type === constant_1.NODE_TYPE.PARALLEL_NODE;
        const indexVariable = isInParallel ? `$Global["map_${parentId}_index"]` : '$Context.Scope.MapIterationIndex';
        const arr = [];
        for (const item of outputArray) {
            arr.push(`[format("${parentId}_{}_${id}.${item.key}", ${indexVariable}), ${item.value}]`);
        }
        res['$'] = `fromPairs([${arr.join(',')}])`;
    }
    else {
        for (const item of outputArray) {
            if (item.key.startsWith('sys.')) {
                res[`${item.key}.$`] = item.value;
            }
            else {
                res[`${id}.${item.key}.$`] = item.value;
            }
        }
    }
    return res;
}
function getRetryConfig(data, id) {
    const retry_config = data.retry_config;
    if (retry_config && retry_config.retry_enabled) {
        return [
            {
                Errors: ['FnF.ALL'],
                Description: `${id} Retry Config`,
                MaxAttempts: (0, lodash_1.toNumber)(retry_config.max_retries),
                IntervalSeconds: (0, lodash_1.toNumber)(retry_config.retry_interval),
            },
        ];
    }
    else {
        return undefined;
    }
}
const removeEmptyKeyValue = (obj) => {
    for (const key in obj) {
        if (obj[key] === '') {
            delete obj[key];
        }
    }
    return obj;
};
exports.removeEmptyKeyValue = removeEmptyKeyValue;
// 构造出度表
function getNextMap(_inputData) {
    const inputData = (0, lodash_1.cloneDeep)(_inputData);
    const nextMap = {};
    // 初始化
    for (const i in inputData) {
        const item = inputData[i];
        const id = (0, lodash_1.get)(item, 'id');
        nextMap[id] = [];
    }
    // 构造入度表
    for (const i in inputData) {
        const item = inputData[i];
        const output = (0, lodash_1.get)(item, 'next');
        if (output) {
            const id = (0, lodash_1.get)(item, 'id');
            if (output && output.length > 0) {
                nextMap[id] = output;
            }
        }
        else {
            // 分支节点取branches
            const id = (0, lodash_1.get)(item, 'id');
            const branches = (0, lodash_1.get)(item, 'data.branches');
            for (const i of branches) {
                const { next } = i;
                if (next && next.length > 0) {
                    (0, lodash_1.map)(next, (_id) => {
                        nextMap[id].push(_id);
                    });
                }
            }
        }
    }
    return nextMap;
}
// 构造入度表
function getInMap(_inputData) {
    const inputData = (0, lodash_1.cloneDeep)(_inputData);
    const inMap = {};
    // 初始化
    for (const i in inputData) {
        const item = inputData[i];
        const id = (0, lodash_1.get)(item, 'id');
        inMap[id] = [];
    }
    // 构造入度表
    for (const i in inputData) {
        const item = inputData[i];
        const output = (0, lodash_1.get)(item, 'next');
        if (output) {
            const id = (0, lodash_1.get)(item, 'id');
            if (output && output.length > 0) {
                for (const j of output) {
                    if (!inMap[j])
                        continue;
                    inMap[j].push(id);
                }
            }
        }
        else {
            // 分支节点取branches
            const id = (0, lodash_1.get)(item, 'id');
            const branches = (0, lodash_1.get)(item, 'data.branches');
            for (const i of branches) {
                const { next } = i;
                if (next && next.length > 0) {
                    (0, lodash_1.map)(next, (_id) => {
                        inMap[_id].push(id);
                    });
                }
            }
        }
    }
    return inMap;
}
/**
 * 构建条件表达式
 * @param leftValue 左侧值
 * @param rightValue 右侧值
 * @param operator 操作符（原始操作符，会通过 operatorMap 转换）
 * @param varType 变量类型
 * @returns 条件表达式字符串
 */
function buildConditionExpression(leftValue, rightValue, operator, varType) {
    const varTypeStr = String(varType || '');
    const mappedOperator = constant_1.operatorMap[operator];
    if (mappedOperator === 'NE') {
        return `isEmpty(${leftValue}) != true`;
    }
    else if (mappedOperator === 'IE') {
        return `isEmpty(${leftValue}) == true`;
    }
    else if (mappedOperator === '!in') {
        return `!(${leftValue} in ${rightValue})`;
    }
    else if (mappedOperator === 'in') {
        return `${leftValue} in ${rightValue}`;
    }
    else if (mappedOperator === 'startWith') {
        return `hasPrefix(${leftValue}, ${rightValue})`;
    }
    else if (mappedOperator === 'endWith') {
        return `hasSuffix(${leftValue}, ${rightValue})`;
    }
    else if (mappedOperator === 'contains') {
        if (varTypeStr.startsWith('array')) {
            return `${rightValue} in ${leftValue}`;
        }
        return `${leftValue} contains ${rightValue}`;
    }
    else if (mappedOperator === '!contains') {
        if (varTypeStr.startsWith('array')) {
            return `!(${rightValue} in ${leftValue})`;
        }
        return `!(${leftValue} contains ${rightValue})`;
    }
    return `${leftValue} ${mappedOperator} ${rightValue}`;
}


/***/ },

/***/ 587
(module) {

"use strict";
module.exports = require("js-yaml");

/***/ },

/***/ 551
(module) {

"use strict";
module.exports = require("lodash");

/***/ },

/***/ 203
(__unused_webpack___webpack_module__, __webpack_exports__, __webpack_require__) {

"use strict";
__webpack_require__.r(__webpack_exports__);
/* harmony export */ __webpack_require__.d(__webpack_exports__, {
/* harmony export */   __addDisposableResource: () => (/* binding */ __addDisposableResource),
/* harmony export */   __assign: () => (/* binding */ __assign),
/* harmony export */   __asyncDelegator: () => (/* binding */ __asyncDelegator),
/* harmony export */   __asyncGenerator: () => (/* binding */ __asyncGenerator),
/* harmony export */   __asyncValues: () => (/* binding */ __asyncValues),
/* harmony export */   __await: () => (/* binding */ __await),
/* harmony export */   __awaiter: () => (/* binding */ __awaiter),
/* harmony export */   __classPrivateFieldGet: () => (/* binding */ __classPrivateFieldGet),
/* harmony export */   __classPrivateFieldIn: () => (/* binding */ __classPrivateFieldIn),
/* harmony export */   __classPrivateFieldSet: () => (/* binding */ __classPrivateFieldSet),
/* harmony export */   __createBinding: () => (/* binding */ __createBinding),
/* harmony export */   __decorate: () => (/* binding */ __decorate),
/* harmony export */   __disposeResources: () => (/* binding */ __disposeResources),
/* harmony export */   __esDecorate: () => (/* binding */ __esDecorate),
/* harmony export */   __exportStar: () => (/* binding */ __exportStar),
/* harmony export */   __extends: () => (/* binding */ __extends),
/* harmony export */   __generator: () => (/* binding */ __generator),
/* harmony export */   __importDefault: () => (/* binding */ __importDefault),
/* harmony export */   __importStar: () => (/* binding */ __importStar),
/* harmony export */   __makeTemplateObject: () => (/* binding */ __makeTemplateObject),
/* harmony export */   __metadata: () => (/* binding */ __metadata),
/* harmony export */   __param: () => (/* binding */ __param),
/* harmony export */   __propKey: () => (/* binding */ __propKey),
/* harmony export */   __read: () => (/* binding */ __read),
/* harmony export */   __rest: () => (/* binding */ __rest),
/* harmony export */   __rewriteRelativeImportExtension: () => (/* binding */ __rewriteRelativeImportExtension),
/* harmony export */   __runInitializers: () => (/* binding */ __runInitializers),
/* harmony export */   __setFunctionName: () => (/* binding */ __setFunctionName),
/* harmony export */   __spread: () => (/* binding */ __spread),
/* harmony export */   __spreadArray: () => (/* binding */ __spreadArray),
/* harmony export */   __spreadArrays: () => (/* binding */ __spreadArrays),
/* harmony export */   __values: () => (/* binding */ __values),
/* harmony export */   "default": () => (__WEBPACK_DEFAULT_EXPORT__)
/* harmony export */ });
/******************************************************************************
Copyright (c) Microsoft Corporation.

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
PERFORMANCE OF THIS SOFTWARE.
***************************************************************************** */
/* global Reflect, Promise, SuppressedError, Symbol, Iterator */

var extendStatics = function(d, b) {
  extendStatics = Object.setPrototypeOf ||
      ({ __proto__: [] } instanceof Array && function (d, b) { d.__proto__ = b; }) ||
      function (d, b) { for (var p in b) if (Object.prototype.hasOwnProperty.call(b, p)) d[p] = b[p]; };
  return extendStatics(d, b);
};

function __extends(d, b) {
  if (typeof b !== "function" && b !== null)
      throw new TypeError("Class extends value " + String(b) + " is not a constructor or null");
  extendStatics(d, b);
  function __() { this.constructor = d; }
  d.prototype = b === null ? Object.create(b) : (__.prototype = b.prototype, new __());
}

var __assign = function() {
  __assign = Object.assign || function __assign(t) {
      for (var s, i = 1, n = arguments.length; i < n; i++) {
          s = arguments[i];
          for (var p in s) if (Object.prototype.hasOwnProperty.call(s, p)) t[p] = s[p];
      }
      return t;
  }
  return __assign.apply(this, arguments);
}

function __rest(s, e) {
  var t = {};
  for (var p in s) if (Object.prototype.hasOwnProperty.call(s, p) && e.indexOf(p) < 0)
      t[p] = s[p];
  if (s != null && typeof Object.getOwnPropertySymbols === "function")
      for (var i = 0, p = Object.getOwnPropertySymbols(s); i < p.length; i++) {
          if (e.indexOf(p[i]) < 0 && Object.prototype.propertyIsEnumerable.call(s, p[i]))
              t[p[i]] = s[p[i]];
      }
  return t;
}

function __decorate(decorators, target, key, desc) {
  var c = arguments.length, r = c < 3 ? target : desc === null ? desc = Object.getOwnPropertyDescriptor(target, key) : desc, d;
  if (typeof Reflect === "object" && typeof Reflect.decorate === "function") r = Reflect.decorate(decorators, target, key, desc);
  else for (var i = decorators.length - 1; i >= 0; i--) if (d = decorators[i]) r = (c < 3 ? d(r) : c > 3 ? d(target, key, r) : d(target, key)) || r;
  return c > 3 && r && Object.defineProperty(target, key, r), r;
}

function __param(paramIndex, decorator) {
  return function (target, key) { decorator(target, key, paramIndex); }
}

function __esDecorate(ctor, descriptorIn, decorators, contextIn, initializers, extraInitializers) {
  function accept(f) { if (f !== void 0 && typeof f !== "function") throw new TypeError("Function expected"); return f; }
  var kind = contextIn.kind, key = kind === "getter" ? "get" : kind === "setter" ? "set" : "value";
  var target = !descriptorIn && ctor ? contextIn["static"] ? ctor : ctor.prototype : null;
  var descriptor = descriptorIn || (target ? Object.getOwnPropertyDescriptor(target, contextIn.name) : {});
  var _, done = false;
  for (var i = decorators.length - 1; i >= 0; i--) {
      var context = {};
      for (var p in contextIn) context[p] = p === "access" ? {} : contextIn[p];
      for (var p in contextIn.access) context.access[p] = contextIn.access[p];
      context.addInitializer = function (f) { if (done) throw new TypeError("Cannot add initializers after decoration has completed"); extraInitializers.push(accept(f || null)); };
      var result = (0, decorators[i])(kind === "accessor" ? { get: descriptor.get, set: descriptor.set } : descriptor[key], context);
      if (kind === "accessor") {
          if (result === void 0) continue;
          if (result === null || typeof result !== "object") throw new TypeError("Object expected");
          if (_ = accept(result.get)) descriptor.get = _;
          if (_ = accept(result.set)) descriptor.set = _;
          if (_ = accept(result.init)) initializers.unshift(_);
      }
      else if (_ = accept(result)) {
          if (kind === "field") initializers.unshift(_);
          else descriptor[key] = _;
      }
  }
  if (target) Object.defineProperty(target, contextIn.name, descriptor);
  done = true;
};

function __runInitializers(thisArg, initializers, value) {
  var useValue = arguments.length > 2;
  for (var i = 0; i < initializers.length; i++) {
      value = useValue ? initializers[i].call(thisArg, value) : initializers[i].call(thisArg);
  }
  return useValue ? value : void 0;
};

function __propKey(x) {
  return typeof x === "symbol" ? x : "".concat(x);
};

function __setFunctionName(f, name, prefix) {
  if (typeof name === "symbol") name = name.description ? "[".concat(name.description, "]") : "";
  return Object.defineProperty(f, "name", { configurable: true, value: prefix ? "".concat(prefix, " ", name) : name });
};

function __metadata(metadataKey, metadataValue) {
  if (typeof Reflect === "object" && typeof Reflect.metadata === "function") return Reflect.metadata(metadataKey, metadataValue);
}

function __awaiter(thisArg, _arguments, P, generator) {
  function adopt(value) { return value instanceof P ? value : new P(function (resolve) { resolve(value); }); }
  return new (P || (P = Promise))(function (resolve, reject) {
      function fulfilled(value) { try { step(generator.next(value)); } catch (e) { reject(e); } }
      function rejected(value) { try { step(generator["throw"](value)); } catch (e) { reject(e); } }
      function step(result) { result.done ? resolve(result.value) : adopt(result.value).then(fulfilled, rejected); }
      step((generator = generator.apply(thisArg, _arguments || [])).next());
  });
}

function __generator(thisArg, body) {
  var _ = { label: 0, sent: function() { if (t[0] & 1) throw t[1]; return t[1]; }, trys: [], ops: [] }, f, y, t, g = Object.create((typeof Iterator === "function" ? Iterator : Object).prototype);
  return g.next = verb(0), g["throw"] = verb(1), g["return"] = verb(2), typeof Symbol === "function" && (g[Symbol.iterator] = function() { return this; }), g;
  function verb(n) { return function (v) { return step([n, v]); }; }
  function step(op) {
      if (f) throw new TypeError("Generator is already executing.");
      while (g && (g = 0, op[0] && (_ = 0)), _) try {
          if (f = 1, y && (t = op[0] & 2 ? y["return"] : op[0] ? y["throw"] || ((t = y["return"]) && t.call(y), 0) : y.next) && !(t = t.call(y, op[1])).done) return t;
          if (y = 0, t) op = [op[0] & 2, t.value];
          switch (op[0]) {
              case 0: case 1: t = op; break;
              case 4: _.label++; return { value: op[1], done: false };
              case 5: _.label++; y = op[1]; op = [0]; continue;
              case 7: op = _.ops.pop(); _.trys.pop(); continue;
              default:
                  if (!(t = _.trys, t = t.length > 0 && t[t.length - 1]) && (op[0] === 6 || op[0] === 2)) { _ = 0; continue; }
                  if (op[0] === 3 && (!t || (op[1] > t[0] && op[1] < t[3]))) { _.label = op[1]; break; }
                  if (op[0] === 6 && _.label < t[1]) { _.label = t[1]; t = op; break; }
                  if (t && _.label < t[2]) { _.label = t[2]; _.ops.push(op); break; }
                  if (t[2]) _.ops.pop();
                  _.trys.pop(); continue;
          }
          op = body.call(thisArg, _);
      } catch (e) { op = [6, e]; y = 0; } finally { f = t = 0; }
      if (op[0] & 5) throw op[1]; return { value: op[0] ? op[1] : void 0, done: true };
  }
}

var __createBinding = Object.create ? (function(o, m, k, k2) {
  if (k2 === undefined) k2 = k;
  var desc = Object.getOwnPropertyDescriptor(m, k);
  if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
  }
  Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
  if (k2 === undefined) k2 = k;
  o[k2] = m[k];
});

function __exportStar(m, o) {
  for (var p in m) if (p !== "default" && !Object.prototype.hasOwnProperty.call(o, p)) __createBinding(o, m, p);
}

function __values(o) {
  var s = typeof Symbol === "function" && Symbol.iterator, m = s && o[s], i = 0;
  if (m) return m.call(o);
  if (o && typeof o.length === "number") return {
      next: function () {
          if (o && i >= o.length) o = void 0;
          return { value: o && o[i++], done: !o };
      }
  };
  throw new TypeError(s ? "Object is not iterable." : "Symbol.iterator is not defined.");
}

function __read(o, n) {
  var m = typeof Symbol === "function" && o[Symbol.iterator];
  if (!m) return o;
  var i = m.call(o), r, ar = [], e;
  try {
      while ((n === void 0 || n-- > 0) && !(r = i.next()).done) ar.push(r.value);
  }
  catch (error) { e = { error: error }; }
  finally {
      try {
          if (r && !r.done && (m = i["return"])) m.call(i);
      }
      finally { if (e) throw e.error; }
  }
  return ar;
}

/** @deprecated */
function __spread() {
  for (var ar = [], i = 0; i < arguments.length; i++)
      ar = ar.concat(__read(arguments[i]));
  return ar;
}

/** @deprecated */
function __spreadArrays() {
  for (var s = 0, i = 0, il = arguments.length; i < il; i++) s += arguments[i].length;
  for (var r = Array(s), k = 0, i = 0; i < il; i++)
      for (var a = arguments[i], j = 0, jl = a.length; j < jl; j++, k++)
          r[k] = a[j];
  return r;
}

function __spreadArray(to, from, pack) {
  if (pack || arguments.length === 2) for (var i = 0, l = from.length, ar; i < l; i++) {
      if (ar || !(i in from)) {
          if (!ar) ar = Array.prototype.slice.call(from, 0, i);
          ar[i] = from[i];
      }
  }
  return to.concat(ar || Array.prototype.slice.call(from));
}

function __await(v) {
  return this instanceof __await ? (this.v = v, this) : new __await(v);
}

function __asyncGenerator(thisArg, _arguments, generator) {
  if (!Symbol.asyncIterator) throw new TypeError("Symbol.asyncIterator is not defined.");
  var g = generator.apply(thisArg, _arguments || []), i, q = [];
  return i = Object.create((typeof AsyncIterator === "function" ? AsyncIterator : Object).prototype), verb("next"), verb("throw"), verb("return", awaitReturn), i[Symbol.asyncIterator] = function () { return this; }, i;
  function awaitReturn(f) { return function (v) { return Promise.resolve(v).then(f, reject); }; }
  function verb(n, f) { if (g[n]) { i[n] = function (v) { return new Promise(function (a, b) { q.push([n, v, a, b]) > 1 || resume(n, v); }); }; if (f) i[n] = f(i[n]); } }
  function resume(n, v) { try { step(g[n](v)); } catch (e) { settle(q[0][3], e); } }
  function step(r) { r.value instanceof __await ? Promise.resolve(r.value.v).then(fulfill, reject) : settle(q[0][2], r); }
  function fulfill(value) { resume("next", value); }
  function reject(value) { resume("throw", value); }
  function settle(f, v) { if (f(v), q.shift(), q.length) resume(q[0][0], q[0][1]); }
}

function __asyncDelegator(o) {
  var i, p;
  return i = {}, verb("next"), verb("throw", function (e) { throw e; }), verb("return"), i[Symbol.iterator] = function () { return this; }, i;
  function verb(n, f) { i[n] = o[n] ? function (v) { return (p = !p) ? { value: __await(o[n](v)), done: false } : f ? f(v) : v; } : f; }
}

function __asyncValues(o) {
  if (!Symbol.asyncIterator) throw new TypeError("Symbol.asyncIterator is not defined.");
  var m = o[Symbol.asyncIterator], i;
  return m ? m.call(o) : (o = typeof __values === "function" ? __values(o) : o[Symbol.iterator](), i = {}, verb("next"), verb("throw"), verb("return"), i[Symbol.asyncIterator] = function () { return this; }, i);
  function verb(n) { i[n] = o[n] && function (v) { return new Promise(function (resolve, reject) { v = o[n](v), settle(resolve, reject, v.done, v.value); }); }; }
  function settle(resolve, reject, d, v) { Promise.resolve(v).then(function(v) { resolve({ value: v, done: d }); }, reject); }
}

function __makeTemplateObject(cooked, raw) {
  if (Object.defineProperty) { Object.defineProperty(cooked, "raw", { value: raw }); } else { cooked.raw = raw; }
  return cooked;
};

var __setModuleDefault = Object.create ? (function(o, v) {
  Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
  o["default"] = v;
};

var ownKeys = function(o) {
  ownKeys = Object.getOwnPropertyNames || function (o) {
    var ar = [];
    for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
    return ar;
  };
  return ownKeys(o);
};

function __importStar(mod) {
  if (mod && mod.__esModule) return mod;
  var result = {};
  if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
  __setModuleDefault(result, mod);
  return result;
}

function __importDefault(mod) {
  return (mod && mod.__esModule) ? mod : { default: mod };
}

function __classPrivateFieldGet(receiver, state, kind, f) {
  if (kind === "a" && !f) throw new TypeError("Private accessor was defined without a getter");
  if (typeof state === "function" ? receiver !== state || !f : !state.has(receiver)) throw new TypeError("Cannot read private member from an object whose class did not declare it");
  return kind === "m" ? f : kind === "a" ? f.call(receiver) : f ? f.value : state.get(receiver);
}

function __classPrivateFieldSet(receiver, state, value, kind, f) {
  if (kind === "m") throw new TypeError("Private method is not writable");
  if (kind === "a" && !f) throw new TypeError("Private accessor was defined without a setter");
  if (typeof state === "function" ? receiver !== state || !f : !state.has(receiver)) throw new TypeError("Cannot write private member to an object whose class did not declare it");
  return (kind === "a" ? f.call(receiver, value) : f ? f.value = value : state.set(receiver, value)), value;
}

function __classPrivateFieldIn(state, receiver) {
  if (receiver === null || (typeof receiver !== "object" && typeof receiver !== "function")) throw new TypeError("Cannot use 'in' operator on non-object");
  return typeof state === "function" ? receiver === state : state.has(receiver);
}

function __addDisposableResource(env, value, async) {
  if (value !== null && value !== void 0) {
    if (typeof value !== "object" && typeof value !== "function") throw new TypeError("Object expected.");
    var dispose, inner;
    if (async) {
      if (!Symbol.asyncDispose) throw new TypeError("Symbol.asyncDispose is not defined.");
      dispose = value[Symbol.asyncDispose];
    }
    if (dispose === void 0) {
      if (!Symbol.dispose) throw new TypeError("Symbol.dispose is not defined.");
      dispose = value[Symbol.dispose];
      if (async) inner = dispose;
    }
    if (typeof dispose !== "function") throw new TypeError("Object not disposable.");
    if (inner) dispose = function() { try { inner.call(this); } catch (e) { return Promise.reject(e); } };
    env.stack.push({ value: value, dispose: dispose, async: async });
  }
  else if (async) {
    env.stack.push({ async: true });
  }
  return value;
}

var _SuppressedError = typeof SuppressedError === "function" ? SuppressedError : function (error, suppressed, message) {
  var e = new Error(message);
  return e.name = "SuppressedError", e.error = error, e.suppressed = suppressed, e;
};

function __disposeResources(env) {
  function fail(e) {
    env.error = env.hasError ? new _SuppressedError(e, env.error, "An error was suppressed during disposal.") : e;
    env.hasError = true;
  }
  var r, s = 0;
  function next() {
    while (r = env.stack.pop()) {
      try {
        if (!r.async && s === 1) return s = 0, env.stack.push(r), Promise.resolve().then(next);
        if (r.dispose) {
          var result = r.dispose.call(r.value);
          if (r.async) return s |= 2, Promise.resolve(result).then(next, function(e) { fail(e); return next(); });
        }
        else s |= 1;
      }
      catch (e) {
        fail(e);
      }
    }
    if (s === 1) return env.hasError ? Promise.reject(env.error) : Promise.resolve();
    if (env.hasError) throw env.error;
  }
  return next();
}

function __rewriteRelativeImportExtension(path, preserveJsx) {
  if (typeof path === "string" && /^\.\.?\//.test(path)) {
      return path.replace(/\.(tsx)$|((?:\.d)?)((?:\.[^./]+?)?)\.([cm]?)ts$/i, function (m, tsx, d, ext, cm) {
          return tsx ? preserveJsx ? ".jsx" : ".js" : d && (!ext || !cm) ? m : (d + ext + "." + cm.toLowerCase() + "js");
      });
  }
  return path;
}

/* harmony default export */ const __WEBPACK_DEFAULT_EXPORT__ = ({
  __extends,
  __assign,
  __rest,
  __decorate,
  __param,
  __esDecorate,
  __runInitializers,
  __propKey,
  __setFunctionName,
  __metadata,
  __awaiter,
  __generator,
  __createBinding,
  __exportStar,
  __values,
  __read,
  __spread,
  __spreadArrays,
  __spreadArray,
  __await,
  __asyncGenerator,
  __asyncDelegator,
  __asyncValues,
  __makeTemplateObject,
  __importStar,
  __importDefault,
  __classPrivateFieldGet,
  __classPrivateFieldSet,
  __classPrivateFieldIn,
  __addDisposableResource,
  __disposeResources,
  __rewriteRelativeImportExtension,
});


/***/ }

/******/ 	});
/************************************************************************/
/******/ 	// The module cache
/******/ 	var __webpack_module_cache__ = {};
/******/ 	
/******/ 	// The require function
/******/ 	function __webpack_require__(moduleId) {
/******/ 		// Check if module is in cache
/******/ 		var cachedModule = __webpack_module_cache__[moduleId];
/******/ 		if (cachedModule !== undefined) {
/******/ 			return cachedModule.exports;
/******/ 		}
/******/ 		// Create a new module (and put it into the cache)
/******/ 		var module = __webpack_module_cache__[moduleId] = {
/******/ 			// no module.id needed
/******/ 			// no module.loaded needed
/******/ 			exports: {}
/******/ 		};
/******/ 	
/******/ 		// Execute the module function
/******/ 		__webpack_modules__[moduleId](module, module.exports, __webpack_require__);
/******/ 	
/******/ 		// Return the exports of the module
/******/ 		return module.exports;
/******/ 	}
/******/ 	
/************************************************************************/
/******/ 	/* webpack/runtime/define property getters */
/******/ 	(() => {
/******/ 		// define getter functions for harmony exports
/******/ 		__webpack_require__.d = (exports, definition) => {
/******/ 			for(var key in definition) {
/******/ 				if(__webpack_require__.o(definition, key) && !__webpack_require__.o(exports, key)) {
/******/ 					Object.defineProperty(exports, key, { enumerable: true, get: definition[key] });
/******/ 				}
/******/ 			}
/******/ 		};
/******/ 	})();
/******/ 	
/******/ 	/* webpack/runtime/hasOwnProperty shorthand */
/******/ 	(() => {
/******/ 		__webpack_require__.o = (obj, prop) => (Object.prototype.hasOwnProperty.call(obj, prop))
/******/ 	})();
/******/ 	
/******/ 	/* webpack/runtime/make namespace object */
/******/ 	(() => {
/******/ 		// define __esModule on exports
/******/ 		__webpack_require__.r = (exports) => {
/******/ 			if(typeof Symbol !== 'undefined' && Symbol.toStringTag) {
/******/ 				Object.defineProperty(exports, Symbol.toStringTag, { value: 'Module' });
/******/ 			}
/******/ 			Object.defineProperty(exports, '__esModule', { value: true });
/******/ 		};
/******/ 	})();
/******/ 	
/************************************************************************/
var __webpack_exports__ = {};
// This entry needs to be wrapped in an IIFE because it needs to be in strict mode.
(() => {
"use strict";
var exports = __webpack_exports__;

Object.defineProperty(exports, "__esModule", ({ value: true }));
const tslib_1 = __webpack_require__(203);
const lodash_1 = __webpack_require__(551);
const util_1 = __webpack_require__(608);
const util_2 = __webpack_require__(608);
const constant_1 = __webpack_require__(692);
const js_yaml_1 = tslib_1.__importDefault(__webpack_require__(587));
const utils_1 = __webpack_require__(337);
const helper_1 = __webpack_require__(522);
const common_1 = tslib_1.__importDefault(__webpack_require__(554));
const common_2 = __webpack_require__(349);
const types_1 = __webpack_require__(171);
const document_extractor_1 = __webpack_require__(648);
const variable_aggregator_1 = __webpack_require__(228);
const list_operator_1 = __webpack_require__(179);
const loop_1 = __webpack_require__(186);
const workflow_1 = __webpack_require__(279);
const isEmptyValue = (obj) => {
    if (obj === null ||
        obj === undefined ||
        (Array.isArray(obj) && obj.length === 0) ||
        (typeof obj === 'object' && Object.keys(obj).length === 0)) {
        return true;
    }
    return false;
};
class CloudFlowConverter {
    constructor(edges, nodes, conversationVariables, environmentVariables, debug) {
        this.cloudFlowSteps = [];
        this.choiceMap = {};
        this.errList = [];
        this.cloudFlowYaml = {};
        this.conversationVariables = [];
        this.environmentVariables = [];
        // 使用时：MAP节点内外获取key方式不一样
        this.getGlobalKey = (param, nodes, id) => {
            const node = nodes.find((i) => i.id === id);
            // 向上查找第一个 MAP_NODE 类型的父节点
            const parentNode = this.findMapNodeParent(node?.id, nodes);
            const parentId = parentNode?.id;
            const paramNode = nodes.find((i) => i.id === param.slice(3, -3).split('.')[0]);
            // 向上查找参数节点的第一个 MAP_NODE 类型的父节点
            const paramParentNode = this.findMapNodeParent(paramNode?.id, nodes);
            const paramParentId = paramParentNode?.id;
            const key = `${param.slice(3, -3).split('.')[0]}.${param.slice(3, -3).split('.')[1]}`;
            if (parentId && parentNode) {
                const currentNodeDirectParent = nodes.find((i) => i.id === node?.parentId);
                const isInParallel = currentNodeDirectParent?.data.type === constant_1.NODE_TYPE.PARALLEL_NODE;
                if (isInParallel && paramParentId) {
                    return `format("${paramParentId}_{}_${key}", $Global["map_${paramParentId}_index"])`;
                }
                else if (paramParentId === parentId) {
                    return `format("${parentId}_{}_${key}", $Context.Scope.MapIterationIndex)`;
                }
                else {
                    return `"${key}"`;
                }
            }
            return `"${key}"`;
        };
        this.getFormatSimpleAnswerVariableExpr = (param, paramArray, nodes, id) => {
            const content_key = ['$'].concat(paramArray.slice(2)).join('.');
            return content_key.length > 1
                ? `formatSimpleAnswerVariable(${this.getGlobalKey(param, nodes, id)}, "${content_key}")`
                : `formatSimpleAnswerVariable(${this.getGlobalKey(param, nodes, id)})`;
        };
        this.getRightValue = (value, varType, nodes, id, debug) => {
            if ((0, util_1.isParam)(value)) {
                return this.transformTemplateString(value, nodes, id, debug);
            }
            else {
                if (varType === types_1.VarType.string) {
                    // 转义 value 中的双引号，避免 JSON 格式错误
                    const escapedValue = value.replace(/"/g, '\\"');
                    return `"${escapedValue}"`;
                }
                if (varType === types_1.VarType.arrayString) {
                    if ((0, helper_1.isJSON)(value)) {
                        return value;
                    }
                    else {
                        // 转义 value 中的双引号
                        const escapedValue = value.replace(/"/g, '\\"');
                        return `"${escapedValue}"`;
                    }
                }
                return value;
            }
        };
        this.createBranchNode = (node) => {
            const { data, id } = node;
            const { cases } = data;
            const defaultEdge = this.edges
                .filter((edge) => edge.source === id)
                .find((edge) => edge.sourceHandle === 'false') || {};
            const defaultNode = this.nodes.find((n) => n.id === defaultEdge.target) || {};
            const _node = {
                Type: 'Choice',
                Name: data?.title,
                Annotations: {
                    id: id,
                    title: data?.title,
                },
                Branches: [],
                Default: defaultNode?.data?.title || '',
            };
            for (const i in cases) {
                const { logical_operator, conditions, case_id } = cases[i];
                const conditionsArray = (0, lodash_1.map)(conditions, (_condition) => {
                    const { variable_selector, value, comparison_operator: operator, varType: storedVarType } = _condition;
                    // 动态获取变量类型，特别是对于 LLM 结构化输出的子字段
                    // 如果动态获取失败，回退到存储的 varType
                    const dynamicVarType = this.getIteratorSelectorType(variable_selector, this.nodes);
                    const varType = dynamicVarType || storedVarType;
                    const leftValue = this.transformTemplateString(`{{#${variable_selector.join('.')}#}}`, this.nodes, id, this.debug);
                    let rightValue = this.getRightValue(value, varType, this.nodes, id, this.debug);
                    return (0, util_1.buildConditionExpression)(leftValue, rightValue, operator, varType);
                });
                const conditionString = conditionsArray.join(' ' + constant_1.logicMap[logical_operator] + ' ');
                const nextEdge = this.edges
                    .filter((edge) => edge.source === id)
                    .find((edge) => edge.sourceHandle === case_id) || {};
                const nextNode = this.nodes.find((node) => node.id === nextEdge.target);
                const branch = {
                    Condition: conditionString,
                    Next: nextNode?.data.title || '',
                };
                _node.Branches.push(branch);
            }
            return [_node];
        };
        this.getCatchConfig = (node) => {
            const { data, id } = node;
            if (data && data.error_strategy === 'fail-branch') {
                const defaultEdge = this.edges
                    .filter((edge) => edge.source === id)
                    .find((edge) => edge.sourceHandle === 'fail-branch') || {};
                const nodeName = (0, util_1.getNodeName)(defaultEdge.target, this.nodes);
                const config = [
                    {
                        Errors: ['FnF.ALL'],
                        Description: `${id} Catch Config`,
                        Next: nodeName || '',
                    },
                ];
                return config;
            }
            if (data && data.error_strategy === 'default-value') {
                // 将 default_value 数组转换为对象格式，key 加上 id 前缀
                // 使用 parseObjectContent 处理复杂数据类型
                const globalConstructor = {};
                if (data.default_value && (0, lodash_1.isArray)(data.default_value)) {
                    (0, lodash_1.forEach)(data.default_value, (item) => {
                        if (item.key) {
                            const complexTypes = ['array[number]', 'array[string]', 'array[boolean]', 'array[object]', 'object'];
                            if (complexTypes.includes(item.type)) {
                                const { value } = (0, util_1.parseObjectContent)(item.value, this, this.nodes, id);
                                globalConstructor[`${id}.${item.key}`] = value;
                            }
                            else {
                                globalConstructor[`${id}.${item.key}`] = item.value;
                            }
                        }
                    });
                }
                const config = [
                    {
                        Errors: ['FnF.ALL'],
                        Description: `${id} Catch Config`,
                        GlobalConstructor: globalConstructor,
                        Next: this.outMap[id] ? (0, util_1.getNodeName)(this.outMap[id][0], this.nodes) : undefined,
                    },
                ];
                return config;
            }
            return undefined;
        };
        this.getModelUrl = (url) => {
            // 只针对存量不兼容workflow做url处理
            if (!common_1.default.getWorkflowLLMNeedHandleURL()) {
                return url;
            }
            // 如果url以/v3或/v3/结尾，且host以volces.com结尾，则不处理
            if (url?.endsWith('/v3') || url?.endsWith('/v3/')) {
                try {
                    const urlObj = new URL(url);
                    if (urlObj.hostname.endsWith('volces.com')) {
                        return url;
                    }
                }
                catch (e) {
                    // 如果URL解析失败，继续后续逻辑
                }
            }
            if (url?.endsWith('/v1') || url?.endsWith('/v1/')) {
                return url;
            }
            else {
                return `${url}/v1`;
            }
        };
        this.getHttpNode = (data, id, constructor, nodes) => {
            let body = {};
            const headers = {};
            const query = {};
            (0, lodash_1.forEach)(data?.headers.split('\n'), (v) => {
                const [key, value] = v.split(':');
                headers[key] = value;
            });
            (0, lodash_1.forEach)(data?.params.split('\n'), (v) => {
                const [key, value] = v.split(':');
                query[key] = value;
            });
            if (data.body.type !== 'json' && data.body.type !== 'raw-text') {
                (0, lodash_1.forEach)(data?.body?.data, (v) => (body[v.key] = v.value));
            }
            else {
                body = data?.body?.data[0]?.value || '';
            }
            const authorizationConfig = data?.authorization;
            if (authorizationConfig && authorizationConfig.type !== 'no-auth') {
                if (authorizationConfig.config.type === 'bearer') {
                    headers['Authorization'] = `Bearer ${authorizationConfig.config.api_key}`;
                }
                else if (authorizationConfig.config.type === 'basic') {
                    headers['Authorization'] = `Basic ${Buffer.from(authorizationConfig.config.api_key).toString('base64')}`;
                }
                else if (authorizationConfig.config.type === 'custom') {
                    headers[authorizationConfig.config.header] = authorizationConfig.config.api_key;
                }
            }
            if (typeof body === 'string') {
                body = body.replace(/[\u00a0\u3000\u2000-\u200b\u2028\u2029\ufeff]/g, ' ');
            }
            const params = {
                headers: headers,
                body: this.transformTemplateString(body, nodes, id, this.debug),
                query: query,
                method: (data?.method).toUpperCase(),
                timeout: data?.timeout?.connect,
                url: data?.url,
                ...(data?.vpc_endpoint ? { vpcAccessEndpoint: data.vpc_endpoint } : {}),
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'HTTP:Request',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.isModelSupportStreaming = (model, provider, features) => {
            if (provider.startsWith('Tongyi')) {
                return true;
            }
            if (model.startsWith('qwen3-') ||
                model.startsWith('qwq-') ||
                model.startsWith('qvq-') ||
                model.startsWith('qwen-plus-') ||
                model.startsWith('qwen-turbo-')) {
                return true;
            }
            if (features?.includes('agent-thought')) {
                return true;
            }
            // 如果有answer节点，为true
            // TODO: 如果Answer节点引用了变量，则返回true
            if (this.isAnswerNodeExist()) {
                return true;
            }
            return false;
        };
        this.isAnswerNodeExist = () => {
            return this.nodes.some((node) => node.data.type === constant_1.NODE_TYPE.ANSWER);
        };
        this.isModelSupportExtraArgs = (provider) => {
            return provider.startsWith('OpenAICompatible');
        };
        this.getLLMNode = (data, id, constructor, nodes) => {
            const is_model_with_thinking = !!data?.model?.name && common_2.MODELS_WITH_THINKING.includes(data.model.name);
            const structured_output_enable = (data?.structured_output_enabled &&
                !data?.model?.features?.includes('not-support-structured-output')) ||
                false;
            const structured_output_schema = data?.structured_output?.schema || null;
            const structured_output_format = data?.model?.features?.includes('json-schema')
                ? 'json_schema'
                : data?.model?.features?.includes('json-object')
                    ? 'json_object'
                    : 'text';
            let responseFormat = undefined;
            if (structured_output_enable) {
                responseFormat = {
                    type: structured_output_format,
                    json_schema: {
                        name: 'llm_response',
                        strict: true,
                        schema: structured_output_schema,
                    },
                };
            }
            const params = {
                model: (data?.model?.mode || data?.model?.name || 'qwen-turbo')?.trim(),
                // capModelProvider: data?.model?.provider || 'qwen',
                baseUrl: this.getModelUrl(data?.model?.url) || '',
                apiKey: data?.model?.api_key || '',
                ...(data?.model?.agentrun_credential_name ? { agentRunCredentialName: data.model.agentrun_credential_name } : {}),
                stream: this.isModelSupportStreaming((data?.model?.mode || data?.model?.name || 'qwen-turbo')?.trim(), data?.model?.provider, data?.model?.features)
                    ? true
                    : undefined,
                includeUsage: this.isModelSupportStreaming((data?.model?.mode || data?.model?.name || 'qwen-turbo')?.trim(), data?.model?.provider, data?.model?.features)
                    ? true
                    : undefined,
                completionParams: {
                    presencePenalty: data?.model?.completion_params?.presencePenalty || undefined,
                    frequencyPenalty: data?.model?.completion_params?.frequencyPenalty || undefined,
                    maxCompletionTokens: data?.model?.completion_params?.maxCompletionTokens || undefined,
                    temperature: data?.model?.completion_params?.temperature || undefined,
                    stop: data?.model?.completion_params?.stop || undefined,
                    seed: data.model?.completion_params?.seed || undefined,
                    topP: data.model?.completion_params?.top_p || undefined,
                    enableThinking: (0, util_1.getLLMEnableThinking)(data.model),
                    responseFormat: responseFormat,
                    extraArgs: this.isModelSupportExtraArgs(data?.model?.provider)
                        ? (0, lodash_1.isEmpty)(data.model?.completion_params?.extraArgs) ? undefined : data.model?.completion_params?.extraArgs
                        : undefined,
                    extraHeaders: this.isModelSupportExtraArgs(data?.model?.provider)
                        ? (0, lodash_1.isEmpty)(data.model?.completion_params?.extraHeaders) ? undefined : data.model?.completion_params?.extraHeaders
                        : undefined,
                    enableReasoningContent: is_model_with_thinking ? data?.enableReasoningContent : undefined,
                    separateReasonContent: is_model_with_thinking ? data?.separateReasonContent : undefined,
                },
                ...((this.getProtocolProvider(data?.model?.model_set_provider, data?.model?.provider, data?.model?.protocol_provider) || (data?.model?.vpc_enabled && data?.model?.vpc_endpoint)) ? {
                    modelAnnotations: {
                        ...(this.getProtocolProvider(data?.model?.model_set_provider, data?.model?.provider, data?.model?.protocol_provider) ? {
                            serviceProvider: this.getProtocolProvider(data?.model?.model_set_provider, data?.model?.provider, data?.model?.protocol_provider),
                        } : {}),
                        ...(data?.model?.vpc_enabled && data?.model?.vpc_endpoint ? {
                            vpcAccessEndpoint: data?.model?.vpc_endpoint,
                        } : {}),
                    },
                } : {}),
                vision: (0, util_1.processVisionInput)(data?.vision, nodes),
                // 添加对memory的支持，但不包含role_prefix
                memory: data?.memory ? {
                    window: data.memory.window,
                    queryPromptTemplate: data.memory.query_prompt_template
                } : undefined,
                messages: [],
            };
            if (data?.prompt_template) {
                for (const i of data?.prompt_template) {
                    params.messages.push({
                        role: i.role,
                        content: i.text,
                    });
                }
            }
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'OpenAI:ChatCompletions',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug, false, true, true),
                    ...constructor,
                },
            ];
        };
        this.getClassifierNode = (data, id, constructor, nodes) => {
            const { classes, instruction, model, query_variable_selector } = data;
            const _classes = [];
            for (const i in classes) {
                const { id: classId, name } = classes[i];
                const nextEdge = this.edges
                    .filter((edge) => edge.source === id)
                    .find((edge) => edge.sourceHandle === classId) || {};
                const nextNode = nodes.find((node) => node.id === nextEdge.target);
                _classes.push({
                    name: name,
                    next: nextNode?.data?.title || '',
                });
            }
            const params = {
                model: {
                    name: (model?.mode || model?.name || 'qwen-turbo')?.trim(),
                    // capModelProvider: data?.model?.provider || 'qwen',
                    baseUrl: this.getModelUrl(model?.url) || '',
                    apiKey: model?.api_key || '',
                    ...(model?.agentrun_credential_name ? { agentRunCredentialName: model.agentrun_credential_name } : {}),
                    completionParams: {
                        presencePenalty: model?.completion_params?.presencePenalty || undefined,
                        frequencyPenalty: model?.completion_params?.frequencyPenalty || undefined,
                        maxCompletionTokens: model?.completion_params?.maxCompletionTokens || undefined,
                        temperature: model?.completion_params?.temperature || undefined,
                        seed: model?.completion_params?.seed || undefined,
                        topP: model?.completion_params?.top_p || undefined,
                        stop: model?.completion_params?.stop || undefined,
                        responseFormat: model?.completion_params?.responseFormat
                            ? {
                                type: model?.completion_params?.responseFormat,
                            }
                            : undefined,
                        // enableThinking: model?.completion_params?.enable_thinking || undefined,
                        stream: this.isModelSupportStreaming((model?.mode || model?.name).trim(), model?.provider, model?.features)
                            ? true
                            : undefined,
                    },
                    ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                        annotations: {
                            serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                        },
                    } : {}),
                },
                text: `{{#${query_variable_selector.join('.')}#}}`,
                ...this.transformTemplateString({
                    instructions: instruction,
                }, nodes, id, this.debug, true, true, true),
                classes: _classes,
                vision: (0, util_1.processVisionInput)(data?.vision, nodes),
                ...((this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) || (model?.vpc_enabled && model?.vpc_endpoint)) ? {
                    modelAnnotations: {
                        ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                            serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                        } : {}),
                        ...(model?.vpc_enabled && model?.vpc_endpoint ? {
                            vpcAccessEndpoint: model?.vpc_endpoint,
                        } : {}),
                    },
                } : {}),
            };
            return [
                {
                    Type: 'Task',
                    Name: id,
                    Action: 'Extensions:QuestionClassifier',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getCodeNode = (data, id, constructor, nodes) => {
            const codeLangMap = {
                python3: 'python3',
                javascript: 'nodejs',
            };
            const outputs = data?.outputs;
            const _outputs = [];
            for (const i in outputs) {
                _outputs.push({
                    name: i,
                    value: outputs[i].type,
                });
            }
            const variables = data?.variables;
            const _variables = [];
            for (const i in variables) {
                _variables.push({
                    name: variables[i].variable,
                    value: `{{#${variables[i].value_selector.join('.')}#}}`,
                });
            }
            const params = {
                code: data?.code,
                variables: _variables,
                outputs: _outputs,
                codeLanguage: codeLangMap[data?.code_language],
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'Extensions:CodeExecutor',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getTemplateTransformNode = (data, id, constructor, nodes) => {
            const variables = data?.variables?.map((variable) => ({
                name: variable.variable,
                value: `{{#${variable.value_selector.join('.')}#}}`,
            }));
            const params = {
                template: data?.template,
                variables: variables,
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'Extensions:TemplateTransform',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getFcNode = (data, id, constructor, nodes) => {
            if (data) {
                const { body, resourceArn, invocationType } = data || {};
                let payload = body;
                if (typeof body !== 'string') {
                    if (body?.type === 'json') {
                        payload = (0, utils_1.safeJsonParse)(body.data?.[0]?.value || '{}', body.data?.[0]?.value);
                    }
                    else if (body?.type === 'yaml') {
                        try {
                            payload = js_yaml_1.default.load(body.data?.[0]?.value || '');
                        }
                        catch (e) {
                            payload = body.data?.[0]?.value;
                        }
                    }
                }
                const params = {
                    invocationType: constant_1.INVOKE_TYPE_MAP[invocationType],
                    resourceArn,
                    body: payload,
                };
                return [
                    {
                        Name: id,
                        Type: 'Task',
                        Action: 'FC:InvokeFunction',
                        TaskMode: 'RequestComplete',
                        Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                        ...constructor,
                    },
                ];
            }
        };
        /**
         * 递归获取结构化输出中嵌套字段的类型
         * @param properties 当前层级的 properties 对象
         * @param fieldPath 剩余的字段路径
         * @returns 字段类型，如果无法确定返回 null
         */
        this.getStructuredOutputFieldType = (properties, fieldPath) => {
            if (!properties || fieldPath.length === 0) {
                return null;
            }
            const currentField = fieldPath[0];
            const field = properties[currentField];
            if (!field) {
                return null;
            }
            // 如果是最后一个字段，返回其类型
            if (fieldPath.length === 1) {
                // 将结构化输出的 Type 转换为 VarType
                const typeMap = {
                    'string': types_1.VarType.string,
                    'number': types_1.VarType.number,
                    'boolean': types_1.VarType.boolean,
                    'object': types_1.VarType.object,
                    'array': types_1.VarType.array,
                    'array[string]': types_1.VarType.arrayString,
                    'array[number]': types_1.VarType.arrayNumber,
                    'array[object]': types_1.VarType.arrayObject,
                    'array[boolean]': types_1.VarType.arrayBoolean,
                };
                return typeMap[field.type] || null;
            }
            // 如果还有更多路径，继续递归
            if (field.type === 'object' && field.properties) {
                return this.getStructuredOutputFieldType(field.properties, fieldPath.slice(1));
            }
            // 如果是数组类型，检查 items 中的 properties
            if (field.type === 'array' && field.items?.properties) {
                return this.getStructuredOutputFieldType(field.items.properties, fieldPath.slice(1));
            }
            return null;
        };
        /**
         * 获取迭代节点输入变量的类型
         * @param iteratorSelector 迭代器选择器 [nodeId, variableName]
         * @param nodes 所有节点列表
         * @returns 变量类型，如果无法确定返回 null
         */
        this.getIteratorSelectorType = (iteratorSelector, nodes) => {
            if (!iteratorSelector || iteratorSelector.length < 2) {
                return null;
            }
            const sourceNodeId = iteratorSelector[0];
            const variableName = iteratorSelector[1];
            // 会话变量：从 conversationVariables 取 value_type（ChatVarType 与 VarType 数组值一致）
            if (sourceNodeId === 'conversation') {
                const convVar = this.conversationVariables.find((v) => v.name === variableName);
                if (convVar?.value_type != null) {
                    const t = convVar.value_type;
                    if ([types_1.VarType.arrayString, types_1.VarType.arrayNumber, types_1.VarType.arrayBoolean, types_1.VarType.arrayObject, types_1.VarType.array, types_1.VarType.arrayFile].includes(t)) {
                        return t;
                    }
                    if (t === 'array[string]' || t === 'array[number]' || t === 'array[boolean]' || t === 'array[object]' || t === 'array[file]') {
                        return t;
                    }
                }
                return null;
            }
            // 环境变量：从 environmentVariables 取 value_type（一般为 string/number/secret，非数组则返回 null）
            if (sourceNodeId === 'env') {
                const envVar = this.environmentVariables.find((v) => v.name === variableName);
                if (envVar?.value_type === 'string')
                    return types_1.VarType.string;
                if (envVar?.value_type === 'number')
                    return types_1.VarType.number;
                if (envVar?.value_type === 'secret')
                    return types_1.VarType.string;
                return null;
            }
            const sourceNode = nodes.find((n) => n.id === sourceNodeId);
            if (!sourceNode) {
                return null;
            }
            // 如果是开始节点，从 variables 获取类型
            // 注意：START_NODE 使用 InputVarType，需要将其转换为 VarType
            if (sourceNode.data.type === constant_1.NODE_TYPE.START_NODE) {
                const variable = sourceNode.data.variables?.find((v) => v.variable === variableName);
                if (!variable?.type) {
                    return null;
                }
                // InputVarType 到 VarType 的转换
                // 对于数组类型（json），根据具体值无法确定具体的数组元素类型
                // 返回 null 表示无法确定，不进行转换
                const type = variable.type;
                if (type === types_1.VarType.arrayString || type === types_1.VarType.arrayNumber ||
                    type === types_1.VarType.arrayBoolean || type === types_1.VarType.arrayObject ||
                    type === types_1.VarType.arrayFile || type === types_1.VarType.array) {
                    return variable.arrayType;
                }
                if (type === types_1.InputVarType.jsonArray) {
                    return;
                }
                if (type === types_1.InputVarType.multiFiles) {
                    return types_1.VarType.arrayFile;
                }
                return null;
            }
            // Code 节点：直接从 node.data.outputs 获取类型
            if (sourceNode.data.type === constant_1.NODE_TYPE.CODE_NODE) {
                const outputs = sourceNode.data.outputs;
                if (outputs && outputs[variableName]) {
                    return outputs[variableName].type;
                }
                return null;
            }
            // 参数提取节点：直接从 node.data.parameters 获取类型
            if (sourceNode.data.type === constant_1.NODE_TYPE.PARAMETER_EXTRACTOR) {
                const parameters = sourceNode.data.parameters;
                if (parameters) {
                    const param = parameters.find((p) => p.name === variableName);
                    if (param?.type) {
                        return param.type;
                    }
                }
                // 处理静态输出
                if (variableName === '__is_success')
                    return types_1.VarType.number;
                if (variableName === '__reason')
                    return types_1.VarType.string;
                return null;
            }
            if (sourceNode.data.type === constant_1.NODE_TYPE.LLM_NODE) {
                if (variableName === 'text')
                    return types_1.VarType.string;
                if (variableName === 'reasoning_content')
                    return types_1.VarType.string;
                if (variableName === 'structured_output' &&
                    sourceNode.data.structured_output_enabled &&
                    !sourceNode.data?.model?.features?.includes('not-support-structured-output')) {
                    // 如果只是引用 structured_output 本身，返回 object
                    if (iteratorSelector.length === 2) {
                        return types_1.VarType.object;
                    }
                    // 如果引用的是结构化输出中的嵌套字段，递归查找类型
                    const fieldPath = iteratorSelector.slice(2); // 去掉 nodeId 和 structured_output
                    const fieldType = this.getStructuredOutputFieldType(sourceNode.data.structured_output?.schema?.properties, fieldPath);
                    return fieldType;
                }
                return null;
            }
            // 其他节点，从 OUTPUT_CONFIG 获取类型
            const outputConfig = constant_1.OUTPUT_CONFIG[sourceNode.data.type];
            if (outputConfig) {
                const outputs = typeof outputConfig === 'function' ? outputConfig(sourceNode) : outputConfig;
                const output = outputs.find((o) => o.key === variableName || o.name === variableName);
                if (output?.type) {
                    // OUTPUT_CONFIG 中的类型是字符串，与 VarType 枚举值一致
                    return output.type;
                }
            }
            return null;
        };
        /**
         * 判断迭代器类型是否需要进行 map_array_item 转换
         * 只有非 ArrayObject 类型需要转换
         */
        this.isNonArrayObjectIterator = (iteratorType) => {
            return iteratorType !== null &&
                iteratorType !== types_1.VarType.arrayObject &&
                iteratorType !== types_1.VarType.arrayFile &&
                iteratorType !== types_1.VarType.array;
        };
        /**
         * 获取 unwrapMapArrayItem 的默认值
         * 根据迭代器类型返回对应的默认值
         */
        this.getUnwrapDefaultValue = (iteratorType) => {
            switch (iteratorType) {
                case types_1.VarType.arrayString:
                    return '""';
                case types_1.VarType.arrayNumber:
                    return '0';
                case types_1.VarType.arrayBoolean:
                    return 'false';
                default:
                    return '{}';
            }
        };
        this.getIterationSubStartNode = (node, iterationStartConstructor) => {
            const { parentId, id } = node;
            const parentNode = this.nodes.find((n) => n.id === parentId);
            const iteratorSelector = parentNode?.data?.iterator_selector;
            const iteratorType = this.getIteratorSelectorType(iteratorSelector, this.nodes);
            const needsMapArrayItemConversion = this.isNonArrayObjectIterator(iteratorType);
            const res = {};
            const arr = [];
            // 如果类型不是 ArrayObject，使用 unwrapMapArrayItem 包装 item，并传入默认值
            if (needsMapArrayItemConversion) {
                const defaultValue = this.getUnwrapDefaultValue(iteratorType);
                arr.push(`[format("${parentId}_{}_${parentId}.item", $Context.Scope.MapIterationIndex), unwrapMapArrayItem($Input, ${defaultValue})]`);
            }
            else {
                arr.push(`[format("${parentId}_{}_${parentId}.item", $Context.Scope.MapIterationIndex), $Input]`);
            }
            arr.push(`[format("${parentId}_{}_${parentId}.index", $Context.Scope.MapIterationIndex), $Context.Scope.MapIterationIndex]`);
            arr.push(`["map_${parentId}_index", $Context.Scope.MapIterationIndex]`);
            res['$'] = `fromPairs([${arr.join(',')}])`;
            return [
                {
                    Name: id,
                    Type: 'Pass',
                    GlobalConstructor: res,
                    ...iterationStartConstructor,
                },
            ];
        };
        this.getAgentNode = (data, id, constructor, nodes) => {
            const { agent_strategy_name, agentrun_runtime_id, agentrun_endpoint_id, agentrun_query } = data;
            // AgentRun 策略特殊处理
            if (agent_strategy_name === 'agentrun') {
                const params = {
                    agentStrategy: {
                        type: 'agentrun',
                        config: {
                            agentID: agentrun_runtime_id || '',
                            endpointID: agentrun_endpoint_id || '',
                            stream: this.isAnswerNodeExist() ? true : undefined,
                            enableReasoningContent: data?.enableReasoningContent,
                        },
                    },
                    query: agentrun_query || '',
                };
                return [
                    {
                        Name: id,
                        Type: 'Task',
                        Action: 'Extensions:Agent',
                        TaskMode: 'RequestComplete',
                        Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                        ...constructor,
                    },
                ];
            }
            // 原有的 MCP FunctionCalling 策略逻辑
            const { agent_parameters } = data;
            const model = (0, lodash_1.get)(agent_parameters, 'model.value', {});
            const allCapTools = (0, lodash_1.get)(agent_parameters, 'tools.value', []);
            const query = (0, lodash_1.get)(agent_parameters, 'query.value', {});
            const instruction = (0, lodash_1.get)(agent_parameters, 'instruction.value', {});
            const maximum_iterations = (0, lodash_1.get)(agent_parameters, 'maximum_iterations.value', 10);
            const mcp_server = (0, lodash_1.get)(agent_parameters, 'mcp_server.value', []);
            const sandbox_server = (0, lodash_1.get)(agent_parameters, 'sandbox_server.value', []);
            // 区分新旧版工具
            const capTools = (allCapTools || []).filter((tool) => !tool.isNewTool);
            const newCapTools = (allCapTools || []).filter((tool) => tool.isNewTool && tool.enabled);
            // 新版 MCP 工具（isNewTool=true）
            const newMcpTools = (mcp_server || []).filter((tool) => tool.isNewTool && tool.enabled);
            // 旧版 MCP 工具（isNewTool=false 或未设置）
            const oldMcpTools = (mcp_server || []).filter((tool) => !tool.isNewTool);
            const params = {
                model: {
                    name: (model?.mode || model?.model || 'qwen-turbo')?.trim(),
                    // capModelProvider: data?.model?.provider || 'qwen',
                    baseUrl: this.getModelUrl(model?.url) || '',
                    apiKey: model?.api_key || '',
                    ...(model?.agentrun_credential_name ? { agentRunCredentialName: model.agentrun_credential_name } : {}),
                    completionParams: {
                        presencePenalty: model?.completion_params?.presencePenalty || undefined,
                        frequencyPenalty: model?.completion_params?.frequencyPenalty || undefined,
                        maxCompletionTokens: model?.completion_params?.maxCompletionTokens || undefined,
                        seed: model?.completion_params?.seed || undefined,
                        topP: model?.completion_params?.top_p || undefined,
                        temperature: model?.completion_params?.temperature || undefined,
                        stop: model?.completion_params?.stop || undefined,
                        responseFormat: model?.completion_params?.responseFormat
                            ? {
                                type: model?.completion_params?.responseFormat,
                            }
                            : undefined,
                        // enableThinking: model?.completion_params?.enable_thinking || undefined,
                        stream: this.isModelSupportStreaming((model?.mode || model?.model || 'qwen-turbo')?.trim(), model?.provider, model?.features)
                            ? true
                            : undefined,
                        enableReasoningContent: data?.enableReasoningContent,
                    },
                    ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                        annotations: {
                            serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                        },
                    } : {}),
                },
                capTools: capTools
                    ?.filter((tool) => tool.enabled)
                    ?.map((tool) => {
                    return {
                        toolSetName: tool.provider_name,
                        toolName: tool.tool_name,
                    };
                }) || [],
                // 新版工具（isNewTool=true）统一放入 agentRunTools
                agentRunTools: (() => {
                    const result = [];
                    // 新版 functioncall 工具：每个工具一项，只有 toolSetName
                    newCapTools.forEach((tool) => {
                        result.push({ toolSetName: tool.provider_name });
                    });
                    // 新版 MCP 工具：按 provider_name 聚合，tools 为启用的工具列表
                    const mcpGrouped = {};
                    const mcpOrder = [];
                    newMcpTools.forEach((tool) => {
                        const toolSetName = tool.provider_name || '';
                        if (!toolSetName)
                            return;
                        if (!mcpGrouped[toolSetName]) {
                            mcpGrouped[toolSetName] = [];
                            mcpOrder.push(toolSetName);
                        }
                        if (tool.tool_name)
                            mcpGrouped[toolSetName].push(tool.tool_name);
                    });
                    mcpOrder.forEach((toolSetName) => {
                        const tools = mcpGrouped[toolSetName];
                        const item = { toolSetName };
                        if (tools.length > 0)
                            item.tools = tools;
                        result.push(item);
                    });
                    return result;
                })(),
                // MCP Server 配置：
                // - 自定义MCP（provider_name === 'manual'）：每个工具铺平为独立的mcpServer项，不使用enabledTools，serverType: 'custom'
                // - 普通MCP工具（mcp_server中非manual）：按 serverName(provider_name) 聚合，并使用 enabledTools 指定启用的工具列表，serverType: 'toolset'
                // - 沙箱工具（sandbox_server）：按 serverName(provider_name) 聚合，并使用 enabledTools 指定启用的工具列表，serverType: 'sandbox'
                mcpServers: (() => {
                    const customMcpServers = [];
                    const grouped = {};
                    const order = [];
                    // 处理旧版 mcp_server（普通MCP工具和自定义MCP）
                    const mcpServerList = (oldMcpTools || []).filter((tool) => tool?.enabled);
                    mcpServerList.forEach((tool) => {
                        const serverName = tool?.provider_name || '';
                        if (!serverName)
                            return;
                        // 自定义MCP：每个工具铺平为独立的mcpServer项
                        if (serverName === 'manual') {
                            const customMcpServer = {
                                serverName: tool?.tool_name || '',
                                serverType: 'custom',
                                url: tool?.parameters?.url || '',
                                transport: tool?.parameters?.transport || 'sse',
                                timeout: tool?.parameters?.timeout,
                                headers: tool?.parameters?.header
                                    ? (0, util_1.removeEmptyKeyValue)(tool?.parameters?.header)
                                    : undefined,
                            };
                            // 仅当存量数据有 sse_read_timeout 时才设置
                            if (tool?.parameters?.sse_read_timeout !== undefined) {
                                customMcpServer.sseReadTimeout = tool?.parameters?.sse_read_timeout;
                            }
                            customMcpServers.push(customMcpServer);
                            return;
                        }
                        // 普通MCP工具：按 serverName 聚合
                        if (!grouped[serverName]) {
                            const groupedServer = {
                                serverName,
                                serverType: 'toolset',
                                url: tool?.parameters?.url || '',
                                // 从 parameters 中获取 transport，默认为 sse
                                transport: tool?.parameters?.transport || 'sse',
                                timeout: tool?.parameters?.timeout,
                                headers: tool?.parameters?.header
                                    ? (0, util_1.removeEmptyKeyValue)(tool?.parameters?.header)
                                    : undefined,
                                enabledTools: [],
                            };
                            // 仅当存量数据有 sse_read_timeout 时才设置
                            if (tool?.parameters?.sse_read_timeout !== undefined) {
                                groupedServer.sseReadTimeout = tool?.parameters?.sse_read_timeout;
                            }
                            grouped[serverName] = groupedServer;
                            order.push(serverName);
                        }
                        if (tool?.tool_name)
                            grouped[serverName].enabledTools.push(tool.tool_name);
                    });
                    // 处理 sandbox_server（沙箱工具）
                    const sandboxServerList = (sandbox_server || []).filter((tool) => tool?.enabled);
                    sandboxServerList.forEach((tool) => {
                        const serverName = tool?.provider_name || '';
                        if (!serverName)
                            return;
                        // 沙箱工具：按 serverName 聚合
                        if (!grouped[serverName]) {
                            const groupedServer = {
                                serverName,
                                serverType: 'sandbox',
                                url: tool?.parameters?.url || '',
                                // 从 parameters 中获取 transport，默认为 sse
                                transport: tool?.parameters?.transport || 'sse',
                                timeout: tool?.parameters?.timeout,
                                headers: tool?.parameters?.header
                                    ? (0, util_1.removeEmptyKeyValue)(tool?.parameters?.header)
                                    : undefined,
                                enabledTools: [],
                            };
                            // 仅当存量数据有 sse_read_timeout 时才设置
                            if (tool?.parameters?.sse_read_timeout !== undefined) {
                                groupedServer.sseReadTimeout = tool?.parameters?.sse_read_timeout;
                            }
                            grouped[serverName] = groupedServer;
                            order.push(serverName);
                        }
                        if (tool?.tool_name)
                            grouped[serverName].enabledTools.push(tool.tool_name);
                    });
                    // 先返回自定义MCP（铺平），再返回聚合的非自定义MCP（toolset和sandbox）
                    return [...customMcpServers, ...order.map((name) => grouped[name])];
                })(),
                ...this.transformTemplateString({
                    query: query,
                    instruction: instruction,
                }, nodes, id, this.debug, true, true, true),
                maxIterationCount: maximum_iterations,
                ...((this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) || (model?.vpc_enabled && model?.vpc_endpoint)) ? {
                    modelAnnotations: {
                        ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                            serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                        } : {}),
                        ...(model?.vpc_enabled && model?.vpc_endpoint ? {
                            vpcAccessEndpoint: model?.vpc_endpoint,
                        } : {}),
                    },
                } : {}),
                memory: data?.memory ? {
                    window: data.memory.window,
                    queryPromptTemplate: data.memory.query_prompt_template
                } : undefined,
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'Extensions:Agent',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getToolParamValue = (value, type) => {
            if (type === "variable")
                return `{{#${value.join('.')}#}}`;
            return value;
        };
        this.getToolNode = (data, id, constructor, nodes) => {
            const { provider_name, tool_name, tool_parameters, isNewTool } = data;
            const args = {
                body: {},
            };
            // try {
            //   // 检查input是否是字符串，只有字符串才进行JSON解析
            //   if (typeof input === 'string') {
            //     console.log('------string');
            //     executionParams.input = JSON.parse(input);
            //   } else {
            //     // 如果input不是字符串，直接使用该值
            //     executionParams.input = input;
            //   }
            // } catch (error) {
            //   console.log('err',error);
            //   const isFullVariableReference = /^\{\{#[\w.\[\]%#]+#\}\}$/.test(input.trim());
            //   if (isFullVariableReference) {
            //     // 如果是完整的变量引用，则直接使用转换后的模板字符串
            //     executionParams["input.$"] = converterInstance.transformTemplateString(input, nodes, id, converterInstance.debug);
            //   } else {
            //     // 否则，使用 stringToJson 包裹
            //     executionParams["input.$"] = `stringToJson(${converterInstance.transformTemplateString(input, nodes, id, converterInstance.debug,true,true,false,true)})`;
            //   }
            // }
            for (const i in tool_parameters) {
                if (tool_parameters[i].in !== 'body') {
                    args[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
                }
                else {
                    if (tool_parameters[i].type === 'object') {
                        const { value, isParam } = (0, util_1.parseObjectContent)(tool_parameters[i].value, this, nodes, id);
                        if (isParam) {
                            args.body[`${i}.$`] = value;
                        }
                        else {
                            args.body[i] = value;
                        }
                    }
                    else {
                        args.body[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
                    }
                }
            }
            const params = {
                toolSetName: provider_name,
                toolName: tool_name,
                arguments: args,
            };
            // 新版工具（isNewTool=true）使用AgentRun:InvokeTool，旧版工具使用 CAP:InvokeTool
            const action = isNewTool ? 'AgentRun:InvokeTool' : 'CAP:InvokeTool';
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: action,
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getMcpToolNode = (data, id, constructor, nodes) => {
            const { max_iteration, SSE_read_timeout, tool_name, provider_name, mcpServerConfig, tool_parameters, isNewTool } = data;
            const args = {};
            for (const i in tool_parameters) {
                args[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
            }
            const params = {
                toolSetName: provider_name,
                toolName: tool_name,
                arguments: {},
            };
            if (!isNewTool) {
                const _headers = mcpServerConfig?.headers ? {} : undefined;
                if (mcpServerConfig?.headers) {
                    for (const i of (0, lodash_1.keys)(mcpServerConfig?.headers || {})) {
                        if (i !== '' || mcpServerConfig?.headers[i] !== '') {
                            _headers[i] = mcpServerConfig?.headers[i];
                        }
                    }
                }
                params.serverConfig = {};
                (0, lodash_1.set)(params, 'serverConfig.url', mcpServerConfig?.url);
                (0, lodash_1.set)(params, 'serverConfig.transport', mcpServerConfig?.transportType);
                (0, lodash_1.set)(params, 'serverConfig.headers', _headers || undefined);
                (0, lodash_1.set)(params, 'serverConfig.timeout', max_iteration);
                (0, lodash_1.set)(params, 'serverConfig.sseReadTimeout', SSE_read_timeout);
            }
            (0, lodash_1.set)(params, 'arguments', args || {});
            const Parameters = this.transformTemplateString(params, nodes, id, this.debug);
            if ((0, lodash_1.isObject)(Parameters) && !Parameters.arguments) {
                // 如果没有参数，则将参数设置为一个空对象
                ;
                Parameters.arguments = {};
            }
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: isNewTool ? 'AgentRun:InvokeTool' : 'Extensions:InvokeMCPTool',
                    TaskMode: 'RequestComplete',
                    Parameters,
                    ...constructor,
                },
            ];
        };
        this.getCustomMcpToolNode = (data, id, constructor, nodes) => {
            const { max_iteration, SSE_read_timeout, tool_name, custom_url, mcp_parameters, tool_parameters, isNewTool, } = data;
            const params = {
                serverConfig: {},
                toolName: '',
                arguments: {},
            };
            const headers = {};
            for (const i of (0, lodash_1.keys)(mcp_parameters)) {
                if (mcp_parameters[i].key !== '' || mcp_parameters[i].value !== '') {
                    headers[mcp_parameters[i].key] = mcp_parameters[i].value;
                }
            }
            (0, lodash_1.set)(params, 'serverConfig.url', custom_url);
            (0, lodash_1.set)(params, 'serverConfig.transport', data.transport || 'sse');
            (0, lodash_1.set)(params, 'serverConfig.headers', headers || undefined);
            (0, lodash_1.set)(params, 'serverConfig.timeout', max_iteration);
            // 仅当存量数据有 sse_read_timeout 时才设置
            if (SSE_read_timeout !== undefined) {
                (0, lodash_1.set)(params, 'serverConfig.sseReadTimeout', SSE_read_timeout);
            }
            (0, lodash_1.set)(params, 'toolName', tool_name);
            const args = {};
            for (const i in tool_parameters) {
                args[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
            }
            (0, lodash_1.set)(params, 'arguments', args || {});
            const Parameters = this.transformTemplateString(params, nodes, id, this.debug);
            if ((0, lodash_1.isObject)(Parameters) && !Parameters.arguments) {
                // 如果没有参数，则将参数设置为一个空对象
                ;
                Parameters.arguments = {};
            }
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: isNewTool ? 'AgentRun:InvokeTool' : 'Extensions:InvokeMCPTool',
                    TaskMode: 'RequestComplete',
                    Parameters,
                    ...constructor,
                },
            ];
        };
        this.getDifyToolNode = (data, id, constructor, nodes) => {
            const { provider_name, tool_name, tool_parameters } = data;
            const args = {};
            for (const i in tool_parameters) {
                if (tool_parameters[i].in !== 'body') {
                    args[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
                }
                else {
                    if (tool_parameters[i].type === 'object') {
                        const { value, isParam } = (0, util_1.parseObjectContent)(tool_parameters[i].value, this, nodes, id);
                        if (isParam) {
                            args[`${i}.$`] = value;
                        }
                        else {
                            args[i] = value;
                        }
                    }
                    else {
                        args[i] = this.getToolParamValue(tool_parameters[i].value, tool_parameters[i].type);
                    }
                }
            }
            const params = {
                toolSetName: provider_name,
                toolName: tool_name,
                arguments: args,
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'CAP:InvokeTool',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(params, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getKnowledgeRetrievalNode = (data, id, constructor, nodes) => {
            const { indexes, query_variable_selector, multiple_retrieval_config } = data;
            const multipleRetrieveConfig = {
                rerank: {},
            };
            const query = `{{#${query_variable_selector.join('.')}#}}`;
            if (multiple_retrieval_config.reranking_mode === 'weighted_score') {
                (0, lodash_1.set)(multipleRetrieveConfig, 'rerank.weightedScore.topN', multiple_retrieval_config?.weights_top_k);
            }
            else {
                (0, lodash_1.set)(multipleRetrieveConfig, 'rerank.rerankingModel.topN', multiple_retrieval_config?.top_k);
                (0, lodash_1.set)(multipleRetrieveConfig, 'rerank.rerankingModel.modelName', multiple_retrieval_config?.reranking_model?.model);
                (0, lodash_1.set)(multipleRetrieveConfig, 'rerank.rerankingModel.minScore', multiple_retrieval_config?.score_threshold);
                (0, lodash_1.set)(multipleRetrieveConfig, 'rerank.rerankingModel.apiKey', multiple_retrieval_config?.reranking_model?.apiKey);
            }
            const params = {
                indexes: indexes.map((item) => {
                    const kv = {};
                    if (item.searchFilters && (0, lodash_1.isArray)(item.searchFilters)) {
                        if (item.enabledSearchFilters) {
                            for (const i in item.searchFilters) {
                                if (item.searchFilters[i].key !== '' || item.searchFilters[i].value !== '') {
                                    kv[item.searchFilters[i].key] = item.searchFilters[i].value;
                                }
                            }
                        }
                    }
                    return {
                        sparseSimilarityTopK: item.sparseSimilarityTopK,
                        denseSimilarityTopK: item.denseSimilarityTopK,
                        searchFilters: item.enabledSearchFilters
                            ? this.transformTemplateString([kv], nodes, id, this.debug, false)
                            : undefined,
                        rewrite: item.enabledRewrite
                            ? {
                                modelName: item.rewrite.modelName,
                            }
                            : undefined,
                        workspaceId: item.workspaceId,
                        indexId: item.indexId,
                        rerank: item.enabledRerank
                            ? {
                                ...item.rerank,
                                minScore: item.scoreThresholdEnabled ? item.rerank.minScore : undefined,
                            }
                            : undefined,
                        saveRetrieverHistory: item.saveRetrieverHistory,
                        // includeMetadata: item.includeMetadata,
                    };
                }),
                ['query.$']: this.transformTemplateString(query, nodes, id, this.debug),
                multipleRetrieveConfig: this.transformTemplateString(multipleRetrieveConfig, nodes, id, this.debug),
                includeMetadata: true
            };
            return [
                {
                    Name: id,
                    Type: 'Task',
                    Action: 'Extensions:BailianRetrieve',
                    TaskMode: 'RequestComplete',
                    Parameters: params,
                    ...constructor,
                },
            ];
        };
        this.getAnswerNode = (data, id, constructor, nodes) => {
            const Parameters = {
                template: data.answer,
            };
            return [
                {
                    Name: id,
                    Action: 'Extensions:Answer',
                    Type: 'Task',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(Parameters, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        this.getAssignerNode = (data, id, constructor, nodes) => {
            const items = data?.items || [];
            const operations = items.map((item) => {
                let value = '';
                if (item.input_type === 'variable' && (0, lodash_1.isArray)(item.value)) {
                    value = `{{#${item.value.join('.')}#}}`;
                }
                else {
                    value = item.type === 'object' && (0, helper_1.isJSON)(item.value) ? JSON.parse(item.value) : item.value;
                }
                let defaultValue = undefined;
                const dataType = util_1.ASSIGNER_TYPE_MAP[item.type];
                const operation = util_1.ASSIGNER_OPERATION_MAP[item.operation];
                const hasValue = !util_1.ASSIGNER_NO_VALUE_OPERATION_TYPES.includes(item.operation);
                const needDefaultValue = [
                    util_1.ASSIGNER_OPERATION_MAP['*='],
                    util_1.ASSIGNER_OPERATION_MAP['/='],
                    util_1.ASSIGNER_OPERATION_MAP['-='],
                    util_1.ASSIGNER_OPERATION_MAP['+='],
                    util_1.ASSIGNER_OPERATION_MAP.append,
                    util_1.ASSIGNER_OPERATION_MAP.extend,
                    util_1.ASSIGNER_OPERATION_MAP.removeLast,
                    util_1.ASSIGNER_OPERATION_MAP.removeFirst,
                ].includes(operation);
                // 判断是否是循环变量：检查 variable_selector[0] 是否是 loop 节点的 ID
                const targetNodeId = item.variable_selector[0];
                const targetNode = nodes.find((n) => n.id === targetNodeId);
                const isLoopVariable = targetNode && (0, lodash_1.get)(targetNode, 'data.type') === constant_1.NODE_TYPE.LOOP_NODE;
                const targetType = isLoopVariable ? 'GlobalVariable' : 'SessionVariable';
                // 对于循环变量，target 使用完整路径 (loopNodeId.variableName)
                const target = isLoopVariable ? item.variable_selector.join('.') : item.variable_selector[1];
                const variable = this.conversationVariables.find((v) => v.name === item.variable_selector[1]);
                if (variable && needDefaultValue) {
                    defaultValue = variable.value;
                }
                return {
                    operation,
                    target,
                    value: hasValue ? value : null,
                    dataType,
                    defaultValue,
                    targetType,
                };
            });
            const Parameters = {
                operations,
            };
            return [
                {
                    Name: id,
                    Action: 'Extensions:VariableAssign',
                    Type: 'Task',
                    TaskMode: 'RequestComplete',
                    Parameters: this.transformTemplateString(Parameters, nodes, id, this.debug),
                    ...constructor,
                },
            ];
        };
        // 创建节点
        this.createCloudFlowNode = (node) => {
            if (!node)
                return {};
            const { id = '', data = {} } = node;
            const nextEdge = this.edges
                .filter((edge) => edge.source === id)
                .find((edge) => edge.sourceHandle !== 'fail-branch') || {};
            const Next = this.outMap[id] ? (0, util_1.getNodeName)(nextEdge.target, this.nodes) : undefined;
            const type = (0, lodash_1.get)(data, 'type');
            let outputs = [];
            if (type === constant_1.NODE_TYPE.START_NODE) {
                const variables = data?.variables;
                outputs = variables.map((v) => {
                    return {
                        name: v.label,
                        type: v.type === 'array' ? v.arrayType : v.type,
                        key: v.variable,
                        value: `$Input.${v.variable}`,
                    };
                });
                if (common_1.default.getExecutionMode() === 'Express') {
                    outputs.push({
                        name: 'sys.query',
                        type: 'string',
                        key: 'sys.query',
                        value: `$Input["sys.query"]`,
                    });
                    outputs.push({
                        name: 'sys.conversation_id',
                        type: 'string',
                        key: 'sys.conversation_id',
                        value: `$Input["sys.conversation_id"]`,
                    });
                    outputs.push({
                        name: 'sys.user_id',
                        type: 'string',
                        key: 'sys.user_id',
                        value: `$Input["sys.user_id"]`,
                    });
                }
            }
            else {
                outputs = constant_1.OUTPUT_CONFIG[type] ? constant_1.OUTPUT_CONFIG[type](node) : [];
            }
            const constructor = {
                GlobalConstructor: (0, util_1.getGlobalConstructor)(outputs, id, this.nodes),
                Annotations: {
                    id: id,
                    title: data?.title,
                },
                OutputConstructor: (0, util_1.getOutputConstructor)(outputs, id, this.nodes, node, this.edges),
                Retry: (0, util_1.getRetryConfig)(data, id),
                Catch: this.getCatchConfig(node),
                Name: data?.title,
            };
            if (type === constant_1.NODE_TYPE.END_NODE) {
                const variables = data?.outputs;
                const outputConstructor = {};
                if (variables) {
                    (0, lodash_1.forEach)(variables, (v) => {
                        if (v?.value_selector) {
                            outputConstructor[`${v.variable}.$`] = this.getParamsInString(`{{#${v?.value_selector?.join('.') || ''}#}}`, this.nodes, id, this.debug);
                        }
                    });
                }
                (0, lodash_1.set)(constructor, 'OutputConstructor', outputConstructor);
            }
            const iterationStartConstructor = {};
            if (Next) {
                (0, lodash_1.set)(constructor, 'Next', Next);
                (0, lodash_1.set)(iterationStartConstructor, 'Next', Next);
            }
            else {
                (0, lodash_1.set)(constructor, 'End', true);
                (0, lodash_1.set)(iterationStartConstructor, 'End', true);
            }
            // 判断是否是分支节点
            if (type === constant_1.NODE_TYPE.PARALLEL_NODE) {
                const subStartNodes = this.nodes.filter((item) => item.parentId === id && (0, lodash_1.get)(item, 'data.type') === constant_1.NODE_TYPE.PARALLEL_SUB_START_NODE);
                const _branches = (0, lodash_1.map)(subStartNodes, (item) => this.getBranchNodes(item.id));
                const Branches = (0, lodash_1.map)(_branches, (item) => {
                    return {
                        StartAt: (0, util_1.getNodeName)(item[1], this.nodes),
                        States: (0, lodash_1.map)(item, (i) => this.createCloudFlowNode(this.nodes.find((node) => node.id === i))[0]).slice(1),
                    };
                });
                return [
                    {
                        Type: 'Parallel',
                        Name: id,
                        Branches: Branches,
                        ...constructor,
                    },
                ];
            }
            if (type === constant_1.NODE_TYPE.HTTP_NODE) {
                return this.getHttpNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.CODE_NODE) {
                return this.getCodeNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.AGENT_NODE) {
                return this.getAgentNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.END_NODE) {
                return [
                    {
                        Type: 'Succeed',
                        Name: id,
                        ...constructor,
                    },
                ];
            }
            else if (type === constant_1.NODE_TYPE.LLM_NODE) {
                return this.getLLMNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.MAP_NODE) {
                const iteratorSelector = data?.iterator_selector;
                const iteratorType = this.getIteratorSelectorType(iteratorSelector, this.nodes);
                const needsMapArrayItemConversion = this.isNonArrayObjectIterator(iteratorType);
                // 获取基础的 ItemsPath
                let itemsPath = this.transformTemplateString(`{{#${iteratorSelector.join('.')}#}}`, this.nodes, id, this.debug);
                if (iteratorType === types_1.VarType.arrayFile) {
                    itemsPath = `$Global[${iteratorSelector.join('.')}]`;
                }
                // 如果类型不是 ArrayObject，使用 wrapMapArray 包装
                if (needsMapArrayItemConversion && typeof itemsPath === 'string') {
                    itemsPath = `wrapMapArray(${itemsPath})`;
                }
                const params = {
                    ItemsPath: itemsPath,
                    MaxConcurrency: data?.is_parallel ? data?.parallel_nums : 1,
                    ...(data?.error_handle_mode !== 'terminated' && {
                        FailureOutputMode: data?.error_handle_mode === 'continue-on-error'
                            ? 'KeepFailed'
                            : data?.error_handle_mode === 'remove-abnormal-output'
                                ? 'RemoveFailed'
                                : undefined,
                        ...(data?.tolerated_failure_count_disable && {
                            ToleratedFailureCount: data?.tolerated_failure_count,
                        }),
                        ...(!data?.tolerated_failure_count_disable && {
                            ToleratedFailurePercentage: data?.tolerated_failure_percentage,
                        })
                    }),
                };
                // if (data?.parameters?.switchFlag) {
                //   params['MaxConcurrency'] = this.transformTemplateString(data?.parameters?.MaxConcurrency, this.nodes, id);
                // }
                const subStartNodes = this.nodes.filter((item) => item.parentId === id && (0, lodash_1.get)(item, 'data.type') === constant_1.NODE_TYPE.SUB_START_NODE);
                const _branches = (0, lodash_1.map)(subStartNodes, (item) => this.getBranchNodes(item.id));
                const Processor = (0, lodash_1.map)(_branches, (item) => {
                    return {
                        StartAt: (0, util_1.getNodeName)(item[0], this.nodes),
                        States: (0, lodash_1.map)(item, (i) => this.createCloudFlowNode(this.nodes.find((node) => node.id === i))[0]),
                    };
                })[0];
                return [
                    {
                        Name: id,
                        Type: 'Map',
                        ...params,
                        Processor,
                        ...constructor,
                    },
                ];
            }
            else if (type === constant_1.NODE_TYPE.CHOICE_NODE) {
                return (0, lodash_1.cloneDeep)(this.createBranchNode(node));
            }
            else if (type === constant_1.NODE_TYPE.CLASSIFIER_NODE) {
                return this.getClassifierNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.TEMPLATE_TRANSFORM_NODE) {
                return this.getTemplateTransformNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.FC_NODE) {
                return this.getFcNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.TOOL_NODE) {
                if (data.provider_type === 'mcpTool') {
                    return this.getMcpToolNode(data, id, constructor, this.nodes);
                }
                else if (data.provider_type === 'customMcpTool') {
                    return this.getCustomMcpToolNode(data, id, constructor, this.nodes);
                }
                else if (data.provider_type === 'difyTool') {
                    return this.getDifyToolNode(data, id, constructor, this.nodes);
                }
                return this.getToolNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.SUB_START_NODE) {
                return this.getIterationSubStartNode(node, iterationStartConstructor);
            }
            else if (type === constant_1.NODE_TYPE.NOTE) {
                return [];
            }
            else if (type === constant_1.NODE_TYPE.KNOWLEDGE_RETRIEVAL) {
                return this.getKnowledgeRetrievalNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.ANSWER) {
                return this.getAnswerNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.ASSIGNER) {
                return this.getAssignerNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.PARAMETER_EXTRACTOR) {
                return this.getParametersExtractorNode(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.DOCUMENT_EXTRACTOR) {
                return (0, document_extractor_1.getDocumentExtractorNode)(data, id, constructor, this.nodes);
            }
            else if (type === constant_1.NODE_TYPE.VARIABLE_AGGREGATOR) {
                return (0, variable_aggregator_1.getVariableAggregatorNode)(data, id, constructor, this.nodes, this.getParamsInString.bind(this), this.debug);
            }
            else if (type === constant_1.NODE_TYPE.LIST_OPERATOR) {
                return (0, list_operator_1.getListOperatorNode)(data, id, constructor, this.nodes, this);
            }
            else if (type === constant_1.NODE_TYPE.LOOP_NODE) {
                return (0, loop_1.getLoopNode)(data, id, constructor, this.nodes, this.createCloudFlowNode.bind(this), this.getBranchNodes.bind(this), this.conversationVariables, this.debug, this.transformTemplateString.bind(this));
            }
            else if (type === constant_1.NODE_TYPE.LOOP_START_NODE) {
                return (0, loop_1.getLoopSubStartNode)(data, id, constructor, this.nodes, node, this.conversationVariables);
            }
            else if (type === constant_1.NODE_TYPE.LOOP_STOP_NODE) {
                return (0, loop_1.getLoopStopNode)(data, id, constructor, this.nodes, node);
            }
            else if (type === 'workflow') {
                return (0, workflow_1.getWorkflowNode)(data, id, constructor, this.nodes, this);
            }
            return [
                {
                    Name: id,
                    Type: 'Pass', // demo
                    ...constructor,
                },
            ];
        };
        const data = (0, lodash_1.cloneDeep)(nodes);
        this.edges = edges;
        this.nodes = nodes;
        this.data = nodes;
        this.conversationVariables = conversationVariables;
        this.environmentVariables = environmentVariables || [];
        this.debug = debug || false;
        this.inputData = data.filter((item) => {
            return (0, lodash_1.get)(item, 'data.type') !== 'inputNode' && (0, lodash_1.get)(item, 'type') !== 'outputNode';
        });
        this.outputNodeId = (0, lodash_1.get)((0, lodash_1.find)(data, (item) => (0, lodash_1.get)(item, 'data.title') === 'outputNode'), 'id');
        this.inputNodeId = (0, lodash_1.get)((0, lodash_1.find)(data, (item) => (0, lodash_1.get)(item, 'data.type') === constant_1.NODE_TYPE.START_NODE), 'id');
        this.outputNode = (0, lodash_1.find)(data, (item) => (0, lodash_1.get)(item, 'data.title') === 'outputNode');
        this.inputNode = (0, lodash_1.find)(data, (item) => (0, lodash_1.get)(item, 'data.type') === constant_1.NODE_TYPE.START_NODE);
        // this.inputData = data;
        this.outputData = {
            Type: 'StateMachine',
            Name: `${(0, util_2.generateRandomString)(16)}`,
            SpecVersion: 'v1',
            States: [],
            StartAt: (0, util_1.getNodeName)(this.inputNodeId, nodes),
        };
        this.inMap = {};
        this.outMap = {};
        this.structure = [];
        this.cloudFlowSteps = [];
        this.cloudFlowYaml = this.toCloudFlow();
    }
    /**
     * 向上递归查找第一个 MAP_NODE 类型的父节点
     * @param nodeId 起始节点 ID
     * @param nodes 所有节点列表
     * @returns 返回 MAP_NODE 父节点，如果没找到返回 null
     */
    findMapNodeParent(nodeId, nodes) {
        if (!nodeId)
            return null;
        let currentNode = nodes.find((i) => i.id === nodeId);
        // 如果当前节点本身就是 MAP_NODE，直接返回
        if (currentNode?.data.type === constant_1.NODE_TYPE.MAP_NODE) {
            return currentNode;
        }
        while (currentNode?.parentId) {
            const parentNode = nodes.find((i) => i.id === currentNode.parentId);
            if (parentNode?.data.type === constant_1.NODE_TYPE.MAP_NODE) {
                return parentNode;
            }
            currentNode = parentNode;
        }
        return null;
    }
    getParamsInString(param, nodes, id, debug) {
        if ((0, lodash_1.isEmpty)(param) || (0, lodash_1.isEmpty)(nodes)) {
            return '';
        }
        const node = nodes.find((i) => i.id === id);
        // 前置处理 context 变量
        if (param === '{{#context#}}' && !(node.data.type === constant_1.NODE_TYPE.LLM_NODE && debug)) {
            param = `{{#${node.data?.context?.variable_selector[0]}.${node.data?.context?.variable_selector[1]}#}}`;
        }
        let res = null;
        const paramContent = param.slice(3, -3);
        const paramArray = paramContent.split('.');
        const parentId = node?.parentId;
        const parentNode = nodes.find((i) => i.id === parentId);
        const paramNode = nodes.find((i) => i.id === param.slice(3, -3).split('.')[0]);
        const paramParentId = paramNode?.parentId;
        // 前置处理 answer 节点
        if ((0, util_1.isInAnswerNode)(id, nodes)) {
            // answer 节点需要流式处理
            const source_id = paramArray[0];
            if ((0, util_1.isReasoningContent)(paramArray, nodes)) {
                return this.getFormatSimpleAnswerVariableExpr(param, paramArray, nodes, id);
            }
            if ((0, util_1.isFromStreamableNode)(source_id, nodes)) {
                return `formatStreamAnswerVariable("${(0, util_1.getNodeName)(source_id, nodes)}")`;
            }
            else if ((0, util_1.isConversationVar)(paramArray[0])) {
                const variable = paramArray[1];
                const conversionVar = this.conversationVariables.find((item) => item.name === variable);
                let defaultValue = this.conversationVariables.find((item) => item.name === variable)?.value;
                if (!(0, lodash_1.isNil)(defaultValue)) {
                    if (conversionVar?.value_type === 'string') {
                        defaultValue = `"${defaultValue}"`;
                    }
                    else if (conversionVar?.value_type === 'number') {
                    }
                    else {
                        defaultValue = JSON.stringify(defaultValue);
                    }
                }
                return `formatSessionAnswerVariable("${variable}"${(0, lodash_1.isNil)(defaultValue) ? '' : `, ${defaultValue}`})`;
            }
            else if ((0, util_1.isEnvVar)(paramArray[0])) {
                return `fromJSON(getEnvVariable("${paramArray[1]}"))`;
            }
            else {
                return this.getFormatSimpleAnswerVariableExpr(param, paramArray, nodes, id);
            }
        }
        // 1. 处理特殊取值方式
        // 环境变量取值
        if ((0, util_1.isEnvVar)(paramArray[0])) {
            res = `fromJSON(getEnvVariable("${paramArray[1]}"))`;
        }
        // 会话变量取值
        else if ((0, util_1.isConversationVar)(paramArray[0])) {
            const variable = paramArray[1];
            const conversionVar = this.conversationVariables.find((item) => item.name === variable);
            let defaultValue = this.conversationVariables.find((item) => item.name === variable)?.value;
            if (!(0, lodash_1.isNil)(defaultValue)) {
                if (conversionVar?.value_type === 'string') {
                    defaultValue = `"${defaultValue}"`;
                }
                else if (conversionVar?.value_type === 'number') {
                }
                else {
                    defaultValue = JSON.stringify(defaultValue);
                }
            }
            if ((0, util_1.isInAnswerNode)(id, nodes)) {
                res = debug
                    ? `$Input["#${paramContent}#"]`
                    : `formatSessionAnswerVariable("${variable}"${(0, lodash_1.isNil)(defaultValue) ? '' : `, ${defaultValue}`})`;
            }
            else {
                res = debug
                    ? `$Input["#${paramContent}#"]`
                    : `getSessionVariable("${variable}"${(0, lodash_1.isNil)(defaultValue) ? '' : `, ${defaultValue}`})`;
            }
        }
        // 普通取值
        else {
            res = debug ? `$Input["#${paramContent}#"]` : `$Global[${this.getGlobalKey(param, nodes, id)}]`;
        }
        // 2. 特殊数据类型处理
        // 处理知识库节点输出数据
        if ((0, util_1.isKnowledgeNode)(paramArray[0], nodes) &&
            node.data.type === constant_1.NODE_TYPE.LLM_NODE) {
            return `format_bailian_retrieve_result(${res})`;
        }
        // 处理结构化输出数据
        else if ((0, util_1.isStructuredOutput)(paramArray[0], nodes, paramArray[1])) {
            const content_key = ['$'].concat(paramArray.slice(2)).join('.');
            res = debug
                ? `$Input["#${paramContent}#"]`
                : `getWithDefault(${res}, "${content_key}", "")`;
        }
        // 处理文件变量输出
        else if ((0, util_1.isFileVar)(paramArray[0], paramArray[1], nodes)) {
            const varType = (0, util_1.getFileVarType)(paramArray[0], paramArray[1], nodes);
            if (node.data.type === constant_1.NODE_TYPE.WORKFLOW && !(0, util_1.isGettingFileMetaData)(paramContent)) {
                return res;
            }
            if (node.data.type === constant_1.NODE_TYPE.CHOICE_NODE && !(0, util_1.isGettingFileMetaData)(paramContent)) {
                return res;
            }
            if (varType === types_1.InputVarType.singleFile) {
                res = `file_from_url(${res})`;
            }
            else if (varType === types_1.InputVarType.multiFiles) {
                res = `files_from_url(${res})`;
            }
            if (node.data.type === constant_1.NODE_TYPE.TOOL_NODE && node.data.provider_type === 'difyTool') {
                return res;
            }
            if ((0, util_1.isGettingFileMetaData)(paramContent)) {
                const content_key = paramArray.slice(2).join('.');
                res = `get_file_attr(${res}, "${content_key}")`;
            }
            else {
                res = `format_file_content(${res})`;
            }
        }
        return res;
    }
    transformTemplateString(template, nodes, id, debug, transformToJson = true, transformArrayString = true, alwaysString = false, replaceNewline = false) {
        // 添加全角空格转半角空格的逻辑
        if ((0, lodash_1.isString)(template)) {
            template = template.replace(/\u00a0/g, ' ');
        }
        if ((0, lodash_1.isNil)(template) || (0, lodash_1.isNil)(template)) {
            return undefined;
        }
        if ((0, lodash_1.isObject)(template) && !(0, lodash_1.isArray)(template)) {
            const value = {};
            (0, lodash_1.map)(template, (v, k) => {
                if ((0, lodash_1.isString)(v) && !(0, helper_1.isJSON)(v) && (0, util_1.isParam)(v)) {
                    if ((0, lodash_1.endsWith)(k, '.$')) {
                        value[k] = this.transformTemplateString(v, nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                    }
                    else {
                        const newKey = k.concat('.$');
                        value[newKey] = this.transformTemplateString(v, nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                    }
                }
                else {
                    const transformedValue = this.transformTemplateString(v, nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                    if (!(0, lodash_1.isUndefined)(transformedValue)) {
                        // 如果转换后的值是 toArray() 表达式，说明数组包含变量，key 需要加 .$
                        if ((0, lodash_1.isString)(transformedValue) && transformedValue.startsWith('toArray(')) {
                            const newKey = (0, lodash_1.endsWith)(k, '.$') ? k : k.concat('.$');
                            value[newKey] = transformedValue;
                        }
                        else {
                            value[k] = transformedValue;
                        }
                    }
                }
            });
            return value;
        }
        else if ((0, lodash_1.isString)(template)) {
            if ((0, helper_1.isJSON)(template) && transformToJson) {
                if ((0, lodash_1.isArray)(JSON.parse(template))) {
                    if (transformArrayString) {
                        return this.transformTemplateString(JSON.parse(template), nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                    }
                }
                else {
                    return this.transformTemplateString(JSON.parse(template), nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                }
            }
            // 1. 使用正则表达式匹配所有形如 {{#variable#}} 的占位符
            const placeholders = template.match(util_1.PARAM_REGEX) || [];
            const isFullyPlaceholder = placeholders.length === 1 && template === placeholders[0];
            if (isFullyPlaceholder && !alwaysString) {
                const p = placeholders.map((p) => {
                    return this.getParamsInString(p, nodes, id, debug);
                })[0];
                return p;
            }
            if (placeholders.length === 0) {
                return template;
            }
            // 2. 替换模板字符串中的占位符
            let formattedTemplate = template.replace(util_1.PARAM_REGEX, '{}');
            // 3. 生成变量引用列表
            const variableRefs = placeholders
                .map((p) => {
                return this.getParamsInString(p, nodes, id, debug);
            })
                .join(', ');
            // 4. 组合成最终的格式化字符串表达式
            return `format("${(0, util_1.convertMultiLineToSingleLine)(formattedTemplate, replaceNewline)}", ${variableRefs})`;
        }
        else if ((0, lodash_1.isNumber)(template) || (0, lodash_1.isBoolean)(template)) {
            return template;
        }
        else if ((0, lodash_1.isArray)(template)) {
            const formattedArray = [];
            let hasVariable = false;
            (0, lodash_1.forEach)(template, (item) => {
                const transformed = this.transformTemplateString(item, nodes, id, debug, transformToJson, transformArrayString, alwaysString, replaceNewline);
                formattedArray.push(transformed);
                // 检查是否包含变量引用
                if ((0, lodash_1.isString)(transformed) && (transformed.startsWith('$Global[') || transformed.startsWith('$Input[') || transformed.startsWith('format('))) {
                    hasVariable = true;
                }
            });
            // 如果数组中包含变量，使用 toArray() 包裹
            if (hasVariable) {
                const args = formattedArray.map(item => {
                    // 如果已经是表达式（变量引用），直接返回
                    if ((0, lodash_1.isString)(item) && (item.startsWith('$Global[') || item.startsWith('$Input[') || item.startsWith('format(') || item.startsWith('toArray('))) {
                        return item;
                    }
                    else if ((0, lodash_1.isNumber)(item) || (0, lodash_1.isBoolean)(item)) {
                        // 数字和布尔直接转字符串
                        return String(item);
                    }
                    else if ((0, lodash_1.isString)(item)) {
                        // 普通字符串需要加引号
                        const escapedValue = item.replace(/"/g, '\\"');
                        return `"${escapedValue}"`;
                    }
                    // 其他类型（对象等）JSON序列化
                    return JSON.stringify(item);
                }).join(', ');
                return `toArray(${args})`;
            }
            return formattedArray;
        }
        return '';
    }
    getProtocolProviderOld(modelSetProvider, provider, protocolProvider) {
        if ((0, lodash_1.isEmpty)(modelSetProvider) || (0, lodash_1.isEmpty)(provider)) {
            return null;
        }
        if (provider.startsWith('OpenAI-') || modelSetProvider === 'OpenAI') {
            return 'openai';
        }
        else if (provider.startsWith('Tongyi-') || modelSetProvider === 'Tongyi') {
            return 'bailian';
        }
        else if (provider.startsWith('OpenAICompatible-') || modelSetProvider === 'OpenAICompatible') {
            return protocolProvider || null;
        }
        else if (protocolProvider) {
            return protocolProvider;
        }
        return null;
    }
    // bugfix: protocolProvider case fix
    getProtocolProvider(modelSetProvider, provider, protocolProvider) {
        const oldProvider = this.getProtocolProviderOld(modelSetProvider, provider, protocolProvider);
        if (oldProvider && (0, lodash_1.isString)(oldProvider) && constant_1.PROTOCOL_PROVIDER_MAP[oldProvider.toLowerCase()]) {
            return constant_1.PROTOCOL_PROVIDER_MAP[oldProvider.toLowerCase()];
        }
        return oldProvider;
    }
    /**
     * 从迭代/并行子起点开始沿边收集分支节点序列。
     * 若存在 if-else 两分支汇入同一节点，该节点只会被加入一次，避免 States 中出现同名节点导致执行失败。
     */
    getBranchNodes(subStartNodeId) {
        const branch = [];
        const visited = new Set();
        const deepAdd = (currentNodeId) => {
            if (visited.has(currentNodeId))
                return;
            visited.add(currentNodeId);
            branch.push(currentNodeId);
            const nextNodes = this.outMap[currentNodeId];
            if (nextNodes) {
                for (const nextNodeId of nextNodes) {
                    deepAdd(nextNodeId);
                }
            }
        };
        deepAdd(subStartNodeId);
        return branch;
    }
    getParametersExtractorNode(data, id, constructor, nodes) {
        const { model, parameters, query, instruction, reasoning_mode } = data;
        const modelConfig = {
            name: model?.name?.trim(),
            baseUrl: model?.url,
            apiKey: model?.api_key,
            ...(model?.agentrun_credential_name ? { agentRunCredentialName: model.agentrun_credential_name } : {}),
            completionParams: {
                presencePenalty: model?.completion_params?.presencePenalty || undefined,
                frequencyPenalty: model?.completion_params?.frequencyPenalty || undefined,
                maxCompletionTokens: model?.completion_params?.maxCompletionTokens || undefined,
                temperature: model?.completion_params?.temperature || undefined,
                seed: model?.completion_params?.seed || undefined,
                topP: model?.completion_params?.top_p || undefined,
                stop: model?.completion_params?.stop || undefined,
                responseFormat: model?.completion_params?.responseFormat
                    ? {
                        type: model?.completion_params?.responseFormat,
                    }
                    : undefined,
                // enableThinking: model?.completion_params?.enable_thinking || undefined,
                stream: this.isModelSupportStreaming(model?.name?.trim(), model?.provider, model?.features)
                    ? true
                    : undefined,
            },
            ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                annotations: {
                    serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                },
            } : {}),
        };
        const Parameters = {
            query: `{{#${query.join('.')}#}}`,
            instruction: this.transformTemplateString(instruction, nodes, id, this.debug, true, true, true),
            vision: (0, util_1.processVisionInput)(data?.vision, nodes),
            model: modelConfig,
            reasoningMode: reasoning_mode,
            parameters,
            ...((this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) || (model?.vpc_enabled && model?.vpc_endpoint)) ? {
                modelAnnotations: {
                    ...(this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider) ? {
                        serviceProvider: this.getProtocolProvider(model?.model_set_provider, model?.provider, model?.protocol_provider),
                    } : {}),
                    ...(model?.vpc_enabled && model?.vpc_endpoint ? {
                        vpcAccessEndpoint: model?.vpc_endpoint,
                    } : {}),
                },
            } : {}),
        };
        return [
            {
                Name: id,
                Action: 'Extensions:ParameterExtract',
                Type: 'Task',
                TaskMode: 'RequestComplete',
                Parameters: this.transformTemplateString(Parameters, nodes, id, this.debug),
                ...constructor,
            },
        ];
    }
    // 构造出度表
    buildNextMap(edges) {
        const nextMap = {};
        for (const i in edges) {
            const edge = edges[i];
            // if (edge.sourceHandle === 'fail-branch') {
            //   continue
            // }
            const { source, target } = edge;
            if (!nextMap[source]) {
                nextMap[source] = [];
            }
            nextMap[source].push(target);
        }
        return nextMap;
    }
    // 构造入度表
    buildInMap(edges) {
        const inMap = {};
        for (const i in edges) {
            const edge = edges[i];
            // if (edge.sourceHandle === 'fail-branch') {
            //   continue
            // }
            const { source, target } = edge;
            if (!inMap[target]) {
                inMap[target] = [];
            }
            inMap[target].push(source);
        }
        return inMap;
    }
    createCloudFlowYaml(nodes) {
        const firstLevelsNodes = nodes.filter((node) => {
            return !node.parentId;
        });
        const cloudYamlObj = (0, lodash_1.map)(firstLevelsNodes, (node) => {
            return this.createCloudFlowNode(node)[0];
        }).filter((node) => node !== undefined);
        const res = this.deepRemoveEmptyKeys(cloudYamlObj);
        // 临时处理，如果MCP Tool参数为空，则设置为{}
        res.forEach((item) => {
            if (item.Action === 'Extensions:InvokeMCPTool' &&
                !(0, lodash_1.keys)(item.Parameters).includes('arguments')) {
                item.Parameters.arguments = {};
            }
        });
        return res;
    }
    deepRemoveEmptyKeys(obj) {
        if (isEmptyValue(obj)) {
            return undefined;
        }
        if (Array.isArray(obj)) {
            return obj.map((item) => this.deepRemoveEmptyKeys(item)).filter((item) => item !== undefined);
        }
        else if (typeof obj === 'object') {
            const newObj = {};
            for (const key in obj) {
                const value = this.deepRemoveEmptyKeys(obj[key]);
                if (!isEmptyValue(value)) {
                    newObj[key] = value;
                }
            }
            return newObj;
        }
        return obj;
    }
    // 验证结构
    validate() {
        return (0, lodash_1.cloneDeep)(this.errList);
    }
    toCloudFlow() {
        // 1. 构造入度表
        this.inMap = this.buildInMap(this.edges);
        this.outMap = this.buildNextMap(this.edges);
        // 2. 构造CloudFlow yaml
        this.outputData.States = this.createCloudFlowYaml(this.nodes);
        return this.outputData;
    }
    getCloudFlowYaml() {
        return this.cloudFlowYaml;
    }
}
exports["default"] = CloudFlowConverter;

})();

module.exports = __webpack_exports__;
/******/ })()
;