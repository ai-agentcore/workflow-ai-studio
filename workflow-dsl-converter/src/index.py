"""
函数计算入口模块
处理 Dify DSL 到 AIStudio DSL 和 Flow Definition 的转换请求
支持原 Python Runtime 和 Custom Runtime
"""

import json
import yaml
import tempfile
import os
import base64
import gzip
from typing import Any, Dict, Optional
from dify_to_aistudio_converter import DifyToAIStudioConverter
from dsl_compatibility_checker import DifySLCompatibilityChecker

# 尝试导入 TypeScript 桥接（Custom Runtime 环境）
try:
    from typescript_bridge import get_typescript_bridge
    TYPESCRIPT_AVAILABLE = True
except ImportError as e:
    print(f"TypeScript bridge not available: {e}")
    TYPESCRIPT_AVAILABLE = False


# 自定义异常类，用于区分错误类型
class ClientError(Exception):
    """客户端错误（400）：DSL 格式错误、参数错误等"""
    pass


class EncodingError(Exception):
    """编码错误（400）：base64 解码失败、gzip 解压失败等"""
    pass


class ValidationError(Exception):
    """验证错误（400）：DSL 结构不符合规范"""
    pass


def build_success_response(data: Any) -> Dict:
    """构建成功响应"""
    return {
        "errorStack": "",
        "errorMsg": "",
        "data": data,
        "success": True,
    }


def build_error_response(error: Exception, error_type: str = "server_error") -> Dict:
    """
    构建错误响应
    
    Args:
        error: 异常对象
        error_type: 错误类型
            - "client_error": 客户端错误（DSL 格式错误等），返回 400
            - "encoding_error": 编码错误（base64/gzip 错误等），返回 400
            - "validation_error": 验证错误（DSL 结构错误等），返回 400
            - "server_error": 服务端错误（默认），返回 500
    """
    import traceback
    return {
        "errorStack": traceback.format_exc(),
        "errorMsg": str(error),
        "errorType": error_type,
        "data": None,
        "success": False,
    }


def decode_base64_dsl(encoded_dsl: str, compressed: bool = False) -> Dict:
    """
    解码 Base64 编码的 Dify DSL
    
    Args:
        encoded_dsl: Base64 编码的 DSL 字符串
        compressed: 是否经过 gzip 压缩
        
    Returns:
        解码后的 DSL 字典
        
    Raises:
        EncodingError: Base64 解码或 gzip 解压失败时抛出（客户端错误）
        ValidationError: DSL 格式解析失败时抛出（客户端错误）
    """
    try:
        # Base64 解码
        try:
            decoded_bytes = base64.b64decode(encoded_dsl)
        except Exception as e:
            raise EncodingError(f"Invalid base64 encoding: {str(e)}")
        
        # 自动检测是否为 gzip 格式（兼容前端错误设置 compressed 标志）
        # gzip 文件的魔术字节是 0x1f8b
        is_gzipped = len(decoded_bytes) >= 2 and decoded_bytes[:2] == b'\x1f\x8b'
        
        # 如果声明为压缩但实际不是 gzip 格式，记录警告并继续处理
        if compressed and not is_gzipped:
            print(f"⚠️  Warning: 'compressed' flag is true but data is not gzipped. Auto-correcting.")
            compressed = False
        
        # 如果实际是 gzip 格式（无论 compressed 标志如何），自动解压
        try:
            if is_gzipped:
                decoded_bytes = gzip.decompress(decoded_bytes)
            elif compressed:
                # compressed=true 但不是 gzip 格式，尝试解压（兼容性处理）
                try:
                    decoded_bytes = gzip.decompress(decoded_bytes)
                except gzip.BadGzipFile:
                    # 解压失败，说明确实不是 gzip 格式，继续使用原始数据
                    print(f"⚠️  Warning: Failed to decompress data marked as compressed. Using raw data.")
        except Exception as e:
            raise EncodingError(f"Failed to decompress gzip data: {str(e)}")
        
        # 转换为字符串
        try:
            dsl_str = decoded_bytes.decode('utf-8')
        except UnicodeDecodeError as e:
            raise EncodingError(f"Invalid UTF-8 encoding in DSL content: {str(e)}")
        
        # 尝试解析为 JSON/YAML
        try:
            parsed = json.loads(dsl_str)
        except json.JSONDecodeError:
            try:
                parsed = yaml.safe_load(dsl_str)
            except Exception as e:
                raise ValidationError(f"Invalid DSL format (not valid JSON or YAML): {str(e)}")
        
        # 验证解析结果是否为字典
        if not isinstance(parsed, dict):
            raise ValidationError(f"Invalid DSL format: expected object/dict, got {type(parsed).__name__}")
        
        return parsed
            
    except (EncodingError, ValidationError):
        # 重新抛出自定义异常
        raise
    except Exception as e:
        # 其他未知错误，包装为 EncodingError
        raise EncodingError(f"Failed to decode DSL: {str(e)}")


