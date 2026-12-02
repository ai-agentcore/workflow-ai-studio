#!/usr/bin/env python3
"""
Toolset 配置生成模块

根据 Dify 插件信息生成 Toolset 配置，用于在 AIStudio 中安装 Dify 插件
"""

from typing import Dict, List, Optional
from plugin_extractor import PluginInfo


class ToolsetGenerator:
    """Toolset 配置生成器"""
    
    def __init__(self):
        self.toolset_configs: List[Dict] = []
        self.plugin_errors: List[Dict] = []
    
    def generate_all(self, plugin_map: Dict[str, PluginInfo]) -> tuple[List[Dict], List[Dict]]:
        """
        为所有插件生成 Toolset 配置
        
        Args:
            plugin_map: {plugin_id: PluginInfo}
            
        Returns:
            (toolsetInstallations, pluginErrors)
        """
        self.toolset_configs = []
        self.plugin_errors = []
        
        for plugin_id, plugin_info in plugin_map.items():
            # 过滤模型类型插件（模型类型插件不需要安装 Toolset）
            if plugin_info.is_model:
                continue
            
            try:
                config = self.generate_toolset_config(plugin_info)
                if config:
                    self.toolset_configs.append(config)
            except Exception as e:
                # 记录生成失败的插件
                error_info = {
                    'reason': f'Failed to generate Toolset config: {str(e)}'
                }
                # 添加 provider_name
                if plugin_info.provider_name:
                    error_info['provider_name'] = plugin_info.provider_name
                # 只有当 plugin_id 不是 builtin 类型时才添加 pluginId
                if not plugin_id.startswith('builtin/'):
                    error_info['pluginId'] = plugin_id
                self.plugin_errors.append(error_info)
        
        return self.toolset_configs, self.plugin_errors
    
    def generate_toolset_config(self, plugin_info: PluginInfo) -> Optional[Dict]:
        """
        为单个插件生成 Toolset 配置
        
        Args:
            plugin_info: 插件信息
            
        Returns:
            Toolset 配置字典，如果无法生成则返回 None
        """
        # 生成 Toolset name
        toolset_name = plugin_info.get_toolset_name()
        
        # 生成 provider 名称
        provider = plugin_info.get_provider()
        
        # 处理 MCP 工具
        if plugin_info.is_mcp:
            # MCP 工具生成 MCP 类型的 Toolset
            config = {
                'name': toolset_name,
                'spec': {
                    'schema': {
                        'type': 'MCP',
                        'detail': '{}'
                    }
                }
            }
            
            # 添加 description
            if plugin_info.title:
                config['description'] = plugin_info.title
            
            # 添加 labels.logo
            # MCP 工具使用统一的 logo URL
            config['labels'] = {
                'logo': 'https://img.alicdn.com/imgextra/i4/O1CN018IJN0I1KANqnL3p02_!!6000000001123-2-tps-1860-1870.png'
            }
            
            return config
        
        # 处理 Dify 插件工具
        if not plugin_info.dependency:
            # 没有 dependency 信息，无法生成 Toolset
            return None
        
        # 根据 dependency 类型生成 source 配置
        # 对于 Marketplace 类型，需要传递 unique_identifier 以便提取 version
        source = self._map_dependency_to_source(plugin_info.dependency, plugin_info.unique_identifier)
        
        if not source:
            return None
        
        # 构建 Toolset 配置（不包含 authConfig）
        config = {
            'name': toolset_name,
            'spec': {
                'schema': {
                    'type': 'DifyPlugin',
                    'config': {
                        'difyPluginInstallation': {
                            'provider': provider,
                            'source': source
                        }
                    }
                }
            }
        }
        
        # 添加 description
        if plugin_info.title:
            config['description'] = plugin_info.title
        
        # 添加 labels.logo
        # 注意：package 类型的插件不能指定 logo 字段
        if plugin_info.provider_icon:
            dep_type = plugin_info.dependency.get('type') if plugin_info.dependency else None
            if dep_type != 'package':
                config['labels'] = {
                    'logo': plugin_info.provider_icon
                }
        
        return config
    
    def _map_dependency_to_source(self, dependency: Dict, unique_identifier: Optional[str] = None) -> Optional[Dict]:
        """
        将 Dify dependency 映射到 Toolset source
        
        Args:
            dependency: Dify dependency 对象
            unique_identifier: 插件唯一标识符（用于提取版本号）
            
        Returns:
            Toolset source 配置
        """
        dep_type = dependency.get('type')
        dep_value = dependency.get('value', {})
        
        if dep_type == 'marketplace':
            # Marketplace 来源
            unique_identifier = dep_value.get('marketplace_plugin_unique_identifier')
            if not unique_identifier:
                return None
            
            # 提取 pluginId（去除版本和校验和）
            plugin_id = self._extract_plugin_id_from_identifier(unique_identifier)
            
            # 提取 version
            version = self._extract_version_from_identifier(unique_identifier)
            
            marketplace_config = {
                'pluginId': plugin_id,
                'uniqueIdentifier': unique_identifier
            }
            
            # 添加 version 字段到 marketplace 对象中
            if version:
                marketplace_config['version'] = version
            
            return {
                'marketplace': marketplace_config
            }
        
        elif dep_type == 'github':
            # Github 来源
            repo = dep_value.get('repo')
            version = dep_value.get('version')
            package = dep_value.get('package')
            
            if not all([repo, version, package]):
                return None
            
            return {
                'github': {
                    'repository': repo,
                    'version': version,
                    'package': package
                }
            }
        
        elif dep_type == 'package':
            # Package 来源 - 使用占位符
            # 前端检测到 PLACE_HOLDER 时会提示用户配置实际下载地址
            return {
                'downloadUrl': 'PLACE_HOLDER'
            }
        
        return None
    
    def _extract_plugin_id_from_identifier(self, unique_identifier: str) -> str:
        """
        从 plugin_unique_identifier 提取 plugin_id
        
        Args:
            unique_identifier: 格式 "organization/plugin_name:version@checksum"
            
        Returns:
            plugin_id: 格式 "organization/plugin_name"
        """
        if ':' in unique_identifier:
            return unique_identifier.split(':')[0]
        return unique_identifier
    
    def _extract_version_from_identifier(self, unique_identifier: str) -> Optional[str]:
        """
        从 plugin_unique_identifier 提取版本号
        
        Args:
            unique_identifier: 格式 "organization/plugin_name:version@checksum"
            
        Returns:
            version: 格式 "0.0.9"
        """
        if ':' in unique_identifier and '@' in unique_identifier:
            # 提取 version 部分
            parts = unique_identifier.split(':')
            if len(parts) >= 2:
                version_part = parts[1].split('@')[0]
                return version_part
        return None
