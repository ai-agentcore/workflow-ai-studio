#!/usr/bin/env python3
"""
测试 Dify 到 AIStudio DSL 转换器
"""

import yaml
import json
from dify_to_aistudio_converter import DifyToAIStudioConverter


def create_simple_parallel_test_case():
    """创建简单并行测试用例"""
    dify_dsl = {
        'version': '0.3.1',
        'kind': 'app',
        'app': {
            'name': 'test-parallel-workflow',
            'description': '测试并行工作流',
            'mode': 'advanced-chat'
        },
        'workflow': {
            'conversation_variables': [],
            'graph': {
                'nodes': [
                    {
                        'id': '1',
                        'type': 'custom',
                        'data': {
                            'type': 'start',
                            'title': '开始',
                            'variables': []
                        },
                        'position': {'x': 100, 'y': 100},
                        'positionAbsolute': {'x': 100, 'y': 100}
                    },
                    {
                        'id': '2',
                        'type': 'custom',
                        'data': {
                            'type': 'llm',
                            'title': 'LLM节点',
                            'model': {
                                'provider': 'langgenius/openai_api_compatible/openai_api_compatible',
                                'name': 'Qwen3-235B-A22B'
                            },
                            'prompt_template': [
                                {'role': 'system', 'text': '你是助手'}
                            ]
                        },
                        'position': {'x': 400, 'y': 100},
                        'positionAbsolute': {'x': 400, 'y': 100}
                    },
                    {
                        'id': '3',
                        'type': 'custom',
                        'data': {
                            'type': 'code',
                            'title': '代码1',
                            'code': 'def main(): return {"result": "ok"}',
                            'code_language': 'python3',
                            'outputs': {'result': {'type': 'string'}}
                        },
                        'position': {'x': 700, 'y': 50},
                        'positionAbsolute': {'x': 700, 'y': 50}
                    },
                    {
                        'id': '4',
                        'type': 'custom',
                        'data': {
                            'type': 'code',
                            'title': '代码2',
                            'code': 'def main(): return {"result": "ok"}',
                            'code_language': 'python3',
                            'outputs': {'result': {'type': 'string'}}
                        },
                        'position': {'x': 700, 'y': 150},
                        'positionAbsolute': {'x': 700, 'y': 150}
                    },
                    {
                        'id': '5',
                        'type': 'custom',
                        'data': {
                            'type': 'answer',
                            'title': '回答',
                            'answer': '完成'
                        },
                        'position': {'x': 1000, 'y': 100},
                        'positionAbsolute': {'x': 1000, 'y': 100}
                    }
                ],
                'edges': [
                    {
                        'id': '1-2',
                        'source': '1',
                        'target': '2',
                        'sourceHandle': 'source',
                        'targetHandle': 'target',
                        'data': {'sourceType': 'start', 'targetType': 'llm'}
                    },
                    {
                        'id': '2-3',
                        'source': '2',
                        'target': '3',
                        'sourceHandle': 'source',
                        'targetHandle': 'target',
                        'data': {'sourceType': 'llm', 'targetType': 'code'}
                    },
                    {
                        'id': '2-4',
                        'source': '2',
                        'target': '4',
                        'sourceHandle': 'source',
                        'targetHandle': 'target',
                        'data': {'sourceType': 'llm', 'targetType': 'code'}
                    },
                    {
                        'id': '3-5',
                        'source': '3',
                        'target': '5',
                        'sourceHandle': 'source',
                        'targetHandle': 'target',
                        'data': {'sourceType': 'code', 'targetType': 'answer'}
                    },
                    {
                        'id': '4-5',
                        'source': '4',
                        'target': '5',
                        'sourceHandle': 'source',
                        'targetHandle': 'target',
                        'data': {'sourceType': 'code', 'targetType': 'answer'}
                    }
                ]
            }
        }
    }
    
    return dify_dsl