def handle_plan(params: Dict) -> Dict:
    """
    生成转换计划
    
    Args:
        params: 包含以下字段的字典
            - difyDsl: Dify DSL 数据（字典或 YAML/JSON 字符串）
            - difyDslBase64: 可选，Base64 编码的 Dify DSL（优先级高于 difyDsl）
            - compressed: 可选，difyDslBase64 是否经过 gzip 压缩 (默认 False)
        
    Returns:
        转换计划结果
    """
    # 优先使用 Base64 编码的 DSL
    dify_dsl_base64 = params.get("difyDslBase64")
    if dify_dsl_base64:
        compressed = params.get("compressed", False)
        dify_dsl = decode_base64_dsl(dify_dsl_base64, compressed)
    else:
        # 使用原有的 difyDsl 字段
        dify_dsl = params.get("difyDsl")
        if not dify_dsl:
            raise ValueError("difyDsl or difyDslBase64 is required")
        
        # 如果 difyDsl 是字符串，解析为字典
        if isinstance(dify_dsl, str):
            dify_dsl = yaml.safe_load(dify_dsl)
    
    # 执行兼容性检查
    checker = DifySLCompatibilityChecker()
    plan = checker.check_compatibility(dify_dsl)
    
    # 导出为 JSON 格式
    plan_data = checker.export_plan_json(plan)
    
    return build_success_response(plan_data)


def _resolve_vpc_endpoint(node_title: str, global_vpc: str, vpc_map: Dict) -> str:
    """按 stateName（== node title）解析 VPC 端点，映射优先于全局。"""
    if vpc_map and node_title in vpc_map:
        ep = vpc_map[node_title]
        if ep:
            return ep
    return global_vpc or ''


def _inject_conversion_options(
    aistudio_dsl: Dict,
    vpc_endpoint: str,
    vpc_endpoints: Dict,
    credential_name: str,
) -> None:
    """将 VPC / credential 选项注入到 AIStudio DSL 的各节点 model 对象中。

    注入后的字段由 cloudflow-converter.js 消费：
      - vpc_enabled + vpc_endpoint  → modelAnnotations.vpcAccessEndpoint
      - agentrun_credential_name    → agentRunCredentialName（CloudFlow YAML）
    """
    if not vpc_endpoint and not vpc_endpoints and not credential_name:
        return

    nodes = (aistudio_dsl.get('workflow') or {}).get('graph', {}).get('nodes', [])
    for node in nodes:
        data = node.get('data') or {}
        node_type = data.get('type', '')
        title = data.get('title', '')

        if node_type in ('llm', 'question-classifier', 'parameter-extractor'):
            model = data.get('model')
            if model and isinstance(model, dict):
                ep = _resolve_vpc_endpoint(title, vpc_endpoint, vpc_endpoints)
                if ep:
                    model['vpc_enabled'] = True
                    model['vpc_endpoint'] = ep
                if credential_name:
                    model['agentrun_credential_name'] = credential_name

        elif node_type == 'agent':
            # Agent model 位于 agent_parameters.model.value（model-selector 类型）
            agent_params = data.get('agent_parameters') or {}
            model_param = agent_params.get('model') or {}
            if model_param.get('type') == 'constant':
                model = model_param.get('value')
                if model and isinstance(model, dict):
                    ep = _resolve_vpc_endpoint(title, vpc_endpoint, vpc_endpoints)
                    if ep:
                        model['vpc_enabled'] = True
                        model['vpc_endpoint'] = ep
                    if credential_name:
                        model['agentrun_credential_name'] = credential_name

        elif node_type == 'http-request':
            ep = _resolve_vpc_endpoint(title, vpc_endpoint, vpc_endpoints)
            if ep:
                data['vpc_endpoint'] = ep


def _validate_dsl_structure(dsl: dict):
    """校验 Dify DSL 基本结构完整性，不合法则抛 ValidationError。"""
    if not isinstance(dsl, dict):
        raise ValidationError("DSL must be a valid YAML/JSON object")

    workflow = dsl.get('workflow', {})
    graph = workflow.get('graph', {})
    edges = graph.get('edges', [])

    for i, edge in enumerate(edges):
        if 'id' not in edge:
            raise ValidationError(
                f"Edge at index {i} is missing required field 'id' "
                f"(source={edge.get('source')}, target={edge.get('target')}). "
                f"Please provide a complete Dify DSL export."
            )


