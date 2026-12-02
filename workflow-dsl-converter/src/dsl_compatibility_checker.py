#!/usr/bin/env python3
"""
Dify DSL 兼容性检查器

分析 Dify DSL 与 AIStudio 的兼容性，生成转换计划
"""

from dataclasses import dataclass, field
from typing import List, Dict, Set, Any, Optional
from enum import Enum

# 导入插件提取器
try:
    from plugin_extractor import PluginExtractor
except ImportError:
    PluginExtractor = None


class CompatibilityLevel(Enum):
    """兼容性级别"""
    COMPATIBLE = "compatible"  # 完全兼容
    NEEDS_CONFIG = "needs_config"  # 需要配置
    NEEDS_CONVERSION = "needs_conversion"  # 需要转换
    NOT_SUPPORTED = "not_supported"  # 不支持


@dataclass
class NodeIssue:
    """节点兼容性问题"""
    node_id: str
    node_type: str
    node_title: str
    level: CompatibilityLevel
    issue_type: str
    description: str
    suggestion: str
    details: Dict[str, Any] = field(default_factory=dict)


@dataclass
class ConversionPlan:
    """转换计划"""
    total_nodes: int
    compatible_nodes: int
    nodes_need_config: int
    nodes_need_conversion: int
    unsupported_nodes: int
    issues: List[NodeIssue] = field(default_factory=list)
    warnings: List[str] = field(default_factory=list)
    recommendations: List[str] = field(default_factory=list)


