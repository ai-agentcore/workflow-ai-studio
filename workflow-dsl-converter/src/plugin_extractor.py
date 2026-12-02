#!/usr/bin/env python3
"""
插件信息提取模块

从 Dify DSL 中提取插件依赖信息，包括：
1. 顶层 dependencies 字段
2. 工具节点中的 plugin_id 和 plugin_unique_identifier
3. Agent 节点的 tools 列表中的插件工具
"""

from typing import Dict, List, Set, Optional
from dataclasses import dataclass, field


@dataclass
class PluginInfo:
    """插件信息"""
    plugin_id: str  # 格式：organization/plugin_name 或 mcp:provider_name（MCP工具）
    provider_name: str  # 格式：organization/plugin_name/provider_name 或 provider_name
    dependency: Optional[Dict] = None  # 来自 dependencies 的完整信息
    unique_identifier: Optional[str] = None  # plugin_unique_identifier
    used_in_nodes: Set[str] = field(default_factory=set)  # 使用该插件的节点ID
    used_in_agent_nodes: Set[str] = field(default_factory=set)  # 使用该插件的Agent节点ID
    is_mcp: bool = False  # 是否为 MCP 工具
    is_model: bool = False  # 是否为模型类型插件（用于LLM节点，不需要安装Toolset）
    provider_icon: Optional[str] = None  # provider_icon（logo）
    title: Optional[str] = None  # 插件标题（description）
    
    def get_provider(self) -> str:
        """
        提取 provider 名称（最后一段）
        
        Returns:
            provider 名称（如 "google"）
        """
        if self.is_mcp:
            # MCP 工具的 provider_name 直接是 provider
            return self.provider_name
        return self.provider_name.split('/')[-1]
    
    def get_toolset_name(self) -> str:
        """
        生成 Toolset 名称
        
        Returns:
            Toolset 名称（如 "google", "feishu-document", "mcp-code-sandbox"）
        """
        provider = self.get_provider()
        # 替换下划线为连字符
        toolset_name = provider.replace('_', '-')
        # MCP 工具添加 mcp- 前缀
        if self.is_mcp:
            toolset_name = f'mcp-{toolset_name}'
        return toolset_name