def handle_convert(params: Dict) -> Dict:
    """
    执行 DSL 转换
    
    Args:
        params: 包含以下字段的字典
            - difyDsl: Dify DSL 数据（字典或 YAML/JSON 字符串）
            - difyDslBase64: 可选，Base64 编码的 Dify DSL（优先级高于 difyDsl）
            - compressed: 可选，difyDslBase64 是否经过 gzip 压缩 (默认 False)
            - compatibilityCheck: 可选，是否启用兼容性检查 (默认 True)
            - includeAiStudioDsl: 可选，是否在响应中包含 aiStudioDsl (默认 True)
            - vpcEndpoint: 可选，全局 VPC 接入点名称（传给 FC 注入 AIStudio DSL）
            - vpcEndpoints: 可选，按节点 title/stateName 映射的 VPC 接入点（dict）
            - agentrunCredentialName: 可选，AgentRun 凭据引用名称（注入 LLM/Agent/分类器等）
        
    Returns:
        转换后的结果，包含 flowDefinition、conversionPlan 等
    """
    # 是否启用兼容性检查（默认启用）
    enable_compat_check = params.get("compatibilityCheck", True)
    
    # 是否包含 aiStudioDsl（默认包含，保持向后兼容）
    include_aistudio_dsl = params.get("includeAiStudioDsl", True)
    
    # 优先使用 Base64 编码的 DSL
    dify_dsl_base64 = params.get("difyDslBase64")
    if dify_dsl_base64:
        compressed = params.get("compressed", False)
        dify_dsl = decode_base64_dsl(dify_dsl_base64, compressed)
    else:
        # 使用原有的 difyDsl 字段
        dify_dsl = params.get("difyDsl")
        if not dify_dsl:
            raise ValueError("difyDsl or difyDslBase64 is required")
        
        # 如果 difyDsl 是字符串，解析为字典
        if isinstance(dify_dsl, str):
            dify_dsl = yaml.safe_load(dify_dsl)
    
    # 直接从 Dify DSL 提取元数据，避免 Go 侧依赖 aiStudioDsl 字段
    dify_app = dify_dsl.get('app', {}) if isinstance(dify_dsl, dict) else {}
    dify_workflow = dify_dsl.get('workflow', {}) if isinstance(dify_dsl, dict) else {}
    flow_description = dify_app.get('description') or None
    flow_mode = dify_app.get('mode') or None
    # environment_variables 格式：[{"name": str, "value": any, "description": str, "id": str, "value_type": str}]
    # 注意：Dify DSL 使用 name 字段，不是 key
    # 注意：value 需要序列化为 JSON 字符串，前端会用 JSON.parse() 解析
    dify_env_vars = dify_workflow.get('environment_variables') or []
    flow_env_vars = []
    for v in dify_env_vars:
        if not isinstance(v, dict):
            continue
        name = v.get('name', '').strip()
        if not name:
            continue
        # 将 value 序列化为 JSON 字符串
        # 例如：1 → "1", "aaa" → "\"aaa\"", true → "true"
        raw_value = v.get('value', '')
        try:
            value_str = json.dumps(raw_value, ensure_ascii=False)
        except (TypeError, ValueError):
            # 无法序列化的值，fallback 为空字符串
            value_str = '""'
        
        flow_env_vars.append({
            "key": name,
            "value": value_str,
            "description": v.get('description', '')
        })

    # 读取 ConvertFlowDSL 传入的转换选项（FC 侧注入到 AIStudio DSL，供 cloudflow-converter.js 消费）
    vpc_endpoint = params.get("vpcEndpoint")
    vpc_endpoints_raw = params.get("vpcEndpoints")
    if vpc_endpoints_raw is None:
        vpc_endpoints: Dict[str, Any] = {}
    elif isinstance(vpc_endpoints_raw, dict):
        vpc_endpoints = vpc_endpoints_raw
    else:
        raise ValidationError(
            "vpcEndpoints must be a JSON object mapping node title/stateName to VPC endpoint name"
        )
    agentrun_credential_name = params.get("agentrunCredentialName")

    # 前置校验：拒绝不合法的 DSL（缺少必需字段时直接报错，不做 fallback）
    _validate_dsl_structure(dify_dsl)

    # 创建临时文件来存储输入和输出
    with tempfile.NamedTemporaryFile(mode='w', suffix='.yaml', delete=False, encoding='utf-8') as input_file:
        yaml.dump(dify_dsl, input_file, allow_unicode=True, default_flow_style=False)
        input_path = input_file.name
    
    try:
        with tempfile.NamedTemporaryFile(mode='w', suffix='.yaml', delete=False, encoding='utf-8') as output_file:
            output_path = output_file.name
        
        # 执行转换
        converter = DifyToAIStudioConverter(enable_compatibility_check=enable_compat_check)
        result = converter.convert(input_path, output_path)

        # 将 VPC / credential 选项注入到 AIStudio DSL 节点的 model 对象中，
        # 供 cloudflow-converter.js 读取并生成 CloudFlow YAML 中的对应字段。
        _inject_conversion_options(result, vpc_endpoint, vpc_endpoints, agentrun_credential_name)
        
        # 构建基础响应数据
        response_data = {
            "conversionPlan": None,
            "toolsetInstallations": converter.get_toolset_installations(),
            "pluginErrors": converter.get_plugin_errors(),
            # 元数据直接从 Dify DSL 提取，Go 侧无需解析 aiStudioDsl
            "flowDescription": flow_description,
            "flowMode": flow_mode,
            "flowEnvironmentVariables": flow_env_vars if flow_env_vars else None,
        }
        
        # 根据参数决定是否包含 aiStudioDsl（默认包含，保持向后兼容）
        if include_aistudio_dsl:
            response_data["aiStudioDsl"] = result
        
        # 如果有兼容性检查计划，添加到响应中
        if converter.conversion_plan:
            checker = DifySLCompatibilityChecker()
            checker.plan = converter.conversion_plan
            response_data["conversionPlan"] = checker.export_plan_json(converter.conversion_plan)
        
        # 转换为 Flow Definition (如果支持 TypeScript)
        flow_definition = None
        flow_name = None
        conversion_error = None
        conversion_duration_ms = 0
        
        if TYPESCRIPT_AVAILABLE:
            try:
                print("Calling TypeScript bridge to generate Flow Definition...")
                ts_bridge = get_typescript_bridge()
                flow_result = ts_bridge.convert_to_flow_definition(result, timeout=30)
                
                if flow_result['success']:
                    flow_definition = flow_result['definition']
                    flow_name = flow_result.get('flowName') or None
                    conversion_duration_ms = flow_result['duration_ms']
                    response_data["modelReferences"] = flow_result.get('modelReferences') or []
                    print(f"Flow definition generated successfully in {conversion_duration_ms}ms, flowName={flow_name}, modelRefs={len(response_data['modelReferences'])}")
                else:
                    conversion_error = flow_result['error']
                    print(f"Flow definition conversion failed: {conversion_error}")
                    
            except Exception as e:
                conversion_error = f"TypeScript bridge error: {str(e)}"
                print(f"Failed to call TypeScript bridge: {e}")
                import traceback
                traceback.print_exc()
        else:
            conversion_error = "TypeScript bridge not available (not in Custom Runtime)"
            print("Warning: TypeScript bridge not available, flowDefinition will be null")
        
        # 添加 Flow Definition 到响应
        response_data["flowDefinition"] = flow_definition
        response_data["flowName"] = flow_name
        response_data["conversionError"] = conversion_error
        response_data["conversionDurationMs"] = conversion_duration_ms
        
        # 添加转换统计信息
        response_data["statistics"] = {
            "parallelRegions": len(converter.parallel_regions),
            "totalNodes": len(result['workflow']['graph']['nodes']),
            "totalEdges": len(result['workflow']['graph']['edges']),
            "pluginsFound": len(converter.plugin_map),
            "toolsetsGenerated": len(converter.get_toolset_installations()),
            "pluginErrors": len(converter.get_plugin_errors())
        }
        
        return build_success_response(response_data)
        
    finally:
        # 清理临时文件
        try:
            if os.path.exists(input_path):
                os.unlink(input_path)
            if os.path.exists(output_path):
                os.unlink(output_path)
        except Exception:
            pass


def handler(event, context: Any):
    """主处理函数"""
    try:
        # 解析事件 - 处理 str, bytes, dict 三种类型
        if isinstance(event, bytes):
            evt = json.loads(event.decode('utf-8')) if event else {}
        elif isinstance(event, str):
            evt = json.loads(event) if event.strip() else {}
        else:
            evt = event if event else {}
        
        # 获取函数名和参数
        function_name = evt.get("function")
        params = evt.get("params", {})
        
        # 路由到不同的处理函数
        if function_name == "plan":
            return handle_plan(params)
        elif function_name == "convert":
            return handle_convert(params)
        else:
            raise ClientError(f"Unknown function: {function_name}. Supported functions: plan, convert")
            
    except EncodingError as e:
        # 编码错误：base64 解码失败、gzip 解压失败等（返回 400）
        return build_error_response(e, error_type="encoding_error")
    except ValidationError as e:
        # 验证错误：DSL 格式不正确（返回 400）
        return build_error_response(e, error_type="validation_error")
    except ClientError as e:
        # 其他客户端错误（返回 400）
        return build_error_response(e, error_type="client_error")
    except Exception as e:
        # 服务端错误（返回 500）
        return build_error_response(e, error_type="server_error")