class DifySLCompatibilityChecker:
    """Dify DSL 兼容性检查器"""
    
    # 注意：所有 Dify 工具节点在 AIStudio 中都不支持，都需要转换为 pass 节点
    # 这里列出一些常见的工具名称，用于提供更友好的提示信息
    COMMON_TOOLS = {
        'web-scraper': '网页抓取工具',
        'time': '时间工具',
        'wikipedia': 'Wikipedia 工具',
        'google-search': 'Google 搜索',
        'bing-search': 'Bing 搜索',
    }
    
    # 需要特殊处理的节点类型
    SPECIAL_NODES = {
        'llm': '需要配置模型供应商',
        'knowledge-retrieval': '需要配置知识库',
        'http-request': '需要配置 API 端点',
    }
    
    # 完全兼容的节点类型
    COMPATIBLE_NODES = {
        'start', 'end', 'answer', 'code', 'if-else', 
        'assigner', 'parameter-extractor', 'question-classifier',
        'template-transform', 'iteration',
        'list-operator', 'document-extractor', 'variable-aggregator'
    }
    
    # 不支持的节点类型（需要转换为pass节点）
    UNSUPPORTED_NODES = {
        'variable-assigner': 'AIStudio 只支持会话变量赋值（assigner），不支持普通变量赋值'
    }
    
    def __init__(self):
        self.plan = None
        self.plugin_extractor = PluginExtractor() if PluginExtractor else None
        self.plugin_map = {}  # {plugin_id: PluginInfo}
    
    def check_compatibility(self, dify_dsl: Dict) -> ConversionPlan:
        """
        检查 Dify DSL 的兼容性
        
        Args:
            dify_dsl: Dify DSL 字典
            
        Returns:
            ConversionPlan: 转换计划
        """
        # 先提取插件信息
        if self.plugin_extractor:
            self.plugin_map = self.plugin_extractor.extract_plugins(dify_dsl)
        
        nodes = dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
        edges = dify_dsl.get('workflow', {}).get('graph', {}).get('edges', [])
        
        plan = ConversionPlan(
            total_nodes=len(nodes),
            compatible_nodes=0,
            nodes_need_config=0,
            nodes_need_conversion=0,
            unsupported_nodes=0
        )
        
        # 检查每个节点
        for node in nodes:
            issues = self._check_node(node, nodes, edges)
            
            if not issues:
                plan.compatible_nodes += 1
            else:
                for issue in issues:
                    plan.issues.append(issue)
                    
                    if issue.level == CompatibilityLevel.NEEDS_CONFIG:
                        plan.nodes_need_config += 1
                    elif issue.level == CompatibilityLevel.NEEDS_CONVERSION:
                        plan.nodes_need_conversion += 1
                    elif issue.level == CompatibilityLevel.NOT_SUPPORTED:
                        plan.unsupported_nodes += 1
        
        # 生成建议
        self._generate_recommendations(plan, dify_dsl)
        
        self.plan = plan
        return plan
    
    def _check_node(self, node: Dict, all_nodes: List[Dict], edges: List[Dict]) -> List[NodeIssue]:
        """检查单个节点的兼容性"""
        issues = []
        
        node_id = node.get('id')
        node_data = node.get('data', {})
        node_type = node_data.get('type')
        node_title = node_data.get('title', node_id)
        
        # 1. 检查是否是不支持的节点类型（如 variable-assigner）
        if node_type in self.UNSUPPORTED_NODES:
            issues.append(NodeIssue(
                node_id=node_id,
                node_type=node_type,
                node_title=node_title,
                level=CompatibilityLevel.NOT_SUPPORTED,
                issue_type='unsupported_node',
                description=f'{node_type} 节点不支持：{self.UNSUPPORTED_NODES[node_type]}',
                suggestion='将转换为 pass 节点，需要在 AIStudio 中手动实现相应功能或使用 assigner 节点替代',
                details={
                    'node_type': node_type,
                    'reason': self.UNSUPPORTED_NODES[node_type],
                    'convert_to': 'pass'
                }
            ))
        
        # 2. 检查是否是工具节点
        if node_type == 'tool':
            tool_name = node_data.get('tool_name', '')
            provider_type = node_data.get('provider_type', '')
            provider_id = node_data.get('provider_id', '')
            plugin_id = node_data.get('plugin_id', '')
            provider_name = node_data.get('provider_name', '')
            tool_identifier = f"{provider_id}/{tool_name}" if provider_id else tool_name
            
            # 如果节点没有 plugin_id 字段，从 provider_name 或 provider_id 中提取
            # provider_name 格式：organization/plugin_name/provider_name
            # plugin_id 格式：organization/plugin_name
            if not plugin_id and provider_name and '/' in provider_name:
                parts = provider_name.split('/')
                if len(parts) >= 2:
                    plugin_id = '/'.join(parts[:2])
            
            # 获取友好的工具描述
            tool_display_name = self.COMMON_TOOLS.get(tool_name, tool_name)
            
            # 情况 1: MCP 工具（provider_type=mcp）
            if provider_type == 'mcp':
                issues.append(NodeIssue(
                    node_id=node_id,
                    node_type=node_type,
                    node_title=node_title,
                    level=CompatibilityLevel.COMPATIBLE,
                    issue_type='mcp_tool',
                    description=f'MCP 工具节点 "{tool_display_name}" 可以直接转换',
                    suggestion='MCP 工具节点保留为 tool 节点，provider_type 转换为 mcpTool',
                    details={
                        'tool_name': tool_name,
                        'provider_id': provider_id,
                        'provider_type': 'mcp',
                        'convert_to': 'tool'
                    }
                ))
            
            # 情况 2: 插件工具（provider_type=builtin 且 plugin_id 存在且在 plugin_map 中）
            elif provider_type == 'builtin' and plugin_id and plugin_id in self.plugin_map:
                plugin_info = self.plugin_map[plugin_id]
                toolset_name = plugin_info.get_toolset_name()
                
                issues.append(NodeIssue(
                    node_id=node_id,
                    node_type=node_type,
                    node_title=node_title,
                    level=CompatibilityLevel.NEEDS_CONFIG,
                    issue_type='plugin_tool',
                    description=f'插件工具节点 "{tool_display_name}" 需要安装 Toolset',
                    suggestion=f'转换后需要安装 Toolset "{toolset_name}"，前端会自动处理',
                    details={
                        'tool_name': tool_name,
                        'provider_id': provider_id,
                        'plugin_id': plugin_id,
                        'toolset_name': toolset_name,
                        'convert_to': 'tool'
                    }
                ))
            
            # 情况 3: Dify 内置工具（provider_type=builtin 但 plugin_id 为 null）
            elif provider_type == 'builtin' and not plugin_id:
                issues.append(NodeIssue(
                    node_id=node_id,
                    node_type=node_type,
                    node_title=node_title,
                    level=CompatibilityLevel.NEEDS_CONFIG,
                    issue_type='builtin_tool',
                    description=f'Dify 内置工具 "{tool_display_name}" 保留为 tool 节点',
                    suggestion=f'工具节点保留，但无法安装 Toolset（plugin_id 为空），需要在 AIStudio 中手动配置',
                    details={
                        'tool_name': tool_name,
                        'provider_id': provider_id,
                        'tool_identifier': tool_identifier,
                        'convert_to': 'tool'  # 保留为 tool 节点
                    }
                ))
            
            # 情况 4: 插件不在 dependencies 中
            elif provider_type == 'builtin' and plugin_id:
                issues.append(NodeIssue(
                    node_id=node_id,
                    node_type=node_type,
                    node_title=node_title,
                    level=CompatibilityLevel.NEEDS_CONVERSION,
                    issue_type='missing_plugin',
                    description=f'插件工具 "{tool_display_name}" 缺少依赖声明',
                    suggestion='插件不在 dependencies 中，将转换为 pass 节点',
                    details={
                        'tool_name': tool_name,
                        'provider_id': provider_id,
                        'plugin_id': plugin_id,
                        'convert_to': 'pass'
                    }
                ))
            
            # 情况 5: 其他类型的工具
            else:
                issues.append(NodeIssue(
                    node_id=node_id,
                    node_type=node_type,
                    node_title=node_title,
                    level=CompatibilityLevel.NEEDS_CONVERSION,
                    issue_type='unsupported_tool',
                    description=f'工具节点 "{tool_display_name}" ({tool_identifier}) 在 AIStudio 中不支持',
                    suggestion='将转换为 pass 节点，需要在 AIStudio 中配置对应的函数计算服务',
                    details={
                        'tool_name': tool_name,
                        'provider_id': provider_id,
                        'tool_identifier': tool_identifier,
                        'convert_to': 'pass'
                    }
                ))
        
        # 3. 检查 LLM 节点
        elif node_type == 'llm':
            model_info = node_data.get('model', {})
            provider = model_info.get('provider', '')
            model_name = model_info.get('name', '')
            
            issues.append(NodeIssue(
                node_id=node_id,
                node_type=node_type,
                node_title=node_title,
                level=CompatibilityLevel.NEEDS_CONFIG,
                issue_type='model_config',
                description=f'LLM 节点使用模型 "{model_name}"，供应商 "{provider}"',
                suggestion='需要在 AIStudio 中配置对应的模型供应商',
                details={
                    'provider': provider,
                    'model_name': model_name,
                    'prompt_template': len(node_data.get('prompt_template', []))
                }
            ))
        
        # 4. 检查知识库检索节点
        elif node_type == 'knowledge-retrieval':
            dataset_ids = node_data.get('dataset_ids', [])
            
            issues.append(NodeIssue(
                node_id=node_id,
                node_type=node_type,
                node_title=node_title,
                level=CompatibilityLevel.NEEDS_CONFIG,
                issue_type='knowledge_base',
                description=f'知识库检索节点引用了 {len(dataset_ids)} 个知识库',
                suggestion='需要在 AIStudio 中重新配置知识库',
                details={
                    'dataset_count': len(dataset_ids),
                    'dataset_ids': dataset_ids
                }
            ))
        
        # 5. 检查 HTTP 请求节点
        elif node_type == 'http-request':
            method = node_data.get('method', 'GET')
            url = node_data.get('url', '')
            
            issues.append(NodeIssue(
                node_id=node_id,
                node_type=node_type,
                node_title=node_title,
                level=CompatibilityLevel.NEEDS_CONFIG,
                issue_type='http_request',
                description=f'HTTP 请求节点: {method} {url}',
                suggestion='需要验证 API 端点在 AIStudio 中是否可访问',
                details={
                    'method': method,
                    'url': url,
                    'authorization': node_data.get('authorization', {})
                }
            ))
        
        # 6. 检查Agent节点
        elif node_type == 'agent':
            # 检查agent中的tools
            agent_params = node_data.get('agent_parameters', {})
            tools_param = agent_params.get('tools', {})
            
            if tools_param.get('type') == 'constant':
                tools = tools_param.get('value', [])
                enabled_tools = [t for t in tools if t.get('enabled', True)]
                
                if enabled_tools:
                    issues.append(NodeIssue(
                        node_id=node_id,
                        node_type=node_type,
                        node_title=node_title,
                        level=CompatibilityLevel.NEEDS_CONFIG,
                        issue_type='agent_tools',
                        description=f'Agent节点包含 {len(enabled_tools)} 个工具',
                        suggestion='转换时会忽略所有工具，需要在AIStudio中手动配置MCP工具',
                        details={
                            'tools_count': len(enabled_tools),
                            'tool_names': [t.get('tool_name', '') for t in enabled_tools]
                        }
                    ))
        
        # 7. 检查变量引用
        self._check_variable_references(node, issues)
        
        return issues
    
    def _check_variable_references(self, node: Dict, issues: List[NodeIssue]):
        """检查节点中的变量引用"""
        node_id = node.get('id')
        node_data = node.get('data', {})
        node_type = node_data.get('type')
        node_title = node_data.get('title', node_id)
        
        # 收集所有可能包含变量引用的字段
        fields_to_check = []
        
        if node_type == 'llm':
            # 检查 prompt_template
            for prompt in node_data.get('prompt_template', []):
                fields_to_check.append(prompt.get('text', ''))
        
        elif node_type == 'code':
            fields_to_check.append(node_data.get('code', ''))
        
        elif node_type == 'answer':
            fields_to_check.append(node_data.get('answer', ''))
        
        # 简单检查是否包含变量引用语法
        for field in fields_to_check:
            if '{{' in str(field) and '}}' in str(field):
                # 包含变量引用，添加提示
                if not any(i.issue_type == 'variable_reference' for i in issues):
                    issues.append(NodeIssue(
                        node_id=node_id,
                        node_type=node_type,
                        node_title=node_title,
                        level=CompatibilityLevel.COMPATIBLE,
                        issue_type='variable_reference',
                        description='节点包含变量引用',
                        suggestion='变量引用语法保持不变，转换后仍然有效',
                        details={'has_variables': True}
                    ))
                break
    
    def _generate_recommendations(self, plan: ConversionPlan, dify_dsl: Dict):
        """生成转换建议"""
        
        # 如果有不支持的节点类型（如 variable-assigner）
        unsupported_issues = [i for i in plan.issues if i.issue_type == 'unsupported_node']
        if unsupported_issues:
            plan.recommendations.append(
                f"❌ 发现 {len(unsupported_issues)} 个不支持的节点类型，将转换为 pass 节点"
            )
            for issue in unsupported_issues:
                plan.recommendations.append(
                    f"   - {issue.node_title} ({issue.node_type}): {issue.details.get('reason', '')}"
                )
        
        # 如果有需要转换的工具节点
        tool_issues = [i for i in plan.issues if i.issue_type == 'unsupported_tool']
        if tool_issues:
            plan.recommendations.append(
                f"⚠️  发现 {len(tool_issues)} 个工具节点（AIStudio 不支持 Dify 工具节点），将转换为 pass 节点"
            )
            plan.recommendations.append(
                "   转换后需要在 AIStudio 中创建对应的函数计算服务来替代这些工具"
            )
        
        # 如果有需要配置的 LLM 节点
        llm_issues = [i for i in plan.issues if i.node_type == 'llm']
        if llm_issues:
            plan.recommendations.append(
                f"⚠️  发现 {len(llm_issues)} 个 LLM 节点需要配置模型供应商"
            )
            plan.recommendations.append(
                "   请在 AIStudio 中配置对应的模型和 API Key"
            )
        
        # 如果有知识库节点
        kb_issues = [i for i in plan.issues if i.node_type == 'knowledge-retrieval']
        if kb_issues:
            plan.recommendations.append(
                f"⚠️  发现 {len(kb_issues)} 个知识库检索节点"
            )
            plan.recommendations.append(
                "   需要在 AIStudio 中重新导入和配置知识库"
            )
        
        # 总体建议
        if plan.nodes_need_config > 0 or plan.nodes_need_conversion > 0:
            plan.recommendations.append(
                "\n💡 建议: 转换后在 AIStudio 中测试工作流，逐个验证节点配置"
            )
    
    def print_plan(self, plan: ConversionPlan):
        """打印转换计划"""
        print("\n" + "=" * 70)
        print("📋 Dify DSL 兼容性分析报告")
        print("=" * 70)
        
        # 统计信息
        print(f"\n📊 节点统计:")
        print(f"   总节点数: {plan.total_nodes}")
        print(f"   ✅ 完全兼容: {plan.compatible_nodes}")
        print(f"   ⚙️  需要配置: {plan.nodes_need_config}")
        print(f"   🔄 需要转换: {plan.nodes_need_conversion}")
        print(f"   ❌ 不支持: {plan.unsupported_nodes}")
        
        # 按级别分组显示问题
        if plan.issues:
            print(f"\n🔍 详细分析 ({len(plan.issues)} 个问题):")
            
            # 需要转换的节点
            conversion_issues = [i for i in plan.issues if i.level == CompatibilityLevel.NEEDS_CONVERSION]
            if conversion_issues:
                print(f"\n  🔄 需要转换的节点 ({len(conversion_issues)}):")
                for issue in conversion_issues:
                    print(f"     • {issue.node_title} (ID: {issue.node_id})")
                    print(f"       类型: {issue.node_type}")
                    print(f"       问题: {issue.description}")
                    print(f"       建议: {issue.suggestion}")
                    if issue.details.get('convert_to'):
                        print(f"       转换为: {issue.details['convert_to']} 节点")
                    print()
            
            # 需要配置的节点
            config_issues = [i for i in plan.issues if i.level == CompatibilityLevel.NEEDS_CONFIG]
            if config_issues:
                print(f"  ⚙️  需要配置的节点 ({len(config_issues)}):")
                for issue in config_issues:
                    print(f"     • {issue.node_title} (ID: {issue.node_id})")
                    print(f"       类型: {issue.node_type}")
                    print(f"       问题: {issue.description}")
                    print(f"       建议: {issue.suggestion}")
                    print()
        
        # 建议
        if plan.recommendations:
            print(f"\n💡 转换建议:")
            for rec in plan.recommendations:
                print(f"   {rec}")
        
        print("\n" + "=" * 70)
        
        # 总结
        if plan.nodes_need_conversion == 0 and plan.nodes_need_config == 0:
            print("✅ 所有节点完全兼容，可以直接转换")
        elif plan.nodes_need_conversion > 0:
            print("⚠️  包含不兼容节点，转换后需要手动调整")
        else:
            print("✅ 可以转换，但需要在 AIStudio 中配置部分节点")
        
        print("=" * 70 + "\n")
    
    def export_plan_json(self, plan: ConversionPlan) -> Dict:
        """导出转换计划为 JSON"""
        return {
            'summary': {
                'totalNodes': plan.total_nodes,
                'compatibleNodes': plan.compatible_nodes,
                'nodesNeedConfig': plan.nodes_need_config,
                'nodesNeedConversion': plan.nodes_need_conversion,
                'unsupportedNodes': plan.unsupported_nodes
            },
            'issues': [
                {
                    'nodeId': issue.node_id,
                    'nodeType': issue.node_type,
                    'nodeTitle': issue.node_title,
                    'level': issue.level.value,
                    'issueType': issue.issue_type,
                    'description': issue.description,
                    'suggestion': issue.suggestion,
                    'details': issue.details
                }
                for issue in plan.issues
            ],
            'recommendations': plan.recommendations
        }


def main():
    """示例用法"""
    import yaml
    import sys
    
    if len(sys.argv) < 2:
        print("用法: python dsl_compatibility_checker.py <dify_dsl_file.yaml>")
        sys.exit(1)
    
    dsl_file = sys.argv[1]
    
    # 读取 Dify DSL
    with open(dsl_file, 'r', encoding='utf-8') as f:
        dify_dsl = yaml.safe_load(f)
    
    # 检查兼容性
    checker = DifySLCompatibilityChecker()
    plan = checker.check_compatibility(dify_dsl)
    
    # 打印计划
    checker.print_plan(plan)


if __name__ == '__main__':
    main()