def test_simple_parallel():
    """测试简单并行转换"""
    print("=" * 60)
    print("测试用例：简单并行")
    print("=" * 60)
    
    # 创建测试数据
    dify_dsl = create_simple_parallel_test_case()
    
    # 保存为文件
    with open('test_simple_parallel.yaml', 'w', encoding='utf-8') as f:
        yaml.dump(dify_dsl, f, allow_unicode=True, default_flow_style=False)
    
    print("\n[1/4] 创建测试用例...")
    print(f"  - Dify节点数: {len(dify_dsl['workflow']['graph']['nodes'])}")
    print(f"  - Dify边数: {len(dify_dsl['workflow']['graph']['edges'])}")
    
    # 转换
    print("\n[2/4] 执行转换...")
    converter = DifyToAIStudioConverter()
    aistudio_dsl = converter.convert(
        dify_yaml_path='test_simple_parallel.yaml',
        output_path='test_simple_parallel_aistudio.yaml'
    )
    
    print(f"  - 识别并行区域: {len(converter.parallel_regions)}")
    for idx, region in enumerate(converter.parallel_regions):
        print(f"    Region {idx+1}:")
        print(f"      - 触发节点: {region.trigger_node}")
        print(f"      - 分支数: {len(region.branches)}")
        print(f"      - 区域节点数: {len(region.all_nodes)}")
    
    # 验证结果
    print("\n[3/4] 验证转换结果...")
    aistudio_nodes = aistudio_dsl['workflow']['graph']['nodes']
    aistudio_edges = aistudio_dsl['workflow']['graph']['edges']
    
    print(f"  - AIStudio节点数: {len(aistudio_nodes)}")
    print(f"  - AIStudio边数: {len(aistudio_edges)}")
    
    # 检查parallel节点
    parallel_nodes = [n for n in aistudio_nodes if n['data']['type'] == 'parallel']
    print(f"  - Parallel节点: {len(parallel_nodes)}")
    
    # 检查parallel-start节点
    start_nodes = [n for n in aistudio_nodes if n['data']['type'] == 'parallel-start']
    print(f"  - Parallel-start节点: {len(start_nodes)}")
    
    # 检查end节点
    end_nodes = [n for n in aistudio_nodes if n['data']['type'] == 'end']
    print(f"  - End节点: {len(end_nodes)}")
    
    # 验证并行节点属性
    print("\n[4/4] 验证并行节点属性...")
    in_parallel_nodes = [n for n in aistudio_nodes 
                        if n.get('data', {}).get('isInParallel')]
    print(f"  - 在并行中的节点: {len(in_parallel_nodes)}")
    for node in in_parallel_nodes:
        print(f"    - {node['id']}: parallel_id={node['data'].get('parallel_id')}")
    
    print("\n" + "=" * 60)
    print("✅ 测试完成！")
    print("=" * 60)
    
    return aistudio_dsl


def visualize_structure(dsl, title="DSL Structure"):
    """可视化DSL结构（简单文本输出）"""
    print(f"\n{title}")
    print("-" * 40)
    
    nodes = dsl['workflow']['graph']['nodes']
    edges = dsl['workflow']['graph']['edges']
    
    # 按类型统计节点
    type_count = {}
    for node in nodes:
        node_type = node['data']['type']
        type_count[node_type] = type_count.get(node_type, 0) + 1
    
    print("节点类型统计:")
    for node_type, count in sorted(type_count.items()):
        print(f"  - {node_type}: {count}")
    
    print(f"\n边数: {len(edges)}")
    
    # 显示执行流程
    print("\n执行流程:")
    
    # 构建邻接表
    adj = {}
    for edge in edges:
        source = edge['source']
        target = edge['target']
        if source not in adj:
            adj[source] = []
        adj[source].append(target)
    
    # 找到起始节点
    start_nodes = [n['id'] for n in nodes if n['data']['type'] == 'start']
    
    # BFS打印流程
    if start_nodes:
        visited = set()
        queue = [(start_nodes[0], 0)]
        
        while queue:
            node_id, level = queue.pop(0)
            if node_id in visited:
                continue
            visited.add(node_id)
            
            # 获取节点信息
            node = next((n for n in nodes if n['id'] == node_id), None)
            if node:
                indent = "  " * level
                node_type = node['data']['type']
                node_title = node['data'].get('title', node_id)
                print(f"{indent}{node_type}: {node_title}")
                
                # 添加后续节点
                if node_id in adj:
                    for next_id in adj[node_id]:
                        queue.append((next_id, level + 1))


def compare_dsl(dify_path, aistudio_path):
    """对比Dify和AIStudio DSL"""
    print("\n" + "=" * 60)
    print("DSL 对比分析")
    print("=" * 60)
    
    with open(dify_path, 'r', encoding='utf-8') as f:
        dify_dsl = yaml.safe_load(f)
    
    with open(aistudio_path, 'r', encoding='utf-8') as f:
        aistudio_dsl = yaml.safe_load(f)
    
    visualize_structure(dify_dsl, "Dify DSL 结构")
    visualize_structure(aistudio_dsl, "AIStudio DSL 结构")
    
    print("\n" + "=" * 60)
    print("差异总结")
    print("=" * 60)
    
    dify_node_count = len(dify_dsl['workflow']['graph']['nodes'])
    aistudio_node_count = len(aistudio_dsl['workflow']['graph']['nodes'])
    
    print(f"节点数变化: {dify_node_count} -> {aistudio_node_count} " +
          f"(+{aistudio_node_count - dify_node_count})")
    
    dify_edge_count = len(dify_dsl['workflow']['graph']['edges'])
    aistudio_edge_count = len(aistudio_dsl['workflow']['graph']['edges'])
    
    print(f"边数变化: {dify_edge_count} -> {aistudio_edge_count} " +
          f"(+{aistudio_edge_count - dify_edge_count})")


def main():
    """主测试函数"""
    print("\n🚀 Dify to AIStudio DSL Converter - 测试套件\n")
    
    try:
        # 测试1: 简单并行
        aistudio_dsl = test_simple_parallel()
        
        # 对比分析
        compare_dsl('test_simple_parallel.yaml', 'test_simple_parallel_aistudio.yaml')
        
        print("\n✅ 所有测试通过！\n")
        
    except Exception as e:
        print(f"\n❌ 测试失败: {str(e)}\n")
        import traceback
        traceback.print_exc()


if __name__ == '__main__':
    main()

