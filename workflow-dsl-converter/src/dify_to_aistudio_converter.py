#!/usr/bin/env python3
"""
Dify DSL to AIStudio DSL Converter

核心转换逻辑：
1. 识别Dify中的并行模式（一个节点连接到多个节点）
2. 创建AIStudio的parallel容器节点
3. 重新组织节点层级和坐标
4. 转换边的连接关系
5. 检查节点兼容性并进行必要的转换
"""

import yaml
import json
import math
from typing import Dict, List, Set, Tuple, Any, Optional
from dataclasses import dataclass, field
from collections import defaultdict
import copy

# 导入兼容性检查器
try:
    from dsl_compatibility_checker import DifySLCompatibilityChecker, CompatibilityLevel
except ImportError:
    print("⚠️  警告: 无法导入兼容性检查器，将跳过兼容性检查")
    DifySLCompatibilityChecker = None
    CompatibilityLevel = None

# 导入插件处理模块
try:
    from plugin_extractor import PluginExtractor, PluginInfo
    from toolset_generator import ToolsetGenerator
except ImportError:
    print("⚠️  警告: 无法导入插件处理模块")
    PluginExtractor = None
    ToolsetGenerator = None


@dataclass
class ParallelBranch:
    """并行分支信息"""
    start_node_id: str  # 分支起始节点ID
    nodes: Set[str] = field(default_factory=set)  # 分支包含的所有节点
    edges: List[Dict] = field(default_factory=list)  # 分支内的边


@dataclass
class ParallelRegion:
    """并行区域信息"""
    id: str  # parallel节点ID
    trigger_node: str  # 触发并行的节点
    source_handle: str = 'source'  # 触发并行的sourceHandle（用于条件分支）
    branches: List[ParallelBranch] = field(default_factory=list)
    all_nodes: Set[str] = field(default_factory=set)  # 区域内所有节点
    exit_nodes: Set[str] = field(default_factory=set)  # 并行区域的出口节点
    merge_nodes: Set[str] = field(default_factory=set)  # 并行分支的汇聚节点（外部节点）