class PluginExtractor:
    """插件信息提取器"""
    
    def __init__(self):
        self.plugin_map: Dict[str, PluginInfo] = {}  # {plugin_id: PluginInfo}
    
    def extract_plugins(self, dify_dsl: Dict) -> Dict[str, PluginInfo]:
        """
        从 Dify DSL 提取所有插件信息
        
        Args:
            dify_dsl: Dify DSL 字典
            
        Returns:
            {plugin_id: PluginInfo}
        """
        self.plugin_map = {}
        
        # 1. 从顶层 dependencies 提取（优先）
        dependencies = dify_dsl.get('dependencies', [])
        self._extract_from_dependencies(dependencies)
        
        # 2. 从工具节点提取
        nodes = dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', [])
        self._extract_from_tool_nodes(nodes)
        
        # 3. 从 Agent 节点提取
        self._extract_from_agent_nodes(nodes)
        
        # 4. 标记模型类型插件（只在 dependencies 中声明但未被任何节点使用）
        self._mark_model_plugins(nodes)
        
        return self.plugin_map
    
    def _extract_from_dependencies(self, dependencies: List[Dict]):
        """
        从顶层 dependencies 字段提取插件信息
        
        依赖格式：
        - type: marketplace
          value:
            marketplace_plugin_unique_identifier: "langgenius/google:0.0.9@..."
        - type: github
          value:
            repo: "langgenius/dify-official-plugins"
            version: "0.0.1"
            package: "tools/google"
            github_plugin_unique_identifier: "langgenius/google:0.0.1@..."
        - type: package
          value:
            plugin_unique_identifier: "myorg/custom-tool:1.0.0@..."
        """
        for dep in dependencies:
            dep_type = dep.get('type')
            dep_value = dep.get('value', {})
            
            # 提取 plugin_id 和 unique_identifier
            plugin_id = None
            unique_identifier = None
            
            if dep_type == 'marketplace':
                unique_identifier = dep_value.get('marketplace_plugin_unique_identifier')
                if unique_identifier:
                    # 从 unique_identifier 提取 plugin_id
                    # 格式：organization/plugin_name:version@checksum
                    plugin_id = self._extract_plugin_id_from_identifier(unique_identifier)
            
            elif dep_type == 'github':
                unique_identifier = dep_value.get('github_plugin_unique_identifier')
                if unique_identifier:
                    plugin_id = self._extract_plugin_id_from_identifier(unique_identifier)
            
            elif dep_type == 'package':
                unique_identifier = dep_value.get('plugin_unique_identifier')
                if unique_identifier:
                    plugin_id = self._extract_plugin_id_from_identifier(unique_identifier)
            
            if plugin_id:
                # 如果插件已存在，更新依赖信息；否则创建新记录
                if plugin_id not in self.plugin_map:
                    self.plugin_map[plugin_id] = PluginInfo(
                        plugin_id=plugin_id,
                        provider_name=plugin_id,  # 临时使用 plugin_id，后续从节点更新
                        dependency=dep,
                        unique_identifier=unique_identifier
                    )
                else:
                    # 更新已有插件的依赖信息
                    self.plugin_map[plugin_id].dependency = dep
                    if unique_identifier:
                        self.plugin_map[plugin_id].unique_identifier = unique_identifier
    
    def _extract_from_tool_nodes(self, nodes: List[Dict]):
        """
        从工具节点提取插件信息
        
        节点格式：
        data:
          type: tool
          provider_type: builtin
          provider_name: langgenius/google/google
          provider_id: langgenius/google/google
          plugin_id: langgenius/google
          plugin_unique_identifier: langgenius/google:0.0.9@...
        
        或 MCP 工具：
        data:
          type: tool
          provider_type: mcp
          provider_name: code-sandbox
        """
        for node in nodes:
            node_data = node.get('data', {})
            node_type = node_data.get('type')
            
            if node_type != 'tool':
                continue
            
            provider_type = node_data.get('provider_type')
            plugin_id = node_data.get('plugin_id')
            provider_name = node_data.get('provider_name', '')
            
            # 处理 MCP 工具
            if provider_type == 'mcp':
                # MCP 工具使用 provider_name 作为唯一标识
                mcp_plugin_id = f'mcp:{provider_name}'
                
                if mcp_plugin_id not in self.plugin_map:
                    self.plugin_map[mcp_plugin_id] = PluginInfo(
                        plugin_id=mcp_plugin_id,
                        provider_name=provider_name,
                        is_mcp=True,
                        provider_icon=node_data.get('provider_icon'),
                        title=node_data.get('title')
                    )
                else:
                    # 更新 icon 和 title（如果尚未设置）
                    if not self.plugin_map[mcp_plugin_id].provider_icon:
                        self.plugin_map[mcp_plugin_id].provider_icon = node_data.get('provider_icon')
                    if not self.plugin_map[mcp_plugin_id].title:
                        self.plugin_map[mcp_plugin_id].title = node_data.get('title')
                
                # 记录使用该 MCP 工具的节点
                self.plugin_map[mcp_plugin_id].used_in_nodes.add(node.get('id'))
            
            # 处理插件工具（provider_type=builtin 且 plugin_id 存在）
            # 或者 provider_id/provider_name 包含斜杠（表示插件工具）
            elif provider_type == 'builtin':
                # 优先使用 plugin_id，如果没有则从 provider_id/provider_name 提取
                if not plugin_id:
                    # 某些插件节点没有 plugin_id 字段，但有 provider_id 或 provider_name
                    # 格式：organization/plugin_name/provider_name
                    # 提取前两段作为 plugin_id
                    provider_id = node_data.get('provider_id', '')
                    if '/' in provider_id:
                        parts = provider_id.split('/')
                        if len(parts) >= 2:
                            plugin_id = '/'.join(parts[:2])
                    elif '/' in provider_name:
                        parts = provider_name.split('/')
                        if len(parts) >= 2:
                            plugin_id = '/'.join(parts[:2])
                
                if plugin_id:
                    unique_identifier = node_data.get('plugin_unique_identifier')
                    provider_icon = node_data.get('provider_icon')
                    title = node_data.get('title')
                    
                    if plugin_id not in self.plugin_map:
                        # 创建新插件记录
                        self.plugin_map[plugin_id] = PluginInfo(
                            plugin_id=plugin_id,
                            provider_name=provider_name,
                            unique_identifier=unique_identifier,
                            provider_icon=provider_icon,
                            title=title
                        )
                    else:
                        # 更新已有插件的信息
                        # 注意：provider_name 从节点获取完整路径（如 org/plugin/provider）
                        # 这样 get_provider() 可以返回正确的 provider 名称
                        self.plugin_map[plugin_id].provider_name = provider_name
                        if unique_identifier and not self.plugin_map[plugin_id].unique_identifier:
                            self.plugin_map[plugin_id].unique_identifier = unique_identifier
                        if provider_icon and not self.plugin_map[plugin_id].provider_icon:
                            self.plugin_map[plugin_id].provider_icon = provider_icon
                        if title and not self.plugin_map[plugin_id].title:
                            self.plugin_map[plugin_id].title = title
                    
                    # 记录使用该插件的节点
                    self.plugin_map[plugin_id].used_in_nodes.add(node.get('id'))
    
    def _extract_from_agent_nodes(self, nodes: List[Dict]):
        """
        从 Agent 节点的 tools 列表提取插件信息
        
        Agent tools 格式：
        agent_parameters:
          tools:
            type: constant
            value:
              - type: builtin
                provider_name: langgenius/google/google
                tool_name: google_search
                enabled: true
              - type: mcp
                provider_name: code-sandbox
                tool_name: run_code
                enabled: true
        """
        for node in nodes:
            node_data = node.get('data', {})
            node_type = node_data.get('type')
            
            if node_type != 'agent':
                continue
            
            agent_params = node_data.get('agent_parameters', {})
            tools_param = agent_params.get('tools', {})
            
            if tools_param.get('type') != 'constant':
                continue
            
            tools = tools_param.get('value', [])
            
            for tool in tools:
                tool_type = tool.get('type')
                provider_name = tool.get('provider_name', '')
                
                # 处理 MCP 工具
                if tool_type == 'mcp':
                    mcp_plugin_id = f'mcp:{provider_name}'
                    
                    if mcp_plugin_id not in self.plugin_map:
                        self.plugin_map[mcp_plugin_id] = PluginInfo(
                            plugin_id=mcp_plugin_id,
                            provider_name=provider_name,
                            is_mcp=True
                        )
                    
                    # 记录使用该 MCP 工具的 Agent 节点
                    self.plugin_map[mcp_plugin_id].used_in_agent_nodes.add(node.get('id'))
                
                # 处理 builtin 类型的工具
                elif tool_type == 'builtin':
                    # 判断是否为插件工具（provider_name 包含斜杠）
                    if '/' in provider_name:
                        # 从 provider_name 提取 plugin_id
                        # 格式：organization/plugin_name/provider_name
                        # 提取前两段：organization/plugin_name
                        parts = provider_name.split('/')
                        if len(parts) >= 2:
                            plugin_id = '/'.join(parts[:2])
                            
                            if plugin_id not in self.plugin_map:
                                # 创建新插件记录（没有 dependency 信息）
                                self.plugin_map[plugin_id] = PluginInfo(
                                    plugin_id=plugin_id,
                                    provider_name=provider_name
                                )
                            else:
                                # 更新 provider_name（从节点获取完整路径）
                                self.plugin_map[plugin_id].provider_name = provider_name
                            
                            # 记录使用该插件的 Agent 节点
                            self.plugin_map[plugin_id].used_in_agent_nodes.add(node.get('id'))
    
    def _extract_plugin_id_from_identifier(self, unique_identifier: str) -> str:
        """
        从 plugin_unique_identifier 提取 plugin_id
        
        Args:
            unique_identifier: 格式 "organization/plugin_name:version@checksum"
            
        Returns:
            plugin_id: 格式 "organization/plugin_name"
        """
        # 移除版本和校验和部分
        if ':' in unique_identifier:
            return unique_identifier.split(':')[0]
        return unique_identifier
    
    def get_plugins_by_node(self, node_id: str) -> List[PluginInfo]:
        """
        获取指定节点使用的所有插件
        
        Args:
            node_id: 节点ID
            
        Returns:
            插件信息列表
        """
        result = []
        for plugin_info in self.plugin_map.values():
            if node_id in plugin_info.used_in_nodes or node_id in plugin_info.used_in_agent_nodes:
                result.append(plugin_info)
        return result
    
    def get_plugin_by_provider_name(self, provider_name: str) -> Optional[PluginInfo]:
        """
        根据 provider_name 查找插件
        
        Args:
            provider_name: 格式 "organization/plugin_name/provider_name"
            
        Returns:
            插件信息或 None
        """
        for plugin_info in self.plugin_map.values():
            if plugin_info.provider_name == provider_name:
                return plugin_info
        return None
    
    def _mark_model_plugins(self, nodes: List[Dict]):
        """
        标记模型类型插件
        
        模型类型插件的特征：
        1. 只在 dependencies 中声明，但未被任何 tool 节点或 agent 节点使用
        2. 或者被 LLM 节点使用（通过检查 LLM 节点的 model.provider 字段）
        
        Args:
            nodes: 所有节点列表
        """
        # 1. 收集所有 LLM 节点使用的模型 provider
        llm_providers: Set[str] = set()
        for node in nodes:
            node_data = node.get('data', {})
            node_type = node_data.get('type')
            
            if node_type == 'llm':
                model = node_data.get('model', {})
                provider = model.get('provider', '')
                if provider:
                    # provider 格式：langgenius/tongyi/tongyi
                    # 提取 plugin_id：langgenius/tongyi
                    parts = provider.split('/')
                    if len(parts) >= 2:
                        plugin_id = '/'.join(parts[:2])
                        llm_providers.add(plugin_id)
        
        # 2. 标记模型类型插件
        for plugin_id, plugin_info in self.plugin_map.items():
            # 如果插件未被任何 tool 节点或 agent 节点使用
            # 并且（被 LLM 节点使用 或 只在 dependencies 中声明）
            is_used_by_llm = plugin_id in llm_providers
            is_not_used_by_tools = (len(plugin_info.used_in_nodes) == 0 and 
                                     len(plugin_info.used_in_agent_nodes) == 0)
            
            if is_used_by_llm or is_not_used_by_tools:
                plugin_info.is_model = True