class DifyToAIStudioConverter:
    """Dify DSL到AIStudio DSL的转换器"""
    
    def __init__(self, enable_compatibility_check=True):
        self.dify_dsl = None
        self.aistudio_dsl = None
        self.node_map = {}  # 节点ID映射
        self.parallel_regions = []  # 并行区域列表
        self.node_to_parallel = {}  # 节点到所属parallel的映射
        self.enable_compatibility_check = enable_compatibility_check and DifySLCompatibilityChecker is not None
        self.compatibility_checker = DifySLCompatibilityChecker() if self.enable_compatibility_check else None
        self.conversion_plan = None  # 兼容性检查计划
        self.nodes_to_convert = {}  # 需要转换的节点
        self.loop_starts_to_skip = set()  # 需要跳过的loop子节点（包括loop-start和其他内部节点）
        
        # 插件处理相关
        self.plugin_extractor = PluginExtractor() if PluginExtractor else None
        self.toolset_generator = ToolsetGenerator() if ToolsetGenerator else None
        self.plugin_map = {}  # {plugin_id: PluginInfo}
        self.toolset_map = {}  # {toolset_name: plugin_id}
        self.plugin_errors = []  # 无法转换的插件错误列表
        self.toolset_installations = []  # 需要安装的 Toolset 配置列表
        
    def convert(self, dify_yaml_path: str, output_path: str = None) -> Dict:
        """
        转换Dify DSL到AIStudio DSL
        
        Args:
            dify_yaml_path: Dify DSL文件路径
            output_path: 输出文件路径（可选）
            
        Returns:
            转换后的AIStudio DSL字典
        """
        # 1. 加载Dify DSL
        with open(dify_yaml_path, 'r', encoding='utf-8') as f:
            self.dify_dsl = yaml.safe_load(f)
        
        # 2. 兼容性检查（可选）
        if self.enable_compatibility_check:
            print("\n🔍 正在检查 DSL 兼容性...")
            self.conversion_plan = self.compatibility_checker.check_compatibility(self.dify_dsl)
            self.compatibility_checker.print_plan(self.conversion_plan)
            
            # 收集需要转换的节点
            for issue in self.conversion_plan.issues:
                if issue.level == CompatibilityLevel.NEEDS_CONVERSION:
                    self.nodes_to_convert[issue.node_id] = issue
            
            # 询问用户是否继续
            if self.conversion_plan.nodes_need_conversion > 0 or self.conversion_plan.nodes_need_config > 0:
                print(f"\n⚠️  检测到 {self.conversion_plan.nodes_need_conversion + self.conversion_plan.nodes_need_config} 个需要注意的节点")
                print("   转换将继续，但建议仔细检查输出结果\n")
        
        # 3. 保存conversation_variables以便assigner节点推断类型
        self.conversation_variables = self.dify_dsl.get('workflow', {}).get('conversation_variables', [])
        
        # 4. 提取插件信息并生成 Toolset 配置
        if self.plugin_extractor and self.toolset_generator:
            print("\n🔌 正在提取插件信息...")
            self.plugin_map = self.plugin_extractor.extract_plugins(self.dify_dsl)
            
            if self.plugin_map:
                print(f"   发现 {len(self.plugin_map)} 个插件")
                for plugin_id in self.plugin_map:
                    print(f"   - {plugin_id}")
                
                print("\n🛠️  正在生成 Toolset 配置...")
                self.toolset_installations, plugin_gen_errors = self.toolset_generator.generate_all(self.plugin_map)
                self.plugin_errors.extend(plugin_gen_errors)
                
                if self.toolset_installations:
                    print(f"   生成 {len(self.toolset_installations)} 个 Toolset 配置")
                if self.plugin_errors:
                    print(f"   ⚠️  {len(self.plugin_errors)} 个插件生成失败")
            else:
                print("   未发现插件依赖")
        
        # 5. 初始化AIStudio DSL结构
        self._init_aistudio_dsl()
        
        # 6. 分析并行模式
        self._analyze_parallel_patterns()
        
        # 7. 转换节点
        self._convert_nodes()
        
        # 8. 转换边
        self._convert_edges()
        
        # 9. 调整parallel容器后继节点的位置，避免被容器覆盖
        self._adjust_successor_positions()
        
        # 10. 添加结束节点（如果需要）
        self._add_end_node()
        
        # 11. 输出结果
        if output_path:
            with open(output_path, 'w', encoding='utf-8') as f:
                yaml.dump(self.aistudio_dsl, f, 
                         allow_unicode=True, 
                         default_flow_style=False,
                         sort_keys=False)
        
        return self.aistudio_dsl
    
    def get_toolset_installations(self) -> List[Dict]:
        """
        获取需要安装的 Toolset 配置列表
        
        Returns:
            Toolset 配置列表
        """
        return self.toolset_installations
    
    def get_plugin_errors(self) -> List[Dict]:
        """
        获取插件处理错误列表
        
        Returns:
            插件错误列表
        """
        return self.plugin_errors
    
    def _init_aistudio_dsl(self):
        """初始化AIStudio DSL基本结构"""
        self.aistudio_dsl = {
            'version': '0.0.1',
            'kind': 'workflow',
            'type': 'ai-studio',
            'app': self._convert_app_metadata(),
            'dependencies': [],
            'workflow': {
                'graph': {
                    'nodes': [],
                    'edges': [],
                    'viewport': {
                        'x': 0,
                        'y': 0,
                        'zoom': 0.7
                    }
                },
                'features': {},
                'environment_variables': self._convert_environment_variables(),
                'conversation_variables': self._convert_conversation_variables()
            }
        }
    
    def _convert_environment_variables(self) -> List[Dict]:
        """转换环境变量
        
        Dify 格式：
        workflow.environment_variables: [
            {
                "name": "VAR_NAME",      # ← 注意：Dify 使用 name 而非 key
                "value": any,            # ← 可能是 string/number/boolean
                "description": "desc",
                "id": "uuid",
                "value_type": "string|secret|number",
                "selector": ["env", "VAR_NAME"]
            }
        ]
        
        AIStudio 格式：转换为 {"key": str, "value": str, "description": str}
        注意：value 必须序列化为 JSON 字符串，前端会用 JSON.parse() 解析
        例如：1 → "1", "aaa" → "\"aaa\"", true → "true"
        """
        import json
        
        dify_workflow = self.dify_dsl.get('workflow', {})
        dify_env_vars = dify_workflow.get('environment_variables', [])
        
        if not isinstance(dify_env_vars, list):
            return []
        
        result = []
        for var in dify_env_vars:
            if not isinstance(var, dict):
                continue
            name = var.get('name', '').strip()
            if not name:  # 跳过空 name
                continue
            
            # 将 value 序列化为 JSON 字符串
            raw_value = var.get('value', '')
            try:
                value_str = json.dumps(raw_value, ensure_ascii=False)
            except (TypeError, ValueError):
                # 无法序列化的值，fallback 为空字符串的 JSON 表示
                value_str = '""'
            
            result.append({
                'key': name,  # 转换为 key 字段
                'value': value_str,  # JSON 字符串
                'description': var.get('description', '')
            })
        
        return result
    
    def _convert_app_metadata(self) -> Dict:
        """转换应用元数据"""
        dify_app = self.dify_dsl.get('app', {})
        return {
            'name': dify_app.get('name', 'converted-workflow'),
            'description': dify_app.get('description', ''),
            'mode': 'Express',  # AIStudio固定值
        }
    
    def _convert_conversation_variables(self) -> List[Dict]:
        """转换会话变量"""
        dify_vars = self.dify_dsl.get('workflow', {}).get('conversation_variables', [])
        aistudio_vars = []
        
        for var in dify_vars:
            # 转换value_type: integer -> number
            value_type = var['value_type']
            if value_type == 'integer':
                value_type = 'number'
            
            aistudio_vars.append({
                'id': var['id'],
                'name': var['name'],
                'value_type': value_type,
                'value': var['value'],
                'description': var.get('description', '')
            })
        
        return aistudio_vars
    
    def _analyze_parallel_patterns(self):
        """
        分析并行模式
        
        关键算法：
        1. 识别fanout模式：一个节点连接到多个节点（并行开始）
        2. 识别fanin模式：多个节点连接到一个节点（并行结束）
        3. 使用BFS/DFS追踪每个并行分支的完整路径
        """
        edges = self.dify_dsl.get('workflow', {}).get('graph', {}).get('edges', [])
        nodes = self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
        
        # 构建图结构
        outgoing = defaultdict(list)  # source -> [targets]
        incoming = defaultdict(list)  # target -> [sources]
        
        for edge in edges:
            source = edge['source']
            target = edge['target']
            outgoing[source].append(edge)
            incoming[target].append(edge)
        
        # 识别并行触发点（fanout: 一个节点连出多条边）
        # 需要区分并行执行和条件分支
        parallel_triggers = []
        for node_id, out_edges in outgoing.items():
            if len(out_edges) > 1:
                # 检查节点类型
                node = next((n for n in nodes if n.get('id') == node_id), None)
                node_type = node.get('data', {}).get('type') if node else None
                
                # 对于可能有条件分支的节点，需要检查sourceHandle
                # 只有同一个sourceHandle的多条边才是并行，不同sourceHandle是条件分支
                if node_type in ['llm', 'code', 'http-request', 'question-classifier', 'if-else']:
                    # 按sourceHandle分组
                    edges_by_handle = defaultdict(list)
                    for edge in out_edges:
                        # 标准化 sourceHandle：空字符串视为 'source'
                        source_handle = edge.get('sourceHandle', 'source')
                        if source_handle == '':
                            source_handle = 'source'
                        edges_by_handle[source_handle].append(edge)
                    
                    # 检查每个handle，如果某个handle有多条边，这是并行
                    for handle, handle_edges in edges_by_handle.items():
                        if len(handle_edges) > 1:
                            # 同一个handle的多条边 → 并行执行
                            # 保存 (node_id, sourceHandle, edges) 三元组
                            parallel_triggers.append((node_id, handle, handle_edges))
                else:
                    # 其他节点类型，多条边就是并行
                    parallel_triggers.append((node_id, 'source', out_edges))
        
        # 为每个并行触发点创建并行区域
        for trigger_node, source_handle, out_edges in parallel_triggers:
            # 根据 sourceHandle 生成并行容器ID和标题后缀
            # 对于 if-else 节点，使用 'if' 和 'else' 替代 'true' 和 'false'
            node = next((n for n in nodes if n.get('id') == trigger_node), None)
            node_type = node.get('data', {}).get('type') if node else None
            
            if node_type == 'if-else':
                if source_handle == 'true':
                    handle_suffix = 'if'
                elif source_handle == 'false':
                    handle_suffix = 'else'
                else:
                    # 处理 elseif 分支：查找 case_id 在 cases 数组中的索引
                    cases = node.get('data', {}).get('cases', [])
                    case_index = -1
                    for i, case in enumerate(cases):
                        if case.get('case_id') == source_handle or case.get('id') == source_handle:
                            case_index = i
                            break
                    
                    # 第一个 case 是 'true' (if)，从第二个开始是 elseif
                    # 所以 index=1 → elseif1, index=2 → elseif2, ...
                    if case_index > 0:
                        handle_suffix = f'elseif{case_index}'
                    else:
                        # 如果找不到，使用原 sourceHandle（截取前8位避免太长）
                        handle_suffix = source_handle[:8] if len(source_handle) > 8 else source_handle
            elif source_handle == 'source':
                handle_suffix = ''
            else:
                handle_suffix = source_handle
            
            # 生成并行容器ID
            if handle_suffix:
                region_id = f'{trigger_node}_{handle_suffix}_parallel'
            else:
                region_id = f'{trigger_node}_parallel'
            
            region = ParallelRegion(
                id=region_id,
                trigger_node=trigger_node,
                source_handle=source_handle
            )
            
            # 为每条分支创建branch并追踪节点
            for edge in out_edges:
                branch = ParallelBranch(start_node_id=edge['target'])
                self._trace_branch(edge['target'], branch, outgoing, incoming)
                region.branches.append(branch)
                region.all_nodes.update(branch.nodes)
            
            # 清理应该在parallel外部的节点（所有分支的全局汇聚点）
            self._cleanup_region_nodes(region, incoming)
            
            # 识别并行区域的出口节点（fanin）
            self._identify_exit_nodes(region, outgoing, incoming)
            
            self.parallel_regions.append(region)
        
        # 在所有并行区域创建完成后，识别汇聚节点
        # （因为需要考虑嵌套并行区域的汇聚节点）
        # 反向遍历，确保嵌套的并行区域先被处理
        for region in reversed(self.parallel_regions):
            self._identify_merge_nodes(region, outgoing, incoming)
        
        print(f"识别到 {len(self.parallel_regions)} 个并行区域")
    
    def _is_parallel_trigger(self, node_id: str, outgoing: Dict, nodes: List[Dict]) -> bool:
        """
        检查节点是否是并行触发点
        需要考虑条件分支节点（如 code, llm 等）的特殊情况
        """
        out_edges = outgoing.get(node_id, [])
        if len(out_edges) <= 1:
            return False
        
        # 获取节点类型
        node = next((n for n in nodes if n.get('id') == node_id), None)
        node_type = node.get('data', {}).get('type') if node else None
        
        # 对于可能有条件分支的节点，检查 sourceHandle
        if node_type in ['llm', 'code', 'http-request', 'question-classifier', 'if-else']:
            # 按 sourceHandle 分组
            edges_by_handle = defaultdict(list)
            for edge in out_edges:
                # 标准化 sourceHandle：空字符串视为 'source'
                source_handle = edge.get('sourceHandle', 'source')
                if source_handle == '':
                    source_handle = 'source'
                edges_by_handle[source_handle].append(edge)
            
            # 检查是否有某个 handle 有多条边（并行）
            for handle_edges in edges_by_handle.values():
                if len(handle_edges) > 1:
                    return True
            return False
        
        # 其他节点类型，多条边就是并行
        return True
    
    def _cleanup_region_nodes(self, region: ParallelRegion, incoming: Dict):
        """
        清理parallel region中不应该包含的节点
        
        规则：
        - 如果一个节点被所有分支访问，并且它有多个输入边，
          那么它是全局汇聚点，应该从region中移除（放到parallel外部）
        - 汇聚点之后的节点（只能通过汇聚点到达的节点）也应该被移除
        - 如果一个节点只被部分分支访问，说明它是分支内汇聚点，应该保留在region内部
        """
        # 获取所有边（用于构建图）
        edges = self.dify_dsl.get('workflow', {}).get('graph', {}).get('edges', [])
        outgoing = defaultdict(list)
        for edge in edges:
            outgoing[edge['source']].append(edge)
        
        # 统计每个节点被多少个分支包含
        node_branch_count = {}
        for node_id in region.all_nodes:
            count = sum(1 for branch in region.branches if node_id in branch.nodes)
            node_branch_count[node_id] = count
        
        # 多轮迭代，直到没有新的节点被移除
        nodes_to_remove = set()
        changed = True
        while changed:
            changed = False
            for node_id in region.all_nodes:
                # 跳过已经标记移除的节点
                if node_id in nodes_to_remove:
                    continue
                
                # 跳过触发节点
                if node_id == region.trigger_node:
                    continue
                
                # 规则1：如果被所有分支包含，并且有多个输入边，说明是全局汇聚点
                if node_branch_count[node_id] == len(region.branches):
                    in_edges = incoming.get(node_id, [])
                    if len(in_edges) > 1:
                        nodes_to_remove.add(node_id)
                        changed = True
                        continue
                
                # 规则2：如果被所有分支包含，并且它的所有输入都来自已移除的节点，
                # 说明它只能通过汇聚点到达，也应该被移除
                if node_branch_count[node_id] == len(region.branches):
                    in_edges = incoming.get(node_id, [])
                    if in_edges:  # 有输入边
                        all_inputs_removed = all(e['source'] in nodes_to_remove 
                                                for e in in_edges)
                        if all_inputs_removed:
                            nodes_to_remove.add(node_id)
                            changed = True
                            continue
        
        # 从region和所有分支中移除这些节点
        for node_id in nodes_to_remove:
            region.all_nodes.discard(node_id)
            for branch in region.branches:
                branch.nodes.discard(node_id)
    
    def _trace_branch(self, start_node: str, branch: ParallelBranch, 
                     outgoing: Dict, incoming: Dict, visited: Set[str] = None):
        """
        追踪并行分支的所有节点
        使用DFS遍历，直到遇到：
        1. 没有后续节点
        2. 遇到另一个并行触发点
        
        注意：不在这里检查汇聚点，因为：
        - 部分分支的汇聚点应该在parallel内部（继续追踪）
        - 所有分支的汇聚点应该在parallel外部
        - 这个判断需要在所有分支都追踪完成后才能做出
        """
        if visited is None:
            visited = set()
        
        if start_node in visited:
            return
        
        visited.add(start_node)
        branch.nodes.add(start_node)
        
        # 获取所有节点列表（用于检查节点类型）
        nodes = self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
        
        # 如果当前节点是并行触发点，不追踪其输出边（它们属于另一个并行区域）
        if self._is_parallel_trigger(start_node, outgoing, nodes):
            return
        
        # 继续追踪后续节点
        for edge in outgoing.get(start_node, []):
            next_node = edge['target']
            branch.edges.append(edge)
            
            # 如果后续节点也是并行触发点，停止
            if self._is_parallel_trigger(next_node, outgoing, nodes):
                branch.nodes.add(next_node)
                continue
            
            self._trace_branch(next_node, branch, outgoing, incoming, visited)
    
    def _identify_exit_nodes(self, region: ParallelRegion, 
                            outgoing: Dict, incoming: Dict):
        """
        识别并行区域的出口节点
        出口节点特征：
        1. 在region内
        2. 连接到region外的节点
        """
        for node in region.all_nodes:
            for edge in outgoing.get(node, []):
                target = edge['target']
                if target not in region.all_nodes:
                    region.exit_nodes.add(node)
    
    def _identify_merge_nodes(self, region: ParallelRegion, 
                             outgoing: Dict, incoming: Dict):
        """
        识别并行分支的汇聚节点
        汇聚节点特征：
        1. 不在并行区域内部（不在all_nodes中）
        2. 多个分支内的节点都有边连接到它
        
        特殊情况：如果分支中有嵌套并行触发节点，需要考虑嵌套并行的汇聚节点
        """
        # 收集所有从并行区域内连到外部的目标节点
        external_targets = defaultdict(int)  # target -> count of branches connecting to it
        branch_to_external = defaultdict(set)  # branch_idx -> set of external targets
        
        for branch_idx, branch in enumerate(region.branches):
            branch_external_targets = set()
            
            for node in branch.nodes:
                # 检查这个节点是否是另一个并行区域的触发节点
                nested_region = None
                for r in self.parallel_regions:
                    if r.trigger_node == node and r.id != region.id:
                        nested_region = r
                        break
                
                if nested_region:
                    # 如果是嵌套并行的触发节点，将嵌套并行的汇聚节点也视为这个分支的目标
                    branch_external_targets.update(nested_region.merge_nodes)
                else:
                    # 否则，检查这个节点的出边
                    for edge in outgoing.get(node, []):
                        target = edge['target']
                        if target not in region.all_nodes:
                            branch_external_targets.add(target)
            
            # 更新统计
            for target in branch_external_targets:
                external_targets[target] += 1
                branch_to_external[branch_idx].add(target)
        
        # 如果一个外部节点被多个分支连接，它就是汇聚节点
        for target, count in external_targets.items():
            if count > 1:
                region.merge_nodes.add(target)
    
    def _convert_nodes(self):
        """
        转换节点
        
        处理逻辑：
        1. 对于非并行节点：直接转换
        2. 对于并行区域：
           a. 创建parallel容器节点
           b. 创建parallel-start节点
           c. 转换内部节点并设置parentId
           d. 调整坐标系统
        3. 跳过loop的所有子节点，当loop被转换为pass时
        """
        dify_nodes = self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
        aistudio_nodes = []
        
        # 标记哪些节点属于并行区域
        for region in self.parallel_regions:
            for node_id in region.all_nodes:
                self.node_to_parallel[node_id] = region
        
        # loop节点现在已经支持转换，不再需要删除子节点
        # 保留空集合以避免影响其他代码
        self.loop_starts_to_skip = set()
        
        # 转换非并行节点
        for node in dify_nodes:
            node_id = node['id']
            
            # 跳过被删除的loop子节点
            if node_id in self.loop_starts_to_skip:
                continue
            
            if node_id not in self.node_to_parallel:
                # 非并行节点，直接转换
                converted = self._convert_single_node(node)
                aistudio_nodes.append(converted)
        
        # 创建并行区域
        # 首先创建所有并行区域，然后再设置嵌套关系
        parallel_nodes_map = {}  # region_id -> (parallel_node, children_nodes)
        
        for region in self.parallel_regions:
            parallel_node, parallel_children = self._create_parallel_region(region, dify_nodes)
            parallel_nodes_map[region.id] = (parallel_node, parallel_children)
        
        # 设置嵌套并行容器的parentId
        for region in self.parallel_regions:
            # 检查这个region的trigger节点是否在另一个region内
            for other_region in self.parallel_regions:
                if other_region.id != region.id and region.trigger_node in other_region.all_nodes:
                    # region是other_region的嵌套并行
                    parallel_node, parallel_children = parallel_nodes_map[region.id]
                    parent_parallel_node, _ = parallel_nodes_map[other_region.id]
                    
                    # 找到trigger_node所属的分支的parallel_start_id
                    trigger_parallel_start_id = None
                    for branch_info in parent_parallel_node['data']['_parallelChildren']:
                        if region.trigger_node in branch_info['parallelChildren']:
                            trigger_parallel_start_id = branch_info['parallelStartNodeId']
                            break
                    
                    # 设置嵌套并行容器的元数据
                    parallel_node['parentId'] = other_region.id
                    parallel_node['data']['isInParallel'] = True
                    parallel_node['data']['parallel_id'] = other_region.id
                    # 嵌套parallel容器需要更高的zIndex才能显示在父容器之上
                    parallel_node['zIndex'] = 1003
                    if trigger_parallel_start_id:
                        parallel_node['data']['parallel_start_id'] = trigger_parallel_start_id
                    
                    # 将嵌套parallel节点添加到父region的_children列表
                    if region.id not in parent_parallel_node['data']['_children']:
                        parent_parallel_node['data']['_children'].append(region.id)
                    
                    # 将嵌套parallel节点内部的parallel-start节点也添加到父容器的_children
                    # 这些parallel-start节点来自嵌套并行容器的_children
                    nested_children = parallel_node['data']['_children']
                    for child_id in nested_children:
                        # 如果是parallel-start节点（包含'start'且不是主start）
                        if 'start' in child_id and child_id != parallel_node['data']['start_node_id']:
                            if child_id not in parent_parallel_node['data']['_children']:
                                parent_parallel_node['data']['_children'].append(child_id)
                            # 在父容器的_parallelChildren中添加这个parallel-start节点作为空分支
                            start_exists = any(
                                b['parallelStartNodeId'] == child_id 
                                for b in parent_parallel_node['data']['_parallelChildren']
                            )
                            if not start_exists:
                                parent_parallel_node['data']['_parallelChildren'].append({
                                    'parallelStartNodeId': child_id,
                                    'parallelChildren': []
                                })
                    
                    # 将嵌套parallel节点添加到触发节点所在分支的parallelChildren
                    for branch_info in parent_parallel_node['data']['_parallelChildren']:
                        if region.trigger_node in branch_info['parallelChildren']:
                            if region.id not in branch_info['parallelChildren']:
                                branch_info['parallelChildren'].append(region.id)
                            break
                    
                    # 自适应布局算法：调整嵌套parallel的位置
                    # 嵌套容器应该放在父容器内所有其他子节点的右侧，避免覆盖
                    TOP_PADDING = 68
                    nested_abs_pos = parallel_node['position']
                    
                    # 找到trigger节点
                    trigger_node = None
                    parent_children = parallel_nodes_map[other_region.id][1]
                    for child_node in parent_children:
                        if child_node['id'] == region.trigger_node:
                            trigger_node = child_node
                            break
                    
                    if trigger_node:
                        trigger_relative_y = trigger_node['position'].get('y', TOP_PADDING)
                        
                        # 自适应布局：计算父容器内所有非嵌套容器子节点的最大右边界
                        # 这样可以确保嵌套容器不会覆盖任何其他分支的节点
                        max_sibling_right = 0
                        for child in parent_children:
                            # 排除以下节点：
                            # 1. parallel-start 节点（虚拟节点）
                            # 2. 其他嵌套并行容器（它们会被单独处理）
                            # 3. 当前嵌套容器自己
                            child_type = child.get('data', {}).get('type', '')
                            if child_type == 'parallel-start':
                                continue
                            if child_type == 'parallel' and child['id'] != region.id:
                                continue
                            if child['id'] == region.id:
                                continue
                            
                            # 计算该子节点的右边界
                            child_x = child['position'].get('x', 0)
                            child_width = child.get('width', 244)
                            child_right = child_x + child_width
                            max_sibling_right = max(max_sibling_right, child_right)
                        
                        # 嵌套容器的X位置 = max(trigger右侧, 所有兄弟节点最右边界) + 间距
                        # 使用160px间距（大于普通节点的60px）
                        trigger_relative_x = trigger_node['position'].get('x', 128)
                        trigger_width = trigger_node.get('width', 244)
                        trigger_right = trigger_relative_x + trigger_width
                        
                        # 选择较大的X坐标，确保不覆盖任何节点
                        base_x = max(trigger_right, max_sibling_right)
                        nested_x = base_x + 160
                        
                        parallel_node['position'] = {
                            'x': nested_x,
                            'y': trigger_relative_y
                        }
                        # 记录原始触发Y位置，用于后续排序
                        parallel_node['_original_trigger_y'] = trigger_relative_y
                        
                        print(f"  ℹ️  自适应布局: {parallel_node['data']['title']}")
                        print(f"     trigger右边界: {trigger_right:.1f}")
                        print(f"     兄弟节点最右边界: {max_sibling_right:.1f}")
                        print(f"     嵌套容器X位置: {nested_x:.1f}")
                    else:
                        # fallback：使用原来的计算方式
                        LEFT_PADDING = 128
                        parent_pos = parent_parallel_node['position']
                        parallel_node['position'] = {
                            'x': nested_abs_pos['x'] - parent_pos['x'] + LEFT_PADDING,
                            'y': TOP_PADDING
                        }
                        parallel_node['_original_trigger_y'] = TOP_PADDING
                    
                    parallel_node['positionAbsolute'] = nested_abs_pos
                    
                    # 重新计算父容器的尺寸，因为嵌套容器的位置变化了
                    # 需要确保父容器能装下所有子节点（包括调整后的嵌套容器）
                    parent_children = parallel_nodes_map[other_region.id][1]
                    max_right = 0
                    max_bottom = 0
                    for child in parent_children:
                        # 排除parallel-start节点
                        if child['data'].get('type') != 'parallel-start':
                            child_right = child['position'].get('x', 0) + child.get('width', 244)
                            child_bottom = child['position'].get('y', 0) + child.get('height', 54)
                            max_right = max(max_right, child_right)
                            max_bottom = max(max_bottom, child_bottom)
                    
                    # 加上嵌套容器的位置（它也是父容器的子节点）
                    nested_right = parallel_node['position']['x'] + parallel_node['width']
                    nested_bottom = parallel_node['position']['y'] + parallel_node['height']
                    max_right = max(max_right, nested_right)
                    max_bottom = max(max_bottom, nested_bottom)
                    
                    # 父容器尺寸 = 内容最大边界 + padding
                    RIGHT_PADDING = 104
                    BOTTOM_PADDING = 100
                    new_width = max_right + RIGHT_PADDING
                    new_height = max_bottom + BOTTOM_PADDING
                    
                    parent_parallel_node['width'] = max(parent_parallel_node['width'], new_width)
                    parent_parallel_node['height'] = max(parent_parallel_node['height'], new_height)
                    # 同步更新data中的width和height
                    parent_parallel_node['data']['width'] = parent_parallel_node['width']
                    parent_parallel_node['data']['height'] = parent_parallel_node['height']
                    
                    break
        
        # 调整嵌套并行容器的Y位置，避免同一分支内的容器重叠
        # 按父容器分组嵌套容器
        nested_by_parent = {}
        for region in self.parallel_regions:
            parallel_node, _ = parallel_nodes_map[region.id]
            if 'parentId' in parallel_node:
                parent_id = parallel_node['parentId']
                if parent_id not in nested_by_parent:
                    nested_by_parent[parent_id] = []
                nested_by_parent[parent_id].append((region, parallel_node))
        
        # 对每个父容器，调整其嵌套容器的Y位置
        for parent_id, nested_list in nested_by_parent.items():
            if len(nested_list) > 1:
                # 按原始trigger Y位置排序（保持相对顺序）
                nested_list.sort(key=lambda x: x[1].get('_original_trigger_y', 0))
                
                # 逐个调整Y位置，确保不重叠
                current_y = nested_list[0][1]['position']['y']  # 第一个保持不变
                parent_pos = parallel_nodes_map[parent_id][0]['position']
                
                for i, (region, nested_node) in enumerate(nested_list):
                    if i == 0:
                        # 第一个嵌套容器保持原位
                        current_y = nested_node['position']['y']
                    else:
                        # 后续嵌套容器，Y位置 = 上一个容器的bottom + 60px间距
                        prev_nested_node = nested_list[i-1][1]
                        prev_bottom = prev_nested_node['position']['y'] + prev_nested_node['height']
                        current_y = prev_bottom + 60  # 60px间距
                        
                        # 更新嵌套容器的Y位置
                        nested_node['position']['y'] = current_y
                        nested_node['positionAbsolute']['y'] = parent_pos['y'] + current_y
                        
                        print(f"DEBUG: 调整嵌套容器 {nested_node['data']['title']} Y位置: {current_y}")
                    
                    # 清理临时字段
                    if '_original_trigger_y' in nested_node:
                        del nested_node['_original_trigger_y']
                
                # 重新计算父容器的高度，因为嵌套容器位置变化了
                parent_parallel_node, parent_children = parallel_nodes_map[parent_id]
                max_bottom = 0
                for child in parent_children:
                    if child['data'].get('type') != 'parallel-start':
                        child_bottom = child['position'].get('y', 0) + child.get('height', 54)
                        max_bottom = max(max_bottom, child_bottom)
                
                # 检查所有嵌套容器的bottom
                for region, nested_node in nested_list:
                    nested_bottom = nested_node['position']['y'] + nested_node['height']
                    max_bottom = max(max_bottom, nested_bottom)
                
                # 更新父容器高度
                BOTTOM_PADDING = 100
                new_height = max_bottom + BOTTOM_PADDING
                parent_parallel_node['height'] = max(parent_parallel_node['height'], new_height)
                parent_parallel_node['data']['height'] = parent_parallel_node['height']
                
                print(f"DEBUG: 更新父容器 {parent_parallel_node['data']['title']} 高度: {parent_parallel_node['height']}")
        
        # 在添加节点前，统一重新计算所有容器的尺寸
        # 这确保容器尺寸基于实际的节点相对位置（而不是Dify的绝对位置）
        for region_id, (parallel_node, parallel_children) in parallel_nodes_map.items():
            # 找出所有子节点的最大边界（排除parallel-start）
            max_right = 0
            max_bottom = 0
            
            for child_id in parallel_node['data'].get('_children', []):
                # 从parallel_children中查找子节点
                child = next((c for c in parallel_children if c['id'] == child_id), None)
                if not child:
                    # 如果是嵌套parallel容器，从parallel_nodes_map中查找
                    nested_data = parallel_nodes_map.get(child_id)
                    if nested_data:
                        child = nested_data[0]
                
                if child and child['data'].get('type') != 'parallel-start':
                    pos = child.get('position', {})
                    w = child.get('width', 244)
                    h = child.get('height', 54)
                    child_right = pos.get('x', 0) + w
                    child_bottom = pos.get('y', 0) + h
                    max_right = max(max_right, child_right)
                    max_bottom = max(max_bottom, child_bottom)
            
            # 容器尺寸 = 内容最大边界 + padding
            RIGHT_PADDING = 104
            BOTTOM_PADDING = 100
            
            if max_right > 0:  # 有子节点
                parallel_node['width'] = max_right + RIGHT_PADDING
                parallel_node['height'] = max_bottom + BOTTOM_PADDING
                # 同步到data
                parallel_node['data']['width'] = parallel_node['width']
                parallel_node['data']['height'] = parallel_node['height']
        
        # 设置迭代容器内的并行节点的parentId
        # 检查触发节点是否在迭代容器内
        for region in self.parallel_regions:
            parallel_node, parallel_children = parallel_nodes_map[region.id]
            
            # 如果这个并行节点还没有设置parentId（即不是嵌套在另一个并行容器内）
            if 'parentId' not in parallel_node:
                # 查找触发节点
                trigger_dify_node = next((n for n in dify_nodes if n['id'] == region.trigger_node), None)
                
                if trigger_dify_node and 'parentId' in trigger_dify_node:
                    # 触发节点有parentId，检查父节点类型
                    parent_id = trigger_dify_node['parentId']
                    parent_node = next((n for n in dify_nodes if n['id'] == parent_id), None)
                    
                    if parent_node:
                        parent_type = parent_node.get('data', {}).get('type')
                        
                        # 如果父节点是迭代容器（iteration），设置并行节点的parentId
                        if parent_type == 'iteration':
                            parallel_node['parentId'] = parent_id
                            parallel_node['data']['isInIteration'] = True
                            parallel_node['data']['iteration_id'] = parent_id
                            # 迭代内的parallel容器需要设置zIndex为1002，与迭代内其他节点相同
                            parallel_node['zIndex'] = 1002
                            # 标记为多层嵌套（迭代内的并行）
                            parallel_node['data']['isMultiLayerNested'] = True

                            # 调整并行节点内部的子节点，也设置iteration相关属性
                            for child in parallel_children:
                                if 'data' in child:
                                    child['data']['isInIteration'] = True
                                    child['data']['iteration_id'] = parent_id
                                    # 迭代内并行容器的子节点也标记为多层嵌套
                                    child['data']['isMultiLayerNested'] = True
        
        # 添加所有并行节点到nodes列表
        for parallel_node, parallel_children in parallel_nodes_map.values():
            aistudio_nodes.append(parallel_node)
            aistudio_nodes.extend(parallel_children)
        
        # 重新计算迭代容器和循环容器的尺寸，确保能容纳所有子节点
        self._recalculate_iteration_sizes(aistudio_nodes)
        self._recalculate_loop_sizes(aistudio_nodes)
        
        # 关键：对节点进行拓扑排序，确保父节点总是在子节点之前
        # ReactFlow 需要父节点先定义，子节点才能正确引用 parentId
        aistudio_nodes = self._sort_nodes_by_hierarchy(aistudio_nodes)
        
        self.aistudio_dsl['workflow']['graph']['nodes'] = aistudio_nodes
    
    def _recalculate_iteration_sizes(self, nodes: List[Dict]):
        """
        重新计算迭代容器的尺寸，确保能容纳所有子节点（包括并行容器）
        同时调整子节点位置，确保不超出容器顶部
        """
        # 查找所有迭代容器
        iteration_nodes = [n for n in nodes if n.get('data', {}).get('type') == 'iteration']
        
        for iteration in iteration_nodes:
            iter_id = iteration['id']
            
            # 查找该迭代容器的所有子节点
            children = [n for n in nodes if n.get('parentId') == iter_id]
            
            if not children:
                continue
            
            # 第一步：找出最小的 y 坐标和最大的边界
            min_y = float('inf')
            min_x = float('inf')
            max_right = 0
            max_bottom = 0
            
            for child in children:
                child_pos = child.get('position', {})
                child_x = child_pos.get('x', 0)
                child_y = child_pos.get('y', 0)
                child_width = child.get('width', 244)
                child_height = child.get('height', 100)
                
                min_x = min(min_x, child_x)
                min_y = min(min_y, child_y)
                
                child_right = child_x + child_width
                child_bottom = child_y + child_height
                
                max_right = max(max_right, child_right)
                max_bottom = max(max_bottom, child_bottom)
            
            # 第二步：如果有负坐标，调整所有子节点的位置
            adjust_x = 0
            adjust_y = 0
            
            if min_x < 0:
                adjust_x = abs(min_x) + 20  # 左边留 20px 边距
                
            if min_y < 0:
                adjust_y = abs(min_y) + 20  # 顶部留 20px 边距
            
            if adjust_x > 0 or adjust_y > 0:
                print(f"  ℹ️  调整迭代容器 {iter_id} 内子节点位置: dx={adjust_x}, dy={adjust_y}")
                
                for child in children:
                    child_pos = child.get('position', {})
                    if adjust_x > 0:
                        child_pos['x'] = child_pos.get('x', 0) + adjust_x
                    if adjust_y > 0:
                        child_pos['y'] = child_pos.get('y', 0) + adjust_y
                
                # 重新计算边界
                max_right = 0
                max_bottom = 0
                for child in children:
                    child_pos = child.get('position', {})
                    child_x = child_pos.get('x', 0)
                    child_y = child_pos.get('y', 0)
                    child_width = child.get('width', 244)
                    child_height = child.get('height', 100)
                    
                    child_right = child_x + child_width
                    child_bottom = child_y + child_height
                    
                    max_right = max(max_right, child_right)
                    max_bottom = max(max_bottom, child_bottom)
            
            # 第三步：添加 padding 并更新容器尺寸
            RIGHT_PADDING = 100
            BOTTOM_PADDING = 100
            
            new_width = max_right + RIGHT_PADDING
            new_height = max_bottom + BOTTOM_PADDING
            
            # 更新迭代容器的尺寸
            iteration['width'] = new_width
            iteration['height'] = new_height
            
            # 同步到 data
            if 'data' in iteration:
                iteration['data']['width'] = new_width
                iteration['data']['height'] = new_height
            
            print(f"  ℹ️  调整迭代容器 {iter_id} 尺寸: width={new_width}, height={new_height}")
    
    def _recalculate_loop_sizes(self, nodes: List[Dict]):
        """
        重新计算循环容器的尺寸，确保能容纳所有子节点（包括并行容器）
        同时调整子节点位置，确保不超出容器顶部
        """
        # 查找所有循环容器
        loop_nodes = [n for n in nodes if n.get('data', {}).get('type') == 'loop']
        
        for loop in loop_nodes:
            loop_id = loop['id']
            
            # 查找该循环容器的所有子节点
            children = [n for n in nodes if n.get('parentId') == loop_id]
            
            if not children:
                continue
            
            # 第一步：找出最小的 y 坐标和最大的边界
            min_y = float('inf')
            min_x = float('inf')
            max_right = 0
            max_bottom = 0
            
            for child in children:
                child_pos = child.get('position', {})
                child_x = child_pos.get('x', 0)
                child_y = child_pos.get('y', 0)
                child_width = child.get('width', 244)
                child_height = child.get('height', 100)
                
                min_x = min(min_x, child_x)
                min_y = min(min_y, child_y)
                
                child_right = child_x + child_width
                child_bottom = child_y + child_height
                
                max_right = max(max_right, child_right)
                max_bottom = max(max_bottom, child_bottom)
            
            # 第二步：如果有负坐标，调整所有子节点的位置
            adjust_x = 0
            adjust_y = 0
            
            if min_x < 0:
                adjust_x = abs(min_x) + 20  # 左边留 20px 边距
                
            if min_y < 0:
                adjust_y = abs(min_y) + 20  # 顶部留 20px 边距
            
            if adjust_x > 0 or adjust_y > 0:
                print(f"  ℹ️  调整循环容器 {loop_id} 内子节点位置: dx={adjust_x}, dy={adjust_y}")
                
                for child in children:
                    child_pos = child.get('position', {})
                    if adjust_x > 0:
                        child_pos['x'] = child_pos.get('x', 0) + adjust_x
                    if adjust_y > 0:
                        child_pos['y'] = child_pos.get('y', 0) + adjust_y
                
                # 重新计算边界
                max_right = 0
                max_bottom = 0
                for child in children:
                    child_pos = child.get('position', {})
                    child_x = child_pos.get('x', 0)
                    child_y = child_pos.get('y', 0)
                    child_width = child.get('width', 244)
                    child_height = child.get('height', 100)
                    
                    child_right = child_x + child_width
                    child_bottom = child_y + child_height
                    
                    max_right = max(max_right, child_right)
                    max_bottom = max(max_bottom, child_bottom)
            
            # 第三步：添加 padding 并更新容器尺寸
            RIGHT_PADDING = 100
            BOTTOM_PADDING = 100
            
            new_width = max_right + RIGHT_PADDING
            new_height = max_bottom + BOTTOM_PADDING
            
            # 更新循环容器的尺寸
            loop['width'] = new_width
            loop['height'] = new_height
            
            # 同步到 data
            if 'data' in loop:
                loop['data']['width'] = new_width
                loop['data']['height'] = new_height
            
            print(f"  ℹ️  调整循环容器 {loop_id} 尺寸: width={new_width}, height={new_height}")
    
    def _sort_nodes_by_hierarchy(self, nodes: List[Dict]) -> List[Dict]:
        """
        对节点进行拓扑排序，确保父节点总是在子节点之前。
        
        ReactFlow 需要父节点在子节点之前定义，这样 parentId 引用才能正确工作。
        如果子节点在父节点之前定义，ReactFlow 无法正确渲染嵌套结构。
        
        排序规则：
        1. 没有 parentId 的节点（顶层节点）放在前面
        2. 有 parentId 的节点必须在其父节点之后
        """
        if not nodes:
            return nodes
        
        # 构建节点ID到节点的映射
        node_map = {n['id']: n for n in nodes}
        
        # 构建父子关系图
        children_map = {}  # parent_id -> [child_ids]
        root_nodes = []    # 没有 parentId 的节点
        
        for node in nodes:
            parent_id = node.get('parentId')
            if parent_id:
                if parent_id not in children_map:
                    children_map[parent_id] = []
                children_map[parent_id].append(node['id'])
            else:
                root_nodes.append(node['id'])
        
        # 使用 BFS 进行拓扑排序
        sorted_ids = []
        queue = list(root_nodes)
        
        while queue:
            node_id = queue.pop(0)
            sorted_ids.append(node_id)
            
            # 添加该节点的所有子节点到队列
            if node_id in children_map:
                for child_id in children_map[node_id]:
                    queue.append(child_id)
        
        # 处理可能的孤立节点（parentId 指向不存在的节点）
        for node in nodes:
            if node['id'] not in sorted_ids:
                sorted_ids.append(node['id'])
        
        # 按排序后的顺序重建节点列表
        sorted_nodes = []
        for node_id in sorted_ids:
            if node_id in node_map:
                sorted_nodes.append(node_map[node_id])
        
        return sorted_nodes
    
    def _convert_note_node(self, node: Dict, parent_id: str = None) -> Dict:
        """
        转换 custom-note 节点（注释/便签节点）
        
        Args:
            node: Dify节点
            parent_id: 父节点ID（用于parallel内部节点）
        """
        node_data = node.get('data', {})
        
        # custom-note 节点的基本结构
        converted = {
            'id': node['id'],
            'type': 'custom-note',
            'data': {
                'title': node_data.get('title', ''),
                'desc': node_data.get('desc', ''),
                'type': node_data.get('type', ''),
                'text': node_data.get('text', ''),
                'theme': node_data.get('theme', 'blue'),
                'author': node_data.get('author', ''),
                'showAuthor': node_data.get('showAuthor', True),
                'width': node_data.get('width', 240),
                'height': node_data.get('height', 88),
                '_isCandidate': node_data.get('_isCandidate', False),
                'selected': node_data.get('selected', False)
            },
            'position': node.get('position', {'x': 0, 'y': 0}),
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': node.get('positionAbsolute', {'x': 0, 'y': 0}),
            'width': node_data.get('width', 240),
            'height': node_data.get('height', 88),
            'selected': node_data.get('selected', False)
        }
        
        # 如果在parallel内部
        if parent_id:
            converted['parentId'] = parent_id
        
        return converted
    
    def _convert_single_node(self, node: Dict, parent_id: str = None) -> Dict:
        """
        转换单个节点
        
        Args:
            node: Dify节点
            parent_id: 父节点ID（用于parallel内部节点）
        """
        node_id = node['id']
        
        # 特殊处理：custom-note 节点的 type 在 node['type'] 中
        if node.get('type') == 'custom-note':
            return self._convert_note_node(node, parent_id)
        
        node_type = node['data']['type']
        
        # 检查是否需要转换为 pass 节点
        if node_id in self.nodes_to_convert:
            issue = self.nodes_to_convert[node_id]
            if issue.details.get('convert_to') == 'pass':
                return self._convert_to_pass_node(node, parent_id, issue)
        
        # 处理工具节点
        if node_type == 'tool':
            return self._convert_tool_node(node, parent_id)
        
        # 不兼容的节点类型，直接转换为pass节点
        incompatible_types = [
            'variable-assigner'     # 普通变量赋值节点（AIStudio只支持会话变量赋值）
        ]
        
        if node_type in incompatible_types:
            return self._convert_to_generic_pass_node(node, parent_id)
        
        # 基本结构
        converted = {
            'id': node['id'],
            'type': node['type'],
            'data': {
                'type': node_type,
                'title': node['data'].get('title', ''),
                'desc': node['data'].get('desc', ''),
                'selected': False,
                '_connectedSourceHandleIds': [],
                '_connectedTargetHandleIds': [],
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False
            },
            'position': node.get('position', {'x': 0, 'y': 0}),
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': node.get('positionAbsolute', {'x': 0, 'y': 0}),
            'width': node.get('width', 244),
            'height': node.get('height', 54),
            'selected': False
        }
        
        # 如果在parallel内部
        if parent_id:
            converted['parentId'] = parent_id
            converted['data']['isInParallel'] = True
            converted['data']['parallel_id'] = parent_id
        
        # 保留迭代和循环相关字段
        if 'parentId' in node and not parent_id:  # 如果原节点有parentId且不是parallel内部
            converted['parentId'] = node['parentId']
        if 'isInIteration' in node['data']:
            converted['data']['isInIteration'] = node['data']['isInIteration']
        if 'iteration_id' in node['data']:
            converted['data']['iteration_id'] = node['data']['iteration_id']
        if 'isInLoop' in node['data']:
            converted['data']['isInLoop'] = node['data']['isInLoop']
            # 如果节点在 loop 内，明确设置 isInParallel: False
            # 因为循环内的子节点不是直接在并行容器内
            if node['data']['isInLoop'] and 'isInParallel' not in converted['data']:
                converted['data']['isInParallel'] = False
        if 'loop_id' in node['data']:
            converted['data']['loop_id'] = node['data']['loop_id']
        if 'isInParallel' in node['data'] and not parent_id:
            converted['data']['isInParallel'] = node['data']['isInParallel']
        
        # 根据节点类型转换特定字段
        if node_type == 'start':
            converted['data']['variables'] = node['data'].get('variables', [])
        
        elif node_type == 'llm':
            # 处理LLM节点
            llm_data = {
                'variables': node['data'].get('variables', []),
                'model': self._convert_model_config(node['data'].get('model', {}), 
                                                     node['data'].get('structured_output_enabled', False)),
                'prompt_template': self._convert_prompt_template(node['data']),
                'context': node['data'].get('context', {'enabled': False}),
                'vision': node['data'].get('vision', {'enabled': False})
            }
            
            # 如果有memory配置，添加到context中
            if 'memory' in node['data']:
                memory = node['data']['memory']
                # 处理 memory 可能为 None 的情况
                if memory is not None and memory.get('window', {}).get('enabled'):
                    llm_data['context'] = {
                        'enabled': True,
                        'variable_selector': [],
                        'window': memory.get('window', {})
                    }
            
            # 结构化输出
            if node['data'].get('structured_output_enabled'):
                llm_data['structured_output_enabled'] = True
                if 'structured_output' in node['data']:
                    llm_data['structured_output'] = node['data']['structured_output']
            
            # 失败重试配置（毫秒->秒）
            if 'retry_config' in node['data']:
                llm_data['retry_config'] = self._convert_retry_config(node['data']['retry_config'])
            
            # 异常处理策略（根据fail-branch边决定）
            has_fail_branch = self._has_fail_branch_edge(node['id'])
            if has_fail_branch:
                llm_data['error_strategy'] = 'fail-branch'
            # 注意：没有fail-branch边时，不设置error_strategy字段
            
            converted['data'].update(llm_data)
        
        elif node_type == 'code':
            # 处理代码执行节点
            code_data = {
                'variables': node['data'].get('variables', []),
                'code_language': node['data'].get('code_language', 'python3'),
                'code': node['data'].get('code', ''),
                'outputs': node['data'].get('outputs', {})
            }
            
            # 只有当Dify DSL中存在fail-branch边时，才添加error_strategy字段
            # 如果没有fail-branch边，不生成error_strategy字段
            has_fail_branch = self._has_fail_branch_edge(node['id'])
            if has_fail_branch:
                code_data['error_strategy'] = 'fail-branch'
            # 注意：没有fail-branch边时，不设置error_strategy字段
            # AIStudio会使用默认行为（不显示异常分支）
            
            # 转换retry配置（毫秒->秒）
            if 'retry_config' in node['data']:
                code_data['retry_config'] = self._convert_retry_config(node['data']['retry_config'])
            
            converted['data'].update(code_data)
        
        elif node_type == 'if-else':
            # 转换 cases，将 boolean 类型的条件值转换为字符串
            converted_cases = self._convert_ifelse_cases(node['data'].get('cases', []))
            converted['data'].update({
                'cases': converted_cases,
                '_targetBranches': [
                    {'id': 'true', 'name': 'IF'},
                    {'id': 'false', 'name': 'ELSE'}
                ]
            })
        
        elif node_type == 'answer':
            converted['data']['answer'] = node['data'].get('answer', '')
        
        elif node_type == 'iteration':
            # 处理迭代节点
            error_handle_mode = node['data'].get('error_handle_mode', 'terminated')
            
            iteration_data = {
                'start_node_id': node['data'].get('start_node_id', ''),
                'iterator_selector': node['data'].get('iterator_selector', []),
                'output_selector': node['data'].get('output_selector', []),
                'is_parallel': node['data'].get('is_parallel', False),
                'parallel_nums': node['data'].get('parallel_nums', 10),
                'error_handle_mode': error_handle_mode,
                # 所有迭代节点都添加 clean_output_mode: true
                'clean_output_mode': True
            }
            
            # 当 error_handle_mode 为 remove-abnormal-output 或 continue-on-error 时，
            # 添加 tolerated_failure_percentage: 100
            if error_handle_mode in ['remove-abnormal-output', 'continue-on-error']:
                iteration_data['tolerated_failure_percentage'] = 100
            
            # flatten_output 转换为 object_flattening
            if 'flatten_output' in node['data']:
                iteration_data['object_flattening'] = node['data']['flatten_output']
            
            # 添加width和height（如果存在）
            if 'width' in node['data']:
                iteration_data['width'] = node['data']['width']
            if 'height' in node['data']:
                iteration_data['height'] = node['data']['height']
            
            # 添加output_type（如果存在）
            if 'output_type' in node['data']:
                iteration_data['output_type'] = node['data']['output_type']
            
            # 收集_children：找到所有parentId为当前节点的子节点
            children = []
            for n in self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', []):
                if n.get('parentId') == node['id']:
                    children.append(n['id'])
            iteration_data['_children'] = children
            
            converted['data'].update(iteration_data)
        
        elif node_type == 'iteration-start':
            # 处理迭代起始节点
            # 基本保持原样，确保isInIteration字段
            if 'isInIteration' in node['data']:
                converted['data']['isInIteration'] = node['data']['isInIteration']
        
        elif node_type == 'loop':
            # 处理循环节点
            loop_data = {
                'start_node_id': node['data'].get('start_node_id', ''),
                'break_conditions': node['data'].get('break_conditions', []),
                'loop_count': node['data'].get('loop_count', 10),
                'logical_operator': node['data'].get('logical_operator', 'and'),
                'loop_variables': node['data'].get('loop_variables', []),
                'error_handle_mode': node['data'].get('error_handle_mode', 'terminated')
            }
            
            # 添加width和height（如果存在）
            if 'width' in node['data']:
                loop_data['width'] = node['data']['width']
            if 'height' in node['data']:
                loop_data['height'] = node['data']['height']
            
            # 收集_children：找到所有parentId为当前节点的子节点
            children = []
            for n in self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', []):
                if n.get('parentId') == node['id']:
                    children.append(n['id'])
            loop_data['_children'] = children
            
            converted['data'].update(loop_data)
            
            # 设置loop容器的zIndex
            if 'zIndex' in node:
                converted['zIndex'] = node['zIndex']
        
        elif node_type == 'loop-start':
            # 处理循环起始节点
            # 基本保持原样，确保isInLoop字段
            if 'isInLoop' in node['data']:
                converted['data']['isInLoop'] = node['data']['isInLoop']
            if 'loop_id' in node['data']:
                converted['data']['loop_id'] = node['data']['loop_id']
            
            # loop-start节点特殊属性
            if 'draggable' in node:
                converted['draggable'] = node['draggable']
            if 'selectable' in node:
                converted['selectable'] = node['selectable']
        
        elif node_type == 'loop-end':
            # 处理循环结束节点
            # 基本保持原样，确保isInLoop字段
            if 'isInLoop' in node['data']:
                converted['data']['isInLoop'] = node['data']['isInLoop']
            if 'loop_id' in node['data']:
                converted['data']['loop_id'] = node['data']['loop_id']
        
        elif node_type == 'http-request':
            # 处理HTTP请求节点
            http_data = {
                'variables': node['data'].get('variables', []),
                'method': node['data'].get('method', 'get').lower(),
                'url': node['data'].get('url', ''),
                'authorization': node['data'].get('authorization', {'type': 'no-auth', 'config': None}),
                'headers': node['data'].get('headers', ''),
                'params': node['data'].get('params', ''),
                'body': node['data'].get('body', {'type': 'none', 'data': []}),
                'timeout': self._convert_timeout_config(node['data'].get('timeout', {})),
                'retry_config': self._convert_retry_config(node['data'].get('retry_config', {}))
            }
            
            # 添加ssl_verify（如果存在）
            if 'ssl_verify' in node['data']:
                http_data['ssl_verify'] = node['data']['ssl_verify']
            
            # 异常处理策略
            # 优先使用Dify DSL中的error_strategy，如果没有则根据fail-branch边决定
            if 'error_strategy' in node['data']:
                http_data['error_strategy'] = node['data']['error_strategy']
            else:
                # 根据fail-branch边决定
                has_fail_branch = self._has_fail_branch_edge(node['id'])
                if has_fail_branch:
                    http_data['error_strategy'] = 'fail-branch'
            # 注意：没有fail-branch边时，不设置error_strategy字段
            
            converted['data'].update(http_data)
        
        elif node_type == 'agent':
            # 处理Agent节点
            agent_data = {
                'agent_strategy_provider_name': self._convert_agent_strategy_provider(node['data']),
                'agent_strategy_name': self._convert_agent_strategy_name(node['data']),
                'agent_strategy_label': self._convert_agent_strategy_label(node['data']),
                'agent_parameters': self._convert_agent_parameters(node['data']),
                'paramSchemas': node['data'].get('paramSchemas', [])
            }
            
            # 保留其他可选字段
            if 'meta' in node['data']:
                agent_data['meta'] = node['data']['meta']
            if 'tool_node_version' in node['data']:
                agent_data['tool_node_version'] = node['data']['tool_node_version']
            
            converted['data'].update(agent_data)
        
        elif node_type == 'question-classifier':
            # 处理问题分类器节点
            qc_data = {
                'query_variable_selector': node['data'].get('query_variable_selector', []),
                'topics': node['data'].get('topics', []),
                'model': self._convert_model_config(node['data'].get('model', {})),
                'classes': node['data'].get('classes', []),
                '_targetBranches': node['data'].get('classes', []),  # 引用classes
                'vision': node['data'].get('vision', {'enabled': False})
            }
            
            # instruction可能在instruction或instructions字段
            instruction = node['data'].get('instruction') or node['data'].get('instructions', '')
            if instruction:
                qc_data['instruction'] = instruction
            
            converted['data'].update(qc_data)
        
        elif node_type == 'knowledge-retrieval':
            # 处理知识检索节点
            kr_data = {
                'query_variable_selector': node['data'].get('query_variable_selector', []),
                'dataset_ids': node['data'].get('dataset_ids', []),
                'retrieval_mode': node['data'].get('retrieval_mode', 'multiple'),
                'indexes': []  # 用户要求设置为空列表
            }
            
            # 转换multiple_retrieval_config
            if 'multiple_retrieval_config' in node['data']:
                kr_data['multiple_retrieval_config'] = self._convert_retrieval_config(
                    node['data']['multiple_retrieval_config']
                )
            
            converted['data'].update(kr_data)
        
        elif node_type == 'template-transform':
            # 处理模板转换节点
            tt_data = {
                'template': node['data'].get('template', ''),
                'variables': self._convert_template_variables(node['data'].get('variables', []))
            }
            
            converted['data'].update(tt_data)
        
        elif node_type == 'parameter-extractor':
            # 处理参数提取器节点
            pe_data = {
                'query': node['data'].get('query', []),
                'model': self._convert_model_config(node['data'].get('model', {})),
                'reasoning_mode': node['data'].get('reasoning_mode', 'prompt'),
                'vision': node['data'].get('vision', {'enabled': False}),
                'parameters': self._convert_extractor_parameters(node['data'].get('parameters', []))
            }
            
            # instruction字段需要保留
            if 'instruction' in node['data']:
                pe_data['instruction'] = node['data']['instruction']
            
            converted['data'].update(pe_data)
        
        elif node_type == 'assigner':
            # 处理变量赋值节点
            # 兼容旧版本（v1）格式：使用 assigned_variable_selector 和 input_variable_selector
            if 'items' in node['data']:
                # 新版本（v2）格式
                assigner_data = {
                    'items': self._convert_assigner_items(node['data'].get('items', []))
                }
            elif 'assigned_variable_selector' in node['data'] and 'input_variable_selector' in node['data']:
                # 旧版本（v1）格式：转换为新版本的 items 格式
                items = [{
                    'variable_selector': node['data']['assigned_variable_selector'],
                    'value': node['data']['input_variable_selector'],
                    'operation': node['data'].get('write_mode', 'over-write'),
                    'write_mode': node['data'].get('write_mode', 'over-write'),
                    'input_type': 'variable'
                }]
                assigner_data = {
                    'items': self._convert_assigner_items(items)
                }
            else:
                # 空的 assigner 节点
                assigner_data = {
                    'items': []
                }
            
            # version字段保留
            if 'version' in node['data']:
                assigner_data['version'] = node['data']['version']
            else:
                # 如果是旧版本格式，标记为 v1（或者不设置 version，AIStudio 会自动处理）
                pass
            
            converted['data'].update(assigner_data)
        
        elif node_type == 'list-operator':
            # 处理列表操作节点
            lo_data = {
                'variable': node['data'].get('variable', []),
                'var_type': node['data'].get('var_type', 'array[file]'),
                'item_var_type': node['data'].get('item_var_type', 'file')
            }
            
            # 处理filter_by（过滤条件）
            if 'filter_by' in node['data']:
                filter_by = copy.deepcopy(node['data']['filter_by'])
                # AIStudio不支持transform_method和related_id
                if filter_by.get('enabled') and 'conditions' in filter_by:
                    for condition in filter_by['conditions']:
                        condition.pop('transform_method', None)
                        condition.pop('related_id', None)
                        
                        # 转换字段名: name -> file_name
                        if condition.get('key') == 'name':
                            condition['key'] = 'file_name'
                        
                        # 处理type字段的值：需要首字母大写
                        # image -> Image, audio -> Audio, video -> Video, document -> Document
                        if condition.get('key') == 'type' and 'value' in condition:
                            if isinstance(condition['value'], list):
                                condition['value'] = [v.capitalize() if isinstance(v, str) else v 
                                                     for v in condition['value']]
                            elif isinstance(condition['value'], str):
                                condition['value'] = condition['value'].capitalize()
                lo_data['filter_by'] = filter_by
            
            # 处理extract_by（提取条件）
            if 'extract_by' in node['data']:
                lo_data['extract_by'] = node['data']['extract_by']
            
            # 处理order_by（排序条件）
            if 'order_by' in node['data']:
                order_by = copy.deepcopy(node['data']['order_by'])
                # 转换字段名: name -> file_name
                if order_by.get('key') == 'name':
                    order_by['key'] = 'file_name'
                lo_data['order_by'] = order_by
            
            # 处理limit（数量限制）
            if 'limit' in node['data']:
                lo_data['limit'] = node['data']['limit']
            
            converted['data'].update(lo_data)
        
        elif node_type == 'document-extractor':
            # 处理文档提取器节点
            de_data = {
                'variable_selector': node['data'].get('variable_selector', []),
                'is_array_file': node['data'].get('is_array_file', False)
            }
            converted['data'].update(de_data)
        
        elif node_type == 'variable-aggregator':
            # 处理变量聚合器节点
            va_data = {
                'variables': node['data'].get('variables', []),
                'output_type': node['data'].get('output_type', 'string')
            }
            
            # 处理advanced_settings（高级设置 - 分组功能）
            if 'advanced_settings' in node['data']:
                adv_settings = node['data']['advanced_settings']
                if adv_settings.get('group_enabled'):
                    va_data['advanced_settings'] = {
                        'group_enabled': True,
                        'groups': adv_settings.get('groups', [])
                    }
            
            converted['data'].update(va_data)
        
        elif node_type == 'end':
            # 处理结束节点
            # 保留outputs配置
            end_data = {
                'outputs': node['data'].get('outputs', [])
            }
            
            converted['data'].update(end_data)
        
        # 处理 zIndex：确保节点在正确的层级显示
        # 优先使用原始节点的 zIndex
        if 'zIndex' in node:
            converted['zIndex'] = node['zIndex']
        # 如果节点在 loop 或 iteration 内部，设置默认的 zIndex
        elif converted['data'].get('isInLoop') or converted['data'].get('isInIteration'):
            converted['zIndex'] = 1002
        
        return converted
    
    def _convert_tool_node(self, node: Dict, parent_id: str = None) -> Dict:
        """
        转换工具节点
        
        Args:
            node: Dify 工具节点
            parent_id: 父节点ID（用于parallel内部节点）
            
        Returns:
            AIStudio 工具节点或 pass 节点
        """
        node_data = node['data']
        provider_type = node_data.get('provider_type')
        plugin_id = node_data.get('plugin_id')
        provider_name = node_data.get('provider_name', '')
        tool_name = node_data.get('tool_name', 'unknown')
        
        # 如果节点没有 plugin_id 字段，从 provider_name 或 provider_id 中提取
        # provider_name 格式：organization/plugin_name/provider_name
        # plugin_id 格式：organization/plugin_name
        if not plugin_id and provider_name and '/' in provider_name:
            parts = provider_name.split('/')
            if len(parts) >= 2:
                plugin_id = '/'.join(parts[:2])
        
        # 情况 1: MCP 工具（provider_type=mcp）
        if provider_type == 'mcp':
            # 转换为 AIStudio MCP 工具节点，使用 mcpTool
            converted = self._create_tool_node_structure(node, parent_id, provider_name, tool_name, node_data, 'mcpTool')
            return converted
        
        # 情况 2: 插件工具（provider_type=builtin 且 plugin_id 存在且在 plugin_map 中）
        elif provider_type == 'builtin' and plugin_id and plugin_id in self.plugin_map:
            plugin_info = self.plugin_map[plugin_id]
            toolset_name = plugin_info.get_toolset_name()
            
            # 统一使用 toolset_name 作为 provider_name
            # 这样可以保证转换后的 DSL 中 provider_name 和 toolset.name 完全一致
            provider_name_for_node = toolset_name
            
            # 转换为 AIStudio 工具节点（引用 Toolset），使用 difyTool
            converted = self._create_tool_node_structure(node, parent_id, provider_name_for_node, tool_name, node_data, 'difyTool', plugin_info)
            return converted
        
        # 情况 3: Dify 内置工具（provider_type=builtin 但 plugin_id 为 null）
        elif provider_type == 'builtin' and not plugin_id:
            # 保留为 tool 节点，但记录错误（无法安装 Toolset）
            self.plugin_errors.append({
                'provider_name': provider_name,
                'reason': f'Dify builtin tool "{provider_name}" cannot be installed as Toolset (plugin_id is null)'
            })
            
            # 保留为 tool 节点，使用原始 provider_name，也使用 difyTool
            converted = self._create_tool_node_structure(node, parent_id, provider_name, tool_name, node_data, 'difyTool')
            return converted
        
        # 情况 4: 插件不在 plugin_map 中
        elif provider_type == 'builtin' and plugin_id:
            # 记录错误并转换为 pass 节点
            self.plugin_errors.append({
                'pluginId': plugin_id,
                'reason': f'Plugin not found in dependencies: {plugin_id}'
            })
            return self._convert_to_pass_node(node, parent_id, None)
        
        # 情况 5: 其他类型的工具
        else:
            # 转换为 pass 节点
            return self._convert_to_pass_node(node, parent_id, None)
    
    def _create_tool_node_structure(self, node: Dict, parent_id: str, provider_name: str, tool_name: str, node_data: Dict, aistudio_provider_type: str = 'myTool', plugin_info: Optional['PluginInfo'] = None) -> Dict:
        """
        创建工具节点结构
        
        Args:
            node: 原始节点
            parent_id: 父节点ID
            provider_name: Provider 名称（Toolset 名称或原始 provider_name）
            tool_name: 工具名称
            node_data: 节点数据
            aistudio_provider_type: AIStudio provider_type（'difyTool' 或 'myTool'）
            plugin_info: 插件信息（用于判断是否为 package 类型）
            
        Returns:
            AIStudio 工具节点
        """
        converted = {
            'id': node['id'],
            'type': node['type'],
            'data': {
                'type': 'tool',
                'title': node_data.get('title', tool_name),
                'desc': node_data.get('desc', ''),
                'selected': False,
                '_connectedSourceHandleIds': [],
                '_connectedTargetHandleIds': [],
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False,
                'provider_type': aistudio_provider_type,
                'provider_name': provider_name,
                'tool_name': tool_name,
                'paramSchemas': node_data.get('paramSchemas', []),
                'mcpServerConfig': None,
                'tool_parameters': self._convert_tool_parameters(node_data),
                'tool_configurations': {}
            },
            'position': node.get('position', {'x': 0, 'y': 0}),
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': node.get('positionAbsolute', {'x': 0, 'y': 0}),
            'width': node.get('width', 244),
            'height': node.get('height', 80),
            'selected': False
        }
        
        # 设置 provider_logo
        # AIStudio 插件默认 logo
        aistudio_default_logo = 'https://img.alicdn.com/imgextra/i4/O1CN018IJN0I1KANqnL3p02_!!6000000001123-2-tps-1860-1870.png'
        # Package 类型插件默认 logo
        package_default_logo = 'https://img.alicdn.com/imgextra/i3/O1CN01NhjnWK1ULy1W89Bna_!!6000000002502-55-tps-12-12.svg'
        
        if aistudio_provider_type == 'mcpTool':
            # MCP 工具使用统一的 logo URL
            converted['data']['provider_logo'] = aistudio_default_logo
        elif plugin_info and plugin_info.dependency and plugin_info.dependency.get('type') == 'package':
            # Package 类型的插件使用统一的 logo URL
            converted['data']['provider_logo'] = package_default_logo
        elif 'provider_icon' in node_data:
            # 其他工具从 provider_icon 转换
            converted['data']['provider_logo'] = node_data['provider_icon']
        
        # 保留 plugin_unique_identifier（如果存在）
        if 'plugin_unique_identifier' in node_data:
            converted['data']['plugin_unique_identifier'] = node_data['plugin_unique_identifier']
        
        # 如果在parallel内部
        if parent_id:
            converted['parentId'] = parent_id
            converted['data']['isInParallel'] = True
            converted['data']['parallel_id'] = parent_id
        
        # 保留迭代和循环相关字段
        if 'parentId' in node and not parent_id:
            converted['parentId'] = node['parentId']
        if 'isInIteration' in node_data:
            converted['data']['isInIteration'] = node_data['isInIteration']
        if 'iteration_id' in node_data:
            converted['data']['iteration_id'] = node_data['iteration_id']
        if 'isInLoop' in node_data:
            converted['data']['isInLoop'] = node_data['isInLoop']
            if node_data['isInLoop'] and 'isInParallel' not in converted['data']:
                converted['data']['isInParallel'] = False
        if 'loop_id' in node_data:
            converted['data']['loop_id'] = node_data['loop_id']
        if 'isInParallel' in node_data and not parent_id:
            converted['data']['isInParallel'] = node_data['isInParallel']
        
        # 处理 zIndex
        if 'zIndex' in node:
            converted['zIndex'] = node['zIndex']
        elif converted['data'].get('isInLoop') or converted['data'].get('isInIteration'):
            converted['zIndex'] = 1002
        
        return converted
    
    def _convert_tool_parameters(self, node_data: Dict) -> Dict:
        """
        转换工具参数
        
        Dify 格式: {param_name: {type: 'mixed', value: ...}}
        AIStudio 格式: {param_name: {type: 'constant', value: ...}}
        
        Args:
            node_data: Dify 节点数据
            
        Returns:
            AIStudio 工具参数字典
        """
        tool_parameters = node_data.get('tool_parameters', {})
        converted_params = {}
        
        for key, value in tool_parameters.items():
            # Dify 参数已经是 {type, value} 格式
            if isinstance(value, dict) and 'type' in value:
                # 保持原有结构，只转换 type 字段
                param_type = value.get('type')
                param_value = value.get('value')
                
                # 转换 type: mixed -> constant
                if param_type == 'mixed':
                    converted_params[key] = {
                        'type': 'constant',
                        'value': param_value
                    }
                else:
                    # 保持其他类型不变
                    converted_params[key] = {
                        'type': param_type,
                        'value': param_value
                    }
            elif isinstance(value, list):
                # 变量引用（列表格式）
                converted_params[key] = {
                    'type': 'variable',
                    'value': value
                }
            else:
                # 直接值（兼容旧格式）
                converted_params[key] = {
                    'type': 'constant',
                    'value': value
                }
        
        return converted_params
    
    def _convert_to_pass_node(self, node: Dict, parent_id: str = None, issue=None) -> Dict:
        """
        将不兼容的工具节点转换为 pass 节点
        
        Args:
            node: Dify节点
            parent_id: 父节点ID
            issue: 兼容性问题信息
        """
        node_data = node['data']
        tool_name = node_data.get('tool_name', 'unknown')
        provider_id = node_data.get('provider_id', '')
        
        # 创建 pass 节点
        converted = {
            'id': node['id'],
            'type': node['type'],
            'data': {
                'type': 'pass',
                'title': node_data.get('title', tool_name),
                'desc': f'Converted from tool: {tool_name}',
                'selected': False,
                '_connectedSourceHandleIds': [],
                '_connectedTargetHandleIds': [],
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False,
                # 保留原始工具信息用于参考
                '_original_tool': {
                    'tool_name': tool_name,
                    'provider_id': provider_id,
                    'tool_parameters': node_data.get('tool_parameters', {})
                }
            },
            'position': node.get('position', {'x': 0, 'y': 0}),
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': node.get('positionAbsolute', {'x': 0, 'y': 0}),
            'width': node.get('width', 244),
            'height': node.get('height', 80),
            'selected': False
        }
        
        # 如果在parallel内部
        if parent_id:
            converted['parentId'] = parent_id
            converted['data']['isInParallel'] = True
            converted['data']['parallel_id'] = parent_id
        
        # 保留迭代相关字段（和 _convert_single_node 保持一致）
        if 'parentId' in node and not parent_id:  # 如果原节点有parentId且不是parallel内部
            converted['parentId'] = node['parentId']
        if 'isInIteration' in node.get('data', {}):
            converted['data']['isInIteration'] = node['data']['isInIteration']
        if 'iteration_id' in node.get('data', {}):
            converted['data']['iteration_id'] = node['data']['iteration_id']
        if 'isInLoop' in node.get('data', {}):
            converted['data']['isInLoop'] = node['data']['isInLoop']
        if 'isInParallel' in node.get('data', {}) and not parent_id:
            converted['data']['isInParallel'] = node['data']['isInParallel']
        
        # 处理 zIndex：确保节点在正确的层级显示
        if 'zIndex' in node:
            converted['zIndex'] = node['zIndex']
        elif converted['data'].get('isInLoop') or converted['data'].get('isInIteration'):
            converted['zIndex'] = 1002
        
        return converted
    
    def _extract_tool_inputs(self, node_data: Dict) -> List[Dict]:
        """提取工具的输入参数"""
        tool_parameters = node_data.get('tool_parameters', {})
        inputs = []
        
        for key, value in tool_parameters.items():
            inputs.append({
                'variable': key,
                'value_selector': value if isinstance(value, list) else [value],
                'type': 'variable'
            })
        
        return inputs
    
    def _extract_tool_outputs(self, node_data: Dict) -> Dict:
        """提取工具的输出配置"""
        # 尝试从 node_data 中获取输出配置
        if 'outputs' in node_data:
            return node_data['outputs']
        
        # 默认输出配置
        return {
            'result': {
                'type': 'string',
                'children': None
            }
        }
    
    def _convert_to_generic_pass_node(self, node: Dict, parent_id: str = None) -> Dict:
        """
        将通用的不兼容节点转换为 pass 节点
        适用于 loop 等节点
        
        Args:
            node: Dify节点
            parent_id: 父节点ID
        """
        node_data = node['data']
        node_type = node_data.get('type', 'unknown')
        node_title = node_data.get('title', node_type)
        
        # 根据节点类型生成描述
        type_descriptions = {
            'variable-assigner': '普通变量赋值节点（AIStudio不支持，仅支持会话变量赋值assigner）'
        }
        description = type_descriptions.get(node_type, node_type)
        
        # 创建 pass 节点
        converted = {
            'id': node['id'],
            'type': node['type'],
            'data': {
                'type': 'pass',
                'title': node_title,
                'desc': f'转换自 {description}，需要用户配置',
                'selected': False,
                '_connectedSourceHandleIds': [],
                '_connectedTargetHandleIds': [],
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False,
                # 保留原始节点信息用于参考
                '_original_node': {
                    'type': node_type,
                    'title': node_title,
                    'data': self._extract_relevant_data(node_data, node_type)
                }
            },
            'position': node.get('position', {'x': 0, 'y': 0}),
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': node.get('positionAbsolute', {'x': 0, 'y': 0}),
            'width': node.get('width', 244),
            'height': node.get('height', 80),
            'selected': False
        }
        
        # 如果在parallel内部
        if parent_id:
            converted['parentId'] = parent_id
            converted['data']['isInParallel'] = True
            converted['data']['parallel_id'] = parent_id
        
        # 保留迭代相关字段
        if 'parentId' in node and not parent_id:
            converted['parentId'] = node['parentId']
        if 'isInIteration' in node_data:
            converted['data']['isInIteration'] = node_data['isInIteration']
        if 'iteration_id' in node_data:
            converted['data']['iteration_id'] = node_data['iteration_id']
        if 'isInLoop' in node_data:
            converted['data']['isInLoop'] = node_data['isInLoop']
        
        # 处理 zIndex：确保节点在正确的层级显示
        if 'zIndex' in node:
            converted['zIndex'] = node['zIndex']
        elif converted['data'].get('isInLoop') or converted['data'].get('isInIteration'):
            converted['zIndex'] = 1002
        
        return converted
    
    def _extract_generic_inputs(self, node_data: Dict, node_type: str) -> List[Dict]:
        """提取通用节点的输入参数（仅用于不兼容节点）"""
        inputs = []
        
        # 这个方法现在主要用于不兼容节点
        # list-operator, document-extractor, variable-aggregator, loop已经有专门的转换逻辑
        
        return inputs
    
    def _extract_generic_outputs(self, node_data: Dict, node_type: str) -> Dict:
        """提取通用节点的输出配置（仅用于不兼容节点）"""
        # 默认输出
        return {
            'result': {
                'type': 'string',
                'children': None
            }
        }
    
    def _extract_relevant_data(self, node_data: Dict, node_type: str) -> Dict:
        """提取节点的相关数据用于参考（仅用于不兼容节点）"""
        relevant_data = {}
        
        # 根据节点类型提取关键信息
        # loop节点现在已经有专门的转换逻辑
        
        return relevant_data
    
    def _extract_model_service_name(self, dify_provider: str) -> str:
        """
        从 Dify provider 字符串提取 AgentRun ModelService 名称。

        Dify provider 格式为 'org/plugin/name'（如 langgenius/tongyi/tongyi），
        取最后一段作为 AgentRun ModelService 名称（如 tongyi）。
        对于不含 '/' 的简单格式，直接返回原值。
        """
        if not dify_provider:
            return ''
        parts = dify_provider.split('/')
        return parts[-1] if parts else ''

    # Dify provider 到 AIStudio protocol_provider 的映射
    # protocol_provider 用于指定模型使用的 API 协议类型（如 openai、bailian、azure、vllm）
    _PROTOCOL_PROVIDER_MAP = {
        'openai_api_compatible': 'openai',
        'openai':                'openai',
        'tongyi':                'bailian',
        'azure_openai':          'azure',
        'anthropic':             'openai',  # Anthropic 兼容 OpenAI 协议
        'zhipuai':               'openai',  # 智谱 AI 兼容 OpenAI 协议
        'minimax':               'openai',  # MiniMax 兼容 OpenAI 协议
        'deepseek':              'openai',  # DeepSeek 兼容 OpenAI 协议
        'baidu':                 'openai',  # 百度文心兼容 OpenAI 协议
        'spark':                 'openai',  # 讯飞星火兼容 OpenAI 协议
    }

    def _convert_model_config(self, dify_model: Dict, structured_output_enabled: bool = False) -> Dict:
        """
        转换模型配置
        
        Args:
            dify_model: Dify的模型配置
            structured_output_enabled: 是否启用结构化输出
        """
        # 处理 None 的情况：如果 dify_model 是 None，使用空字典
        if dify_model is None:
            dify_model = {}
        
        model_name = dify_model.get('name', '')
        dify_provider = dify_model.get('provider', '')
        
        # 构建features列表
        features = ['agent-thought']
        if structured_output_enabled:
            features.append('json-object')
        
        # 处理 completion_params 可能为 None 的情况
        completion_params = dify_model.get('completion_params')
        if completion_params is None:
            completion_params = {}

        # 提取 AgentRun ModelService 名称（供 Node.js 层生成 modelReferences 使用）
        # 格式：langgenius/openai_api_compatible/openai_api_compatible → openai_api_compatible
        model_service_name = self._extract_model_service_name(dify_provider)

        # 推断 protocol_provider（API 协议类型）
        protocol_provider = self._PROTOCOL_PROVIDER_MAP.get(model_service_name, 'openai')

        return {
            'provider': model_service_name,  # e.g. 'openai_api_compatible'
            'name': model_name,
            'url': '',
            'completion_params': completion_params,
            'api_key': '',
            'features': features,
            'model_set_provider': '',
            'model_type': 'llm',
            'modelType': 'llm',
            'protocol_provider': protocol_provider,  # e.g. 'openai'
            # 内部字段（下划线前缀），供 converter_wrapper.js 生成 modelReferences，不影响 CloudFlowConverter 逻辑
            '_agentrun_model_service_name': model_service_name,
        }
    
    def _convert_prompt_template(self, llm_data: Dict) -> List[Dict]:
        """
        转换prompt模板
        处理Dify的prompt_template和memory中的query_prompt_template
        确保每个prompt都有id
        """
        import uuid
        
        prompt_template = list(llm_data.get('prompt_template', []))
        
        # 确保每个prompt都有id
        for prompt in prompt_template:
            if 'id' not in prompt:
                prompt['id'] = str(uuid.uuid4())
        
        # 如果有memory配置，需要将query_prompt_template合并到prompt中
        if 'memory' in llm_data:
            memory = llm_data['memory']
            # 处理 memory 可能为 None 的情况
            if memory is not None:
                query_prompt = memory.get('query_prompt_template', '')
            else:
                query_prompt = ''
            
            if query_prompt:
                # 检查是否已经有user角色的prompt包含了完全相同的query_prompt
                has_exact_query = any(
                    prompt.get('role') == 'user' and prompt.get('text', '').strip() == query_prompt.strip()
                    for prompt in prompt_template
                )
                
                # 如果没有找到完全相同的，添加一个新的user prompt
                if not has_exact_query:
                    # 检查是否有user角色的prompt
                    user_prompts = [p for p in prompt_template if p.get('role') == 'user']
                    
                    if not user_prompts:
                        # 如果没有user prompt，添加一个新的
                        prompt_template.append({
                            'role': 'user',
                            'text': query_prompt,
                            'id': str(uuid.uuid4())
                        })
                    else:
                        # 如果已有user prompt，检查是否需要替换或追加
                        # 根据实际情况，这里选择添加新的user prompt在最后
                        # 因为memory中的query_prompt通常是最终的用户查询格式
                        prompt_template.append({
                            'role': 'user',
                            'text': query_prompt,
                            'id': str(uuid.uuid4())
                        })
        
        return prompt_template
    
    def _convert_timeout_config(self, timeout: Dict) -> Dict:
        """
        转换timeout配置
        Dify有connect/read/write字段，AIStudio只保留connect
        """
        result = {
            'max_connect_timeout': timeout.get('max_connect_timeout', 0),
            'max_read_timeout': timeout.get('max_read_timeout', 0),
            'max_write_timeout': timeout.get('max_write_timeout', 0)
        }
        
        # AIStudio支持connect字段（单位：秒）
        if 'connect' in timeout:
            result['connect'] = timeout['connect']
        
        # Dify的read和write字段在AIStudio中不需要
        # 这些会被忽略
        
        return result
    
    def _has_fail_branch_edge(self, node_id: str) -> bool:
        """
        检查某个节点是否有fail-branch边
        
        Args:
            node_id: 节点ID
            
        Returns:
            bool: 如果存在fail-branch边返回True，否则返回False
        """
        edges = self.dify_dsl.get('workflow', {}).get('graph', {}).get('edges', [])
        
        for edge in edges:
            if edge.get('source') == node_id and edge.get('sourceHandle') == 'fail-branch':
                return True
        
        return False
    
    def _convert_retry_config(self, retry_config: Dict) -> Dict:
        """
        转换retry配置
        注意：
        1. Dify的retry_interval单位总是毫秒，AIStudio是秒
        2. AIStudio最小重试间隔是1秒
        3. AIStudio的retry_interval必须是整数
        """
        retry_interval = retry_config.get('retry_interval', 1000)
        max_retries = retry_config.get('max_retries', 3)
        
        # 确保retry_interval是数值类型（可能从YAML读取为字符串）
        if isinstance(retry_interval, str):
            try:
                retry_interval = float(retry_interval)
            except (ValueError, TypeError):
                retry_interval = 1000  # 使用默认值（1000ms = 1s）
        
        # 确保max_retries是整数类型
        if isinstance(max_retries, str):
            try:
                max_retries = int(max_retries)
            except (ValueError, TypeError):
                max_retries = 3  # 使用默认值
        
        # Dify的retry_interval单位是毫秒，转换为秒并向上取整
        retry_interval = math.ceil(retry_interval / 1000)
        
        # AIStudio最小重试间隔是1秒
        retry_interval = max(retry_interval, 1)
        
        return {
            'retry_enabled': retry_config.get('retry_enabled', False),
            'max_retries': max_retries,
            'retry_interval': retry_interval
        }
    
    def _convert_retrieval_config(self, retrieval_config: Dict) -> Dict:
        """
        转换知识检索配置
        注意：top_k的映射根据reranking_enable决定：
        - reranking_enable=true（rerank模型）: top_k -> top_k
        - reranking_enable=false（权重）: top_k -> weights_top_k
        """
        reranking_enable = retrieval_config.get('reranking_enable', False)
        dify_top_k = retrieval_config.get('top_k', 4)
        
        # 确保top_k是整数类型（可能从YAML读取为字符串）
        if isinstance(dify_top_k, str):
            try:
                dify_top_k = int(dify_top_k)
            except (ValueError, TypeError):
                dify_top_k = 4  # 使用默认值
        
        # 根据reranking_enable决定top_k的映射
        if reranking_enable:
            # 使用rerank模型时，top_k保持原值
            converted = {
                'top_k': dify_top_k,
                'weights_top_k': 10,  # 默认值
                'score_threshold': retrieval_config.get('score_threshold'),
                'reranking_mode': retrieval_config.get('reranking_mode', 'reranking_model'),
                'reranking_enable': True
            }
        else:
            # 使用权重模式时，top_k映射到weights_top_k
            converted = {
                'top_k': 4,  # 固定值
                'weights_top_k': dify_top_k,
                'score_threshold': retrieval_config.get('score_threshold'),
                'reranking_mode': retrieval_config.get('reranking_mode', 'weighted_score'),
                'reranking_enable': False
            }
        
        # 转换reranking_model
        if 'reranking_model' in retrieval_config:
            reranking_model = retrieval_config['reranking_model']
            converted['reranking_model'] = {
                'provider': reranking_model.get('provider', ''),
                'model': reranking_model.get('model', ''),
                'apiKey': 'test'  # 占位符，需要用户配置
            }
        else:
            converted['reranking_model'] = {
                'provider': '',
                'model': ''
            }
        
        return converted
    
    def _convert_template_variables(self, variables: List[Dict]) -> List[Dict]:
        """
        转换模板转换节点的变量
        Dify: variable, value_selector, value_type
        AIStudio: variable, value_selector (移除value_type)
        """
        converted_vars = []
        for var in variables:
            converted_var = {
                'variable': var.get('variable', ''),
                'value_selector': var.get('value_selector', [])
            }
            converted_vars.append(converted_var)
        
        return converted_vars
    
    def _convert_ifelse_cases(self, cases: List[Dict]) -> List[Dict]:
        """
        转换 if-else 节点的 cases，将 boolean 类型的条件值转换为字符串
        
        Args:
            cases: Dify DSL 中的 cases 列表
            
        Returns:
            转换后的 cases 列表，boolean 值被转换为字符串
        """
        import copy
        converted_cases = copy.deepcopy(cases)
        
        for case in converted_cases:
            conditions = case.get('conditions', [])
            for condition in conditions:
                # 如果条件的 varType 是 boolean，将 value 转换为字符串
                if condition.get('varType') == 'boolean':
                    value = condition.get('value')
                    if isinstance(value, bool):
                        # 将 Python boolean 转换为字符串 "true" 或 "false"
                        condition['value'] = 'true' if value else 'false'
                    elif value is not None and not isinstance(value, str):
                        # 其他非字符串类型，转换为字符串
                        condition['value'] = str(value).lower()
        
        return converted_cases
    
    def _convert_extractor_parameters(self, parameters: List[Dict]) -> List[Dict]:
        """
        转换参数提取器的参数列表
        Dify: description, name, options, required, type
        AIStudio: name, type, description, required (移除options)
        """
        converted_params = []
        for param in parameters:
            converted_param = {
                'name': param.get('name', ''),
                'type': param.get('type', 'string'),
                'description': param.get('description', ''),
                'required': param.get('required', False)
            }
            converted_params.append(converted_param)
        
        return converted_params
    
    def _convert_assigner_items(self, items: List[Dict]) -> List[Dict]:
        """
        转换变量赋值节点的items列表
        需要为每个item添加type字段，并转换operation名称
        """
        converted_items = []
        for item in items:
            converted_item = {
                'input_type': item.get('input_type', 'constant'),
                'operation': self._convert_assigner_operation(item.get('operation', 'set')),
                'value': item.get('value', ''),
                'variable_selector': item.get('variable_selector', []),
                'write_mode': item.get('write_mode', 'over-write'),
                'type': self._infer_assigner_item_type(item)
            }
            converted_items.append(converted_item)
        
        return converted_items
    
    def _convert_assigner_operation(self, operation: str) -> str:
        """
        转换assigner操作名称
        Dify使用kebab-case，AIStudio使用camelCase
        """
        operation_map = {
            'remove-first': 'removeFirst',
            'remove-last': 'removeLast',
        }
        return operation_map.get(operation, operation)
    
    def _infer_assigner_item_type(self, item: Dict) -> str:
        """
        推断assigner item的类型
        基于variable_selector和conversation_variables
        """
        variable_selector = item.get('variable_selector', [])
        
        # 如果variable_selector为空，使用默认类型
        if not variable_selector or len(variable_selector) < 2:
            return 'string'
        
        # 获取变量名
        var_name = variable_selector[1] if len(variable_selector) >= 2 else None
        if not var_name:
            return 'string'
        
        # 从conversation_variables中查找类型
        if hasattr(self, 'conversation_variables'):
            for var in self.conversation_variables:
                if var.get('name') == var_name:
                    value_type = var.get('value_type', 'string')
                    # 映射类型名称
                    if value_type == 'integer':
                        return 'number'
                    return value_type
        
        # 默认返回string
        return 'string'
    
    def _convert_agent_strategy_provider(self, agent_data: Dict) -> str:
        """转换agent策略提供者"""
        # Dify使用插件标识符，AIStudio使用简化名称
        provider = agent_data.get('agent_strategy_provider_name', '')
        
        # 如果包含mcp，映射为MCP Agent
        if 'mcp' in provider.lower():
            return 'MCP Agent'
        
        return 'MCP Agent'  # 默认值
    
    def _convert_agent_strategy_name(self, agent_data: Dict) -> str:
        """转换agent策略名称"""
        strategy = agent_data.get('agent_strategy_name', '')
        
        # function_calling策略保持不变
        if 'function' in strategy.lower():
            return 'function_calling'
        
        return 'function_calling'  # 默认值
    
    def _convert_agent_strategy_label(self, agent_data: Dict) -> str:
        """转换agent策略标签"""
        # AIStudio通常使用"MCP FunctionCalling"
        return 'MCP FunctionCalling'
    
    def _convert_agent_parameters(self, agent_data: Dict) -> Dict:
        """
        转换agent参数
        包括：model, mcp_server, instruction, query, maximum_iterations, tools
        """
        dify_params = agent_data.get('agent_parameters', {})
        aistudio_params = {}
        
        # 1. 转换model配置
        if 'model' in dify_params:
            model_param = dify_params['model']
            if model_param.get('type') == 'constant':
                model_value = model_param.get('value', {})
                aistudio_params['model'] = {
                    'type': 'constant',
                    'value': self._convert_agent_model(model_value)
                }
        
        # 2. 转换mcp_servers_config (JSON字符串) -> mcp_server (列表)
        if 'mcp_servers_config' in dify_params:
            mcp_config_param = dify_params['mcp_servers_config']
            if mcp_config_param.get('type') == 'constant':
                mcp_config_str = mcp_config_param.get('value', '{}')
                aistudio_params['mcp_server'] = {
                    'type': 'constant',
                    'value': self._convert_mcp_servers(mcp_config_str)
                }
        
        # 3. 转换instruction
        if 'instruction' in dify_params:
            aistudio_params['instruction'] = dify_params['instruction']
        
        # 4. 转换query
        if 'query' in dify_params:
            aistudio_params['query'] = dify_params['query']
        
        # 5. 添加maximum_iterations（AIStudio需要）
        aistudio_params['maximum_iterations'] = {
            'type': 'constant',
            'value': 5  # 默认值
        }
        
        # 6. 转换 tools（分离 Dify 插件工具和 MCP 工具）
        if 'tools' in dify_params:
            tools_param = dify_params['tools']
            if tools_param.get('type') == 'constant':
                dify_tools = tools_param.get('value', [])
                dify_plugin_tools, mcp_tools = self._convert_agent_tools(dify_tools)
                
                # Dify 插件工具放在 tools 字段
                aistudio_params['tools'] = {
                    'type': 'constant',
                    'value': dify_plugin_tools
                }
                
                # MCP 工具放在 mcp_server 字段
                if mcp_tools:
                    aistudio_params['mcp_server'] = {
                        'type': 'constant',
                        'value': mcp_tools
                    }
            else:
                # 非 constant 类型，设置为空列表
                aistudio_params['tools'] = {
                    'type': 'constant',
                    'value': []
                }
        else:
            # 没有 tools 字段，设置为空列表
            aistudio_params['tools'] = {
                'type': 'constant',
                'value': []
            }
        
        return aistudio_params
    
    def _convert_agent_tools(self, dify_tools: List[Dict]) -> tuple[List[Dict], List[Dict]]:
        """
        转换 Agent 节点的工具列表，分离 Dify 插件工具和 MCP 工具
        
        Args:
            dify_tools: Dify Agent 工具列表
            
        Returns:
            (dify_plugin_tools, mcp_tools): Dify 插件工具列表和 MCP 工具列表
        """
        dify_plugin_tools = []
        mcp_tools = []
        
        for tool in dify_tools:
            tool_type = tool.get('type')
            provider_name = tool.get('provider_name', '')
            tool_name = tool.get('tool_name', '')
            
            # 处理 MCP 工具
            if tool_type == 'mcp':
                mcp_tool = {
                    'provider_name': provider_name,
                    'tool_name': tool_name,
                    'tool_label': tool.get('tool_label', tool_name),
                    'enabled': tool.get('enabled', True),
                    'extra': tool.get('extra', {}),
                    'schemas': tool.get('schemas', {}),
                    'parameters': tool.get('parameters', {})
                }
                mcp_tools.append(mcp_tool)
                continue
            
            # 处理 builtin 类型的工具
            if tool_type != 'builtin':
                continue
            
            # 判断是否为插件工具（provider_name 包含斜杠）
            if '/' in provider_name:
                # 从 provider_name 提取 plugin_id
                parts = provider_name.split('/')
                if len(parts) >= 2:
                    plugin_id = '/'.join(parts[:2])
                    
                    # 检查插件是否在 plugin_map 中
                    if plugin_id in self.plugin_map:
                        plugin_info = self.plugin_map[plugin_id]
                        toolset_name = plugin_info.get_toolset_name()
                        
                        # 转换为 AIStudio 工具引用
                        aistudio_tool = {
                            'provider_name': toolset_name,
                            'tool_name': tool_name,
                            'tool_label': tool.get('tool_label', tool_name),
                            'enabled': tool.get('enabled', True),
                            'extra': tool.get('extra', {}),
                            'schemas': []
                        }
                        dify_plugin_tools.append(aistudio_tool)
                    else:
                        # 插件不在 plugin_map 中，记录错误并跳过
                        self.plugin_errors.append({
                            'pluginId': plugin_id,
                            'reason': f'Plugin not found in dependencies for agent tool: {tool_name}'
                        })
            else:
                # 非插件工具，跳过（或者可以保留为内置工具）
                pass
        
        return dify_plugin_tools, mcp_tools
    
    def _convert_agent_model(self, model_config: Dict) -> Dict:
        """
        转换agent中的模型配置
        注意：Agent模型配置不需要mode字段，只需要model字段
        """
        # 处理 None 的情况
        if model_config is None:
            model_config = {}
        
        provider = model_config.get('provider', '')
        model_name = model_config.get('model', '')
        
        # 处理 completion_params 可能为 None 的情况
        completion_params = model_config.get('completion_params')
        if completion_params is None:
            completion_params = {}
        
        # 使用之前的模型映射逻辑
        mapped_model = self._convert_model_config({
            'provider': provider,
            'name': model_name,
            'completion_params': completion_params
        })
        
        return {
            'provider': mapped_model['provider'],
            'model': mapped_model['name'],  # 只保留model字段
            'features': ['agent-thought', 'tool-call'],
            'url': '',
            'api_key': '',
            'type': 'model-selector',
            # 内部字段，供 converter_wrapper.js 生成 modelReferences
            '_agentrun_model_service_name': mapped_model.get('_agentrun_model_service_name', ''),
        }
    
    def _convert_mcp_servers(self, mcp_config_str: str) -> List[Dict]:
        """
        转换MCP服务器配置
        从JSON字符串转换为列表格式
        AIStudio要求provider_name统一为"manual"
        """
        import json
        
        try:
            mcp_config = json.loads(mcp_config_str)
        except:
            # 如果解析失败，返回空列表
            return []
        
        mcp_servers = []
        
        for server_name, server_config in mcp_config.items():
            transport = server_config.get('transport', 'sse')
            url = server_config.get('url', '')
            
            # 提取headers配置
            headers = server_config.get('headers', {})
            authorization = headers.get('Authorization', '') if headers else ''
            
            # AIStudio要求: provider_name统一为"manual", tool_name/tool_label使用server_name
            mcp_server = {
                'provider_name': 'manual',  # 统一使用manual
                'tool_name': server_name,  # 使用原始server_name
                'tool_label': server_name,
                'settings': {},  # 添加settings字段
                'extra': {},  # 添加extra字段
                'parameters': {
                    'timeout': 50,
                    'sse_read_timeout': 50,
                    'url': url,
                    'header': {
                        'Authorization': authorization
                    }
                },
                'enabled': True
            }
            
            mcp_servers.append(mcp_server)
        
        return mcp_servers
    
    def _calculate_parallel_position(self, region: ParallelRegion, 
                                     region_dify_nodes: Dict, 
                                     all_dify_nodes: List[Dict]) -> Tuple[Dict, Dict]:
        """
        计算并行容器的位置和大小
        
        基于expected.yaml的布局特点：
        - 标准padding: 左128, 右104, 上68, 下28-96
        - 节点间距: 充足的空间便于阅读
        
        Returns:
            (position, size)
        """
        # 获取trigger节点的位置
        trigger_node = next((n for n in all_dify_nodes if n['id'] == region.trigger_node), None)
        if not trigger_node:
            return ({'x': 600, 'y': 300}, {'width': 800, 'height': 500})
        
        trigger_pos = trigger_node.get('position', {'x': 0, 'y': 0})
        trigger_width = trigger_node.get('width', 244)
        
        # 计算并行区域内所有节点的边界
        min_x = float('inf')
        min_y = float('inf')
        max_x = float('-inf')
        max_y = float('-inf')
        
        node_count = 0
        for node in region_dify_nodes.values():
            pos = node.get('position', {'x': 0, 'y': 0})
            width = node.get('width', 244)
            height = node.get('height', 90)
            
            # 检查这个节点是否是嵌套并行的trigger
            # 如果是，需要考虑嵌套并行容器的实际尺寸
            is_nested_trigger = False
            for other_region in self.parallel_regions:
                if other_region.id != region.id and other_region.trigger_node == node['id']:
                    is_nested_trigger = True
                    # 嵌套容器会有额外的高度
                    # 预估：内容高度 + TOP_PADDING + BOTTOM_PADDING
                    height = node.get('height', 90) + 68 + 100 + 100  # 加上padding和额外的高度余量
                    break
            
            min_x = min(min_x, pos['x'])
            min_y = min(min_y, pos['y'])
            max_x = max(max_x, pos['x'] + width)
            max_y = max(max_y, pos['y'] + height)
            node_count += 1
        
        # 如果没有找到任何节点，使用默认值
        if min_x == float('inf'):
            min_x = trigger_pos['x'] + trigger_width + 50
            min_y = trigger_pos['y']
            max_x = min_x + 600
            max_y = min_y + 400
        
        # 并行容器位置：在trigger节点右侧
        parallel_x = trigger_pos['x'] + trigger_width + 60
        
        # 根据expected.yaml的padding设置：
        # 左padding: 128, 右padding: 104, 上padding: 68, 下padding: 80-100
        LEFT_PADDING = 128
        RIGHT_PADDING = 104
        TOP_PADDING = 68
        BOTTOM_PADDING = 100  # 确保足够的下边距
        
        # 内容宽度和高度
        content_width = max_x - min_x
        content_height = max_y - min_y
        
        # 检查是否有嵌套的并行区域
        # 如果有嵌套并行，需要为它们预留额外的空间（因为它们会被扩展）
        nested_count = 0
        for other_region in self.parallel_regions:
            if other_region.id != region.id and other_region.trigger_node in region.all_nodes:
                nested_count += 1
                # 嵌套并行容器会加上padding，需要为其预留额外的横向空间
                # 宽度：LEFT_PADDING + RIGHT_PADDING（嵌套容器的padding）
                content_width += LEFT_PADDING + RIGHT_PADDING
        
        # 并行容器总尺寸
        parallel_width = content_width + LEFT_PADDING + RIGHT_PADDING
        parallel_height = content_height + TOP_PADDING + BOTTOM_PADDING
        
        # 最小尺寸限制（确保容器足够大）
        parallel_width = max(parallel_width, 500)
        parallel_height = max(parallel_height, 300)
        
        # 并行容器Y位置：对齐到trigger节点，但要考虑内部节点需要的上padding
        parallel_y = min_y - TOP_PADDING
        
        return (
            {'x': parallel_x, 'y': parallel_y},
            {'width': parallel_width, 'height': parallel_height}
        )
    
    def _create_parallel_region(self, region: ParallelRegion, 
                               dify_nodes: List[Dict]) -> Tuple[Dict, List[Dict]]:
        """
        创建并行区域
        
        Returns:
            (parallel容器节点, 内部子节点列表)
        """
        # 查找region涉及的所有Dify节点
        region_dify_nodes = {
            node['id']: node 
            for node in dify_nodes 
            if node['id'] in region.all_nodes
        }
        
        # 创建全局节点查找字典（用于查找嵌套region的节点）
        all_dify_nodes = {
            node['id']: node 
            for node in dify_nodes
        }
        
        # 检查是否有嵌套的并行区域（内部节点也是其他region的触发点）
        nested_regions = []
        for other_region in self.parallel_regions:
            if other_region.id != region.id and other_region.trigger_node in region.all_nodes:
                nested_regions.append(other_region)
        
        # 计算并行区域的位置和大小
        parallel_position, parallel_size = self._calculate_parallel_position(
            region, region_dify_nodes, dify_nodes
        )
        
        # 获取触发节点的title
        trigger_node = next((node for node in dify_nodes if node['id'] == region.trigger_node), None)
        trigger_title = trigger_node['data'].get('title', region.trigger_node) if trigger_node else region.trigger_node
        
        # 根据 sourceHandle 生成标题后缀
        node_type = trigger_node.get('data', {}).get('type') if trigger_node else None
        if node_type == 'if-else':
            if region.source_handle == 'true':
                title_suffix = '_if_parallel'
            elif region.source_handle == 'false':
                title_suffix = '_else_parallel'
            else:
                # 处理 elseif 分支：查找 case_id 在 cases 数组中的索引
                cases = trigger_node.get('data', {}).get('cases', [])
                case_index = -1
                for i, case in enumerate(cases):
                    if case.get('case_id') == region.source_handle or case.get('id') == region.source_handle:
                        case_index = i
                        break
                
                # 第一个 case 是 'true' (if)，从第二个开始是 elseif
                if case_index > 0:
                    title_suffix = f'_elseif{case_index}_parallel'
                else:
                    # 如果找不到，使用截取的 sourceHandle
                    handle_short = region.source_handle[:8] if len(region.source_handle) > 8 else region.source_handle
                    title_suffix = f'_{handle_short}_parallel'
        elif region.source_handle == 'source':
            title_suffix = '_parallel'
        else:
            title_suffix = f'_{region.source_handle}_parallel'
        
        # 检查trigger节点是否在迭代或并行容器内
        trigger_is_in_iteration = trigger_node.get('data', {}).get('isInIteration', False) if trigger_node else False
        trigger_iteration_id = trigger_node.get('data', {}).get('iteration_id') if trigger_node else None
        trigger_is_in_parallel = trigger_node.get('data', {}).get('isInParallel', False) if trigger_node else False
        trigger_parallel_id = trigger_node.get('data', {}).get('parallel_id') if trigger_node else None
        
        # 创建parallel容器节点
        parallel_node_data = {
            'type': 'parallel',
            'title': f'{trigger_title}{title_suffix}',
            'desc': '',
            'start_node_id': f'{region.id}start',
            'iterator_selector': [],
            'output_selector': [],
            '_children': [],
            '_parallelChildren': [],
            'is_parallel': False,
            'parallel_nums': 10,
            'error_handle_mode': 'terminated',
            'selected': False,
            '_connectedSourceHandleIds': ['source'],
            '_connectedTargetHandleIds': ['target'],
            '_isEntering': False,
            '_inParallelHovering': False,
            '_waitingRun': False
        }
        
        # 如果trigger节点在迭代内，parallel容器也应该标记为在迭代内
        if trigger_is_in_iteration and trigger_iteration_id:
            parallel_node_data['isInIteration'] = True
            parallel_node_data['iteration_id'] = trigger_iteration_id
            parallel_node_data['isMultiLayerNested'] = True
        
        # 如果trigger节点在并行内，parallel容器也应该标记为在并行内
        if trigger_is_in_parallel and trigger_parallel_id:
            parallel_node_data['isInParallel'] = True
            parallel_node_data['parallel_id'] = trigger_parallel_id
        
        parallel_node = {
            'id': region.id,
            'type': 'custom',
            'data': parallel_node_data,
            'position': parallel_position,
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'zIndex': 1002 if trigger_is_in_iteration else 1,
            'positionAbsolute': parallel_position.copy(),
            'width': parallel_size['width'],
            'height': parallel_size['height'],
            'selected': False
        }
        
        # 如果在迭代内，设置parentId
        if trigger_is_in_iteration and trigger_iteration_id:
            parallel_node['parentId'] = trigger_iteration_id
        
        # 创建子节点列表
        children_nodes = []
        parallel_children_info = []
        
        # 计算每个分支的实际高度，用于动态布局
        branch_heights = []
        for branch in region.branches:
            # 计算这个分支内所有节点的最大高度
            # 需要区分嵌套容器是水平布局还是垂直布局
            nested_containers_height = 0  # 垂直布局的嵌套容器累加高度
            nested_count = 0
            max_regular_height = 0
            
            for node_id in branch.nodes:
                if node_id in region_dify_nodes:
                    dify_node = region_dify_nodes[node_id]
                    node_height = dify_node.get('height', 90)
                    node_y = dify_node.get('position', {}).get('y', 0)
                    
                    # 检查这个节点是否会触发嵌套并行容器
                    is_nested_trigger = any(nr.trigger_node == node_id for nr in nested_regions)
                    if is_nested_trigger:
                        # 找到对应的嵌套region并获取其容器的高度
                        nested_region = next(nr for nr in nested_regions if nr.trigger_node == node_id)
                        
                        # 关键：判断嵌套容器是水平布局还是垂直布局
                        # 检查嵌套region第一个分支的第一个节点的Y坐标
                        is_horizontal_layout = False
                        if nested_region.branches:
                            first_nested_branch = nested_region.branches[0]
                            if first_nested_branch.nodes:
                                first_nested_node_id = first_nested_branch.start_node_id
                                # 使用all_dify_nodes而不是region_dify_nodes来查找嵌套节点
                                if first_nested_node_id in all_dify_nodes:
                                    first_nested_node = all_dify_nodes[first_nested_node_id]
                                    first_nested_y = first_nested_node.get('position', {}).get('y', 0)
                                    # 如果嵌套节点的Y坐标和触发节点接近（差值小于触发节点高度+边距）
                                    # 则判断为水平布局
                                    y_diff = abs(first_nested_y - node_y)
                                    threshold = node_height + 30  # 触发节点高度 + 合理边距
                                    if y_diff < threshold:
                                        is_horizontal_layout = True
                        
                        if is_horizontal_layout:
                            # 水平布局：嵌套容器在trigger节点右侧
                            # 只计算trigger节点本身的高度，嵌套容器不增加分支的垂直高度
                            max_regular_height = max(max_regular_height, node_height)
                        else:
                            # 垂直布局：嵌套容器在trigger节点下方
                            # 需要累加嵌套容器的高度
                            nested_branch_height = 0
                            for nested_branch in nested_region.branches:
                                # 计算嵌套分支的节点高度
                                nested_max_height = 0
                                for nested_node_id in nested_branch.nodes:
                                    if nested_node_id in all_dify_nodes:
                                        nested_max_height = max(nested_max_height, all_dify_nodes[nested_node_id].get('height', 90))
                                # 每个嵌套分支至少100像素
                                nested_branch_height += max(nested_max_height + 30, 100)
                            # 嵌套容器高度 = 基础padding + 所有分支高度
                            nested_height = 136 + nested_branch_height
                            # 累加trigger节点高度和嵌套容器高度
                            nested_containers_height += node_height + nested_height
                            nested_count += 1
                    else:
                        # 普通节点，取最大高度
                        max_regular_height = max(max_regular_height, node_height)
            
            # 分支总高度 = 嵌套容器累加高度 + 普通节点最大高度
            max_height = nested_containers_height + max_regular_height if nested_count > 0 else max_regular_height
            
            # 优化：更紧凑的分支间隔
            # 如果有垂直布局的嵌套容器，padding适当增加；否则使用最小padding
            if nested_count > 0:
                # 有垂直嵌套容器时，增加40像素的上下padding
                final_height = max_height + 40
            else:
                # 普通节点或水平嵌套，增加30像素的上下padding，最小100像素
                final_height = max(max_height + 30, 100)
            
            branch_heights.append(final_height)
            branch_info = f"分支 {region.branches.index(branch)}"
            if nested_count > 0:
                branch_info += f" - 垂直嵌套={nested_count}, 嵌套高={nested_containers_height}"
            else:
                branch_info += f" - 普通节点, 最大高={max_regular_height}"
            branch_info += f", 最终={final_height}px"
            print(f"DEBUG [{region.id}]: {branch_info}")
        
        # 为每个分支创建parallel-start节点和转换内部节点
        current_y = 68  # 第一个分支的起始Y坐标
        for idx, branch in enumerate(region.branches):
            start_node_id = f'{region.id}start_{branch.start_node_id}' if idx > 0 else f'{region.id}start'
            
            # 创建parallel-start节点的相对位置
            start_relative_pos = {'x': 24, 'y': current_y}
            
            # 创建parallel-start节点
            # zIndex 设置为 1003，与嵌套容器（loop/parallel）的 zIndex 相同
            # 这确保 parallel-start 能正确显示在并行容器内
            start_node_data = {
                'title': '',
                'desc': '',
                'type': 'parallel-start',
                'isInParallel': True,
                'parallel_start_id': start_node_id,
                'selected': False,
                '_connectedSourceHandleIds': ['source'],
                '_connectedTargetHandleIds': [],
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False
            }
            
            # 如果parallel容器在迭代内，parallel-start也应该标记为在迭代内
            is_in_iteration = parallel_node['data'].get('isInIteration', False)
            if is_in_iteration:
                start_node_data['isInIteration'] = True
                iteration_id = parallel_node['data'].get('iteration_id')
                if iteration_id:
                    start_node_data['iteration_id'] = iteration_id
            
            # 确定zIndex：如果parallel容器在迭代内，parallel-start的zIndex应该是1002
            # 否则是1003（普通并行容器内的parallel-start）
            start_zindex = 1002 if is_in_iteration else 1003
            print(f"DEBUG parallel-start {start_node_id}: is_in_iteration={is_in_iteration}, zIndex={start_zindex}")
            
            start_node = {
                'id': start_node_id,
                'type': 'custom-parallel-start',
                'data': start_node_data,
                'position': start_relative_pos,
                'targetPosition': 'left',
                'sourcePosition': 'right',
                'zIndex': start_zindex,
                'parentId': region.id,
                'selectable': idx > 0,
                'draggable': False,
                'positionAbsolute': {
                    'x': parallel_node['position']['x'] + start_relative_pos['x'],
                    'y': parallel_node['position']['y'] + start_relative_pos['y']
                },
                'width': 44,
                'height': 48
            }
            children_nodes.append(start_node)
            parallel_node['data']['_children'].append(start_node_id)
            
            # 转换分支内的节点
            branch_children = []
            for node_id in branch.nodes:
                # 检查这个节点是否是嵌套并行的触发点
                is_nested_trigger = any(nr.trigger_node == node_id for nr in nested_regions)
                
                if is_nested_trigger:
                    # 这个节点会触发嵌套并行，需要把它的parallel容器作为子节点
                    nested_region = next(nr for nr in nested_regions if nr.trigger_node == node_id)
                    
                    # 先转换触发节点本身
                    if node_id in region_dify_nodes:
                        dify_node = region_dify_nodes[node_id]
                        converted = self._convert_single_node(dify_node, parent_id=region.id)
                        converted['data']['parallel_start_id'] = start_node_id
                        
                        # 调整位置为相对于parallel容器的坐标
                        # 分支的第一个节点：X固定为128（紧跟parallel-start），Y与parallel-start对齐
                        abs_pos = converted['position']
                        parallel_pos = parallel_node['position']
                        LEFT_PADDING = 128
                        
                        # 如果这是分支的起始节点，使用固定X=128
                        if node_id == branch.start_node_id:
                            relative_pos = {
                                'x': LEFT_PADDING,
                                'y': start_relative_pos['y']
                            }
                        else:
                            # 非第一个节点，使用原来的计算方式
                            relative_pos = {
                                'x': abs_pos['x'] - parallel_pos['x'] + LEFT_PADDING,
                                'y': abs_pos['y'] - parallel_pos['y']
                            }
                            
                            # 如果计算出的Y坐标小于分支的parallel-start Y坐标,
                            # 说明这个节点在分支重新布局后应该在start节点之后
                            if relative_pos['y'] < start_relative_pos['y']:
                                # 从Dify DSL中获取这个节点相对于start_node的Y偏移
                                start_node_dify = region_dify_nodes.get(branch.start_node_id)
                                if start_node_dify:
                                    y_offset = abs_pos['y'] - start_node_dify['position']['y']
                                    # 保留相对偏移,但基于新的start位置
                                    relative_pos['y'] = start_relative_pos['y'] + max(0, y_offset)
                        
                        converted['position'] = relative_pos
                        converted['positionAbsolute'] = {
                            'x': parallel_pos['x'] + relative_pos['x'],
                            'y': parallel_pos['y'] + relative_pos['y']
                        }
                        
                        # 设置节点的 zIndex
                        # 容器类型节点（loop, iteration）设置更高的 zIndex
                        node_type = dify_node['data'].get('type', '')
                        if node_type in ['loop', 'iteration']:
                            converted['zIndex'] = 1003
                            # 容器类型节点需要明确设置这些属性
                            converted['data']['isInIteration'] = False
                            converted['data']['isInLoop'] = False
                        else:
                            converted['zIndex'] = 1002
                        
                        children_nodes.append(converted)
                        parallel_node['data']['_children'].append(node_id)
                        branch_children.append(node_id)
                    
                    # 然后将嵌套的parallel容器也作为子节点，并设置parentId
                    # 这会在后续处理嵌套region时完成
                    
                elif node_id in region_dify_nodes:
                    dify_node = region_dify_nodes[node_id]
                    converted = self._convert_single_node(dify_node, parent_id=region.id)
                    converted['data']['parallel_start_id'] = start_node_id
                    
                    # 调整位置为相对于parallel容器的坐标
                    # 分支的第一个节点：X固定为128（紧跟parallel-start），Y与parallel-start对齐
                    abs_pos = converted['position']
                    parallel_pos = parallel_node['position']
                    LEFT_PADDING = 128
                    
                    # 如果这是分支的起始节点，使用固定X=128
                    if node_id == branch.start_node_id:
                        relative_pos = {
                            'x': LEFT_PADDING,
                            'y': start_relative_pos['y']
                        }
                    else:
                        # 非第一个节点，使用原来的计算方式
                        relative_pos = {
                            'x': abs_pos['x'] - parallel_pos['x'] + LEFT_PADDING,
                            'y': abs_pos['y'] - parallel_pos['y']
                        }
                        
                        # 如果计算出的Y坐标小于分支的parallel-start Y坐标,
                        # 说明这个节点在分支重新布局后应该在start节点之后
                        if relative_pos['y'] < start_relative_pos['y']:
                            # 从Dify DSL中获取这个节点相对于start_node的Y偏移
                            start_node_dify = region_dify_nodes.get(branch.start_node_id)
                            if start_node_dify:
                                y_offset = abs_pos['y'] - start_node_dify['position']['y']
                                # 保留相对偏移,但基于新的start位置
                                relative_pos['y'] = start_relative_pos['y'] + max(0, y_offset)
                    
                    
                    converted['position'] = relative_pos
                    converted['positionAbsolute'] = {
                        'x': parallel_pos['x'] + relative_pos['x'],
                        'y': parallel_pos['y'] + relative_pos['y']
                    }
                    
                    # 设置节点的 zIndex
                    # 容器类型节点（loop, iteration）设置更高的 zIndex
                    node_type = dify_node['data'].get('type', '')
                    if node_type in ['loop', 'iteration']:
                        converted['zIndex'] = 1003
                        # 容器类型节点需要明确设置这些属性
                        converted['data']['isInIteration'] = False
                        converted['data']['isInLoop'] = False
                    else:
                        converted['zIndex'] = 1002
                    
                    children_nodes.append(converted)
                    parallel_node['data']['_children'].append(node_id)
                    branch_children.append(node_id)
            
            # 记录分支结构
            parallel_children_info.append({
                'parallelStartNodeId': start_node_id,
                'parallelChildren': branch_children
            })
            
            # 更新下一个分支的起始Y坐标
            if idx < len(region.branches) - 1:
                current_y += branch_heights[idx]
                print(f"DEBUG [{region.id}]: 分支 {idx} 完成，current_y 更新为 {current_y} (增加 {branch_heights[idx]})")
        
        parallel_node['data']['_parallelChildren'] = parallel_children_info
        
        return parallel_node, children_nodes
    
    def _is_iteration_in_parallel(self, iteration_id: str) -> bool:
        """
        检查一个迭代容器是否在并行容器内部
        
        Args:
            iteration_id: 迭代容器的节点ID
            
        Returns:
            True 如果迭代容器在并行容器内
        """
        nodes = self.aistudio_dsl['workflow']['graph']['nodes']
        iter_node = next((n for n in nodes if n['id'] == iteration_id), None)
        if iter_node:
            return iter_node.get('data', {}).get('isInParallel', False)
        return False
    
    def _is_loop_in_parallel(self, loop_id: str) -> bool:
        """
        检查一个循环容器是否在并行容器内部
        
        Args:
            loop_id: 循环容器的节点ID
            
        Returns:
            True 如果循环容器在并行容器内
        """
        nodes = self.aistudio_dsl['workflow']['graph']['nodes']
        loop_node = next((n for n in nodes if n['id'] == loop_id), None)
        if loop_node:
            return loop_node.get('data', {}).get('isInParallel', False)
        return False
    
    def _is_edge_in_multi_layer_nesting(self, edge: Dict) -> bool:
        """
        检查一条边是否处于多层嵌套中（迭代/循环在并行容器内）
        
        当迭代容器在并行容器内时，迭代内部的边需要更高的 zIndex (2004)
        才能显示在并行容器 (zIndex=1003) 之上。
        
        Args:
            edge: 转换后的边数据
            
        Returns:
            True 如果边处于多层嵌套中
        """
        edge_data = edge.get('data', {})
        
        # 检查迭代内的边
        if edge_data.get('isInIteration', False):
            iteration_id = edge_data.get('iteration_id')
            if iteration_id and self._is_iteration_in_parallel(iteration_id):
                return True
        
        # 检查循环内的边
        if edge_data.get('isInLoop', False):
            loop_id = edge_data.get('loop_id')
            if loop_id and self._is_loop_in_parallel(loop_id):
                return True
        
        return False
    
    def _convert_edges(self):
        """
        转换边
        
        处理逻辑：
        1. 跳过并行触发边（已由parallel-start替代）
        2. 跳过涉及被删除的loop子节点的边
        3. 转换parallel内部的边
        4. 转换parallel外部的边
        5. 添加parallel-start到第一个节点的边
        """
        dify_edges = self.dify_dsl.get('workflow', {}).get('graph', {}).get('edges', [])
        aistudio_edges = []
        
        # 收集并行触发边（需要跳过）
        parallel_trigger_edges = set()
        for region in self.parallel_regions:
            for branch in region.branches:
                # 从trigger_node到branch start的边
                parallel_trigger_edges.add((region.trigger_node, branch.start_node_id))
        
        # 收集从并行区域内部到汇聚节点的边（需要跳过）
        parallel_to_merge_edges = set()
        for region in self.parallel_regions:
            for node in region.all_nodes:
                for merge_node in region.merge_nodes:
                    parallel_to_merge_edges.add((node, merge_node))
        
        for edge in dify_edges:
            source = edge['source']
            target = edge['target']
            
            # 跳过并行触发边
            if (source, target) in parallel_trigger_edges:
                continue
            
            # 跳过涉及被删除的loop子节点的边
            if source in self.loop_starts_to_skip or target in self.loop_starts_to_skip:
                continue
            
            # 跳过从并行区域内部到汇聚节点的边（这些边会被并行容器到汇聚节点的边替代）
            if (source, target) in parallel_to_merge_edges:
                continue
            
            # 转换边
            # 获取 edge data，如果不存在则使用默认值
            edge_data = edge.get('data', {})
            
            converted_edge = {
                'id': edge['id'],
                'type': 'custom',
                'source': source,
                'sourceHandle': edge.get('sourceHandle', 'source'),
                'target': target,
                'targetHandle': edge.get('targetHandle', 'target'),
                'data': {
                    'sourceType': edge_data.get('sourceType', 'custom'),
                    'targetType': edge_data.get('targetType', 'custom'),
                    'isInIteration': edge_data.get('isInIteration', False),
                    'isInLoop': edge_data.get('isInLoop', False),
                    'isInParallel': False
                },
                'zIndex': edge.get('zIndex', 0),
                'selected': False
            }
            
            # 保留iteration_id和loop_id
            if 'iteration_id' in edge_data:
                converted_edge['data']['iteration_id'] = edge_data['iteration_id']
            if 'loop_id' in edge_data:
                converted_edge['data']['loop_id'] = edge_data['loop_id']
            
            # 检查source和target节点类型，如果被转换为pass，更新边的类型
            source_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == source), None)
            target_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == target), None)
            
            if source_node and source_node['data'].get('type') == 'pass':
                converted_edge['data']['sourceType'] = 'pass'
            if target_node and target_node['data'].get('type') == 'pass':
                converted_edge['data']['targetType'] = 'pass'
            
            # 如果source和target都在同一个parallel中
            source_region = self.node_to_parallel.get(source)
            target_region = self.node_to_parallel.get(target)
            
            if source_region and source_region == target_region:
                converted_edge['data']['isInParallel'] = True
                converted_edge['data']['parallel_id'] = source_region.id
                
                # 判断这个parallel region是否是嵌套的
                # 如果trigger_node在其他region的all_nodes中，说明是嵌套parallel
                is_nested = False
                for other_region in self.parallel_regions:
                    if other_region.id != source_region.id:
                        if source_region.trigger_node in other_region.all_nodes:
                            is_nested = True
                            break
                
                # 嵌套parallel容器内部的边需要更高的zIndex (2004) 才能显示在嵌套容器 (1003) 之上
                converted_edge['zIndex'] = 2004 if is_nested else 1002
            
            # 确保循环/迭代容器内的边有正确的 zIndex
            # 循环内的边（isInLoop=True）和迭代内的边（isInIteration=True）应该是 zIndex=1002
            # 这是为了确保边能正确显示在容器（zIndex=1003）内部
            # 特殊情况：如果迭代容器本身在并行容器内（多层嵌套），边需要 zIndex=2004
            if converted_edge['data'].get('isInLoop', False) or converted_edge['data'].get('isInIteration', False):
                # 检查是否是多层嵌套（迭代/循环在并行容器内）
                is_multi_layer = self._is_edge_in_multi_layer_nesting(converted_edge)
                if is_multi_layer:
                    converted_edge['zIndex'] = 2004
                    converted_edge['data']['isMultiLayerNested'] = True
                elif converted_edge['zIndex'] == 0:
                    converted_edge['zIndex'] = 1002
            
            aistudio_edges.append(converted_edge)
        
        # 添加trigger -> parallel的边
        for region in self.parallel_regions:
            # 获取trigger节点的实际类型（从转换后的节点中获取）
            trigger_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == region.trigger_node), None)
            source_type = trigger_node['data'].get('type', 'custom') if trigger_node else 'custom'
            
            # 检查trigger节点是否在另一个并行容器内
            trigger_in_parallel = self.node_to_parallel.get(region.trigger_node)
            is_in_parallel = trigger_in_parallel is not None
            parent_parallel_id = trigger_in_parallel.id if trigger_in_parallel else None
            
            # 判断目标parallel region是否是嵌套的
            is_nested = False
            for other_region in self.parallel_regions:
                if other_region.id != region.id and region.trigger_node in other_region.all_nodes:
                    is_nested = True
                    break
            
            # 检查trigger节点是否在迭代容器内
            trigger_in_iteration = False
            iteration_id = None
            if trigger_node and 'parentId' in trigger_node:
                parent_id = trigger_node['parentId']
                # 查找父节点（从原始 Dify DSL 中查找）
                dify_nodes = self.dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
                parent_node = next((n for n in dify_nodes if n['id'] == parent_id), None)
                if parent_node and parent_node.get('data', {}).get('type') == 'iteration':
                    trigger_in_iteration = True
                    iteration_id = parent_id
            
            # 计算 zIndex
            # - 嵌套parallel容器内的边: 2004 (最高)
            # - 迭代在并行内（多层嵌套）的边: 2004
            # - 并行容器内的边: 1002
            # - 迭代容器内的边: 1002
            # - 普通边: 0
            is_multi_layer = trigger_in_iteration and iteration_id and self._is_iteration_in_parallel(iteration_id)
            if is_in_parallel and is_nested:
                z_index = 2004
            elif is_multi_layer:
                z_index = 2004
            elif is_in_parallel or trigger_in_iteration:
                z_index = 1002
            else:
                z_index = 0
            
            edge_data = {
                'sourceType': source_type,
                'targetType': 'parallel',
                'isInIteration': trigger_in_iteration,
                'isInLoop': False,
                'isInParallel': is_in_parallel
            }
            
            # 如果在迭代容器内，添加iteration_id
            if trigger_in_iteration and iteration_id:
                edge_data['iteration_id'] = iteration_id
            
            # 如果在并行容器内，添加parallel_id
            if is_in_parallel and parent_parallel_id:
                edge_data['parallel_id'] = parent_parallel_id
            
            edge = {
                'id': f'{region.trigger_node}-{region.source_handle}-{region.id}-target',
                'type': 'custom',
                'source': region.trigger_node,
                'sourceHandle': region.source_handle,
                'target': region.id,
                'targetHandle': 'target',
                'data': edge_data,
                'zIndex': z_index,
                'selected': False
            }
            aistudio_edges.append(edge)
        
        # 添加parallel-start -> 第一个节点的边
        for region in self.parallel_regions:
            # 判断这个parallel region是否是嵌套的
            is_nested = False
            for other_region in self.parallel_regions:
                if other_region.id != region.id and region.trigger_node in other_region.all_nodes:
                    is_nested = True
                    break
            
            for branch in region.branches:
                # 获取目标节点的实际类型（从转换后的节点中获取）
                target_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == branch.start_node_id), None)
                target_type = target_node['data'].get('type', 'custom') if target_node else 'custom'
                
                # 检查并行容器是否在迭代容器内
                parallel_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == region.id), None)
                is_in_iteration = False
                iteration_id = None
                if parallel_node:
                    is_in_iteration = parallel_node.get('data', {}).get('isInIteration', False)
                    iteration_id = parallel_node.get('data', {}).get('iteration_id')
                
                edge_data = {
                    'sourceType': 'parallel-start',
                    'targetType': target_type,
                    'isInIteration': is_in_iteration,
                    'isInLoop': False,
                    'isInParallel': True,
                    'parallel_id': region.id
                }
                
                # 如果在迭代容器内，添加iteration_id
                if is_in_iteration and iteration_id:
                    edge_data['iteration_id'] = iteration_id
                
                start_id = f'{region.id}start_{branch.start_node_id}' if region.branches.index(branch) > 0 else f'{region.id}start'
                
                # 计算边的 zIndex
                # 1. 嵌套 parallel 容器内的边需要更高的 zIndex (2004)
                # 2. 如果目标是容器类型（loop, iteration），也需要更高的 zIndex (2004)
                #    因为容器的 zIndex 是 1003，边需要比容器更高才能正确显示
                # 3. 如果 parallel 在迭代内，且迭代在并行内（多层嵌套），需要 zIndex 2004
                is_multi_layer = is_in_iteration and iteration_id and self._is_iteration_in_parallel(iteration_id)
                edge_z_index = 1002
                if is_nested:
                    edge_z_index = 2004
                elif is_multi_layer:
                    edge_z_index = 2004
                elif target_type in ['loop', 'iteration']:
                    edge_z_index = 2004
                
                edge = {
                    'id': f'{start_id}-source-{branch.start_node_id}-target',
                    'type': 'custom',
                    'source': start_id,
                    'sourceHandle': 'source',
                    'target': branch.start_node_id,
                    'targetHandle': 'target',
                    'data': edge_data,
                    'zIndex': edge_z_index,
                    'selected': False
                }
                aistudio_edges.append(edge)
        
        # 添加parallel -> 汇聚节点的边
        # 注意：只有顶层并行容器才应该连接到汇聚节点
        # 嵌套的并行容器不应该直接连接到外部的汇聚节点
        for region in self.parallel_regions:
            # 检查这个并行容器是否是嵌套的
            is_nested = False
            for other_region in self.parallel_regions:
                if other_region.id != region.id and region.trigger_node in other_region.all_nodes:
                    is_nested = True
                    break
            
            # 如果是嵌套的并行容器，跳过添加到汇聚节点的边
            if is_nested:
                continue
            
            for merge_node in region.merge_nodes:
                # 获取汇聚节点的实际类型（从转换后的节点中获取）
                target_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == merge_node), None)
                target_type = target_node['data'].get('type', 'custom') if target_node else 'custom'
                
                # 检查并行容器是否在迭代容器内
                parallel_node = next((n for n in self.aistudio_dsl['workflow']['graph']['nodes'] if n['id'] == region.id), None)
                is_in_iteration = False
                iteration_id = None
                if parallel_node:
                    is_in_iteration = parallel_node.get('data', {}).get('isInIteration', False)
                    iteration_id = parallel_node.get('data', {}).get('iteration_id')
                
                edge_data = {
                    'sourceType': 'parallel',
                    'targetType': target_type,
                    'isInIteration': is_in_iteration,
                    'isInLoop': False,
                    'isInParallel': False
                }
                
                # 如果在迭代容器内，添加iteration_id
                if is_in_iteration and iteration_id:
                    edge_data['iteration_id'] = iteration_id
                
                # 计算 zIndex
                # 如果在迭代容器内且迭代在并行容器内（多层嵌套），使用 2004
                # 否则如果在迭代容器内，使用 1002
                is_multi_layer = is_in_iteration and iteration_id and self._is_iteration_in_parallel(iteration_id)
                z_index = 2004 if is_multi_layer else (1002 if is_in_iteration else 0)
                
                edge = {
                    'id': f'{region.id}-source-{merge_node}-target',
                    'type': 'custom',
                    'source': region.id,
                    'sourceHandle': 'source',
                    'target': merge_node,
                    'targetHandle': 'target',
                    'data': edge_data,
                    'zIndex': z_index,
                    'selected': False
                }
                aistudio_edges.append(edge)
        
        self.aistudio_dsl['workflow']['graph']['edges'] = aistudio_edges
    
    def _adjust_successor_positions(self):
        """
        调整parallel容器后继节点的位置，避免被容器覆盖
        
        算法：
        1. 找到所有parallel容器
        2. 通过edges找到容器的后继节点
        3. 如果后继节点被容器覆盖，调整其X坐标到容器右侧
        """
        nodes = self.aistudio_dsl['workflow']['graph']['nodes']
        edges = self.aistudio_dsl['workflow']['graph']['edges']
        
        # 构建节点映射
        node_map = {n['id']: n for n in nodes}
        
        # 找到所有parallel容器
        parallel_containers = [n for n in nodes if n['data'].get('type') == 'parallel']
        
        for parallel in parallel_containers:
            parallel_id = parallel['id']
            parallel_left = parallel['position']['x']
            parallel_right = parallel_left + parallel['width']
            parallel_top = parallel['position']['y']
            parallel_bottom = parallel_top + parallel['height']
            
            # 找到parallel容器的后继节点
            # 查找source为parallel_id的边
            for edge in edges:
                if edge['source'] == parallel_id:
                    successor_id = edge['target']
                    successor = node_map.get(successor_id)
                    
                    if successor and successor['data'].get('type') != 'end':
                        # 检查后继节点是否被parallel容器覆盖
                        succ_x = successor['position']['x']
                        succ_y = successor['position']['y']
                        succ_width = successor.get('width', 244)
                        succ_height = successor.get('height', 100)
                        succ_right = succ_x + succ_width
                        succ_bottom = succ_y + succ_height
                        
                        # 检查X轴重叠
                        x_overlap = not (succ_right < parallel_left or parallel_right < succ_x)
                        # 检查Y轴重叠
                        y_overlap = not (succ_bottom < parallel_top or parallel_bottom < succ_y)
                        
                        # 如果重叠，调整后继节点的X坐标
                        if x_overlap and y_overlap:
                            # 将后继节点放置在parallel容器右侧，保持60px的间距
                            new_x = parallel_right + 60
                            successor['position']['x'] = new_x
                            successor['positionAbsolute']['x'] = new_x
                            
                            # 如果这个后继节点也有后继节点，递归调整
                            # （但这里我们只调整一级，避免过度调整）
    
    def _calculate_end_node_position(self, leaf_node_ids: List[str], nodes: List[Dict]) -> Dict:
        """
        计算end节点的位置
        基于最右边的叶子节点的位置
        """
        max_x = 0
        total_y = 0
        count = 0
        
        for node in nodes:
            if node['id'] in leaf_node_ids:
                pos = node.get('position', {'x': 0, 'y': 0})
                width = node.get('width', 244)
                
                # 找到最右边的节点
                node_right = pos['x'] + width
                max_x = max(max_x, node_right)
                
                # 累计y坐标用于计算平均值
                total_y += pos['y']
                count += 1
        
        # end节点位置：最右边节点的右侧300px，y坐标取平均值
        end_x = max_x + 300 if max_x > 0 else 1500
        end_y = total_y / count if count > 0 else 400
        
        return {'x': end_x, 'y': end_y}
    
    def _add_end_node(self):
        """添加AIStudio必需的结束节点"""
        nodes = self.aistudio_dsl['workflow']['graph']['nodes']
        
        # 优化策略1：当有answer节点时，不输出结束节点
        # answer节点本身就是工作流的终点，不需要额外的end节点
        has_answer_node = any(node.get('data', {}).get('type') == 'answer' for node in nodes)
        
        if has_answer_node:
            print("  ℹ️  跳过创建 end 节点（工作流中存在 answer 节点）")
            return
        
        # 优化策略2：当已经有end节点时，不输出新的结束节点
        # 如果 Dify DSL 中已经定义了 end 节点，就不需要自动创建
        has_end_node = any(node.get('data', {}).get('type') == 'end' for node in nodes)
        
        if has_end_node:
            print("  ℹ️  跳过创建 end 节点（工作流中已存在 end 节点）")
            return
        
        # 查找没有outgoing edges的节点
        edges = self.aistudio_dsl['workflow']['graph']['edges']
        
        has_outgoing = {edge['source'] for edge in edges}
        all_nodes = {node['id'] for node in nodes}
        
        leaf_nodes = all_nodes - has_outgoing
        
        # 排除以下类型的节点：
        # 1. 并行内部的节点（它们不应该连接到end节点）
        # 2. custom-note 节点（注释节点，不是工作流的一部分）
        filtered_leaf_nodes = []
        for node in nodes:
            node_id = node['id']
            if node_id in leaf_nodes:
                # 检查是否是并行内部的节点
                has_parent = 'parentId' in node
                is_in_parallel = node.get('data', {}).get('isInParallel', False)
                
                # 检查是否是 custom-note 节点
                is_note = node.get('type') == 'custom-note'
                
                # 只添加不在并行内部且不是注释的叶子节点
                if not has_parent and not is_in_parallel and not is_note:
                    filtered_leaf_nodes.append(node_id)
        
        if not filtered_leaf_nodes:
            return
        
        # 计算end节点的位置（基于最右边的叶子节点）
        end_position = self._calculate_end_node_position(filtered_leaf_nodes, nodes)
        
        # 创建end节点
        end_node = {
            'id': 'end_node',
            'type': 'custom',
            'data': {
                'type': 'end',
                'title': '结束',
                'desc': '',
                'outputs': [],
                'selected': False,
                '_connectedSourceHandleIds': [],
                '_connectedTargetHandleIds': ['target'] * len(filtered_leaf_nodes),
                '_isEntering': False,
                '_inParallelHovering': False,
                '_waitingRun': False
            },
            'position': end_position,
            'targetPosition': 'left',
            'sourcePosition': 'right',
            'positionAbsolute': end_position.copy(),
            'width': 244,
            'height': 54,
            'selected': False
        }
        
        nodes.append(end_node)
        
        # 连接所有叶子节点到end节点（排除并行内部的节点）
        for leaf_id in filtered_leaf_nodes:
            # 获取叶子节点的实际类型
            leaf_node = next((n for n in nodes if n['id'] == leaf_id), None)
            source_type = leaf_node['data']['type'] if leaf_node else 'custom'
            
            edge = {
                'id': f'{leaf_id}-source-end_node-target',
                'type': 'custom',
                'source': leaf_id,
                'sourceHandle': 'source',
                'target': 'end_node',
                'targetHandle': 'target',
                'data': {
                    'sourceType': source_type,
                    'targetType': 'end',
                    'isInIteration': False,
                    'isInLoop': False,
                    'isInParallel': False
                },
                'zIndex': 0,
                'selected': False
            }
            edges.append(edge)


def main():
    """主函数示例"""
    converter = DifyToAIStudioConverter()
    
    # 转换示例
    result = converter.convert(
        dify_yaml_path='dify_workflow.yaml',
        output_path='aistudio_workflow.yaml'
    )
    
    print("转换完成！")
    print(f"节点数: {len(result['workflow']['graph']['nodes'])}")
    print(f"边数: {len(result['workflow']['graph']['edges'])}")
    print(f"并行区域: {len(converter.parallel_regions)}")


if __name__ == '__main__':
    main()

