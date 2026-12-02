#!/usr/bin/env python3
"""
快速验证转换功能
支持从命令行参数指定输入和输出文件
"""

import yaml
import sys
import argparse
import os
from dify_to_aistudio_converter import DifyToAIStudioConverter
from dsl_compatibility_checker import DifySLCompatibilityChecker

def main():
    # 解析命令行参数
    parser = argparse.ArgumentParser(
        description='Dify DSL 到 AIStudio DSL 转换工具',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog='''
使用示例:
  # 使用默认测试数据
  python3 src/verify_conversion.py
  
  # 从指定文件转换
  python3 src/verify_conversion.py -i my_dify_workflow.yaml -o aistudio_output.yaml
  
  # 只指定输入文件（输出文件自动命名）
  python3 src/verify_conversion.py -i my_dify_workflow.yaml
        '''
    )
    
    parser.add_argument(
        '-i', '--input',
        type=str,
        help='输入的 Dify DSL YAML 文件路径'
    )
    
    parser.add_argument(
        '-o', '--output',
        type=str,
        help='输出的 AIStudio DSL YAML 文件路径（默认：aistudio_<输入文件名>）'
    )
    
    parser.add_argument(
        '-v', '--verbose',
        action='store_true',
        help='显示详细信息'
    )
    
    parser.add_argument(
        '--no-compat-check',
        action='store_true',
        help='禁用兼容性检查'
    )
    
    args = parser.parse_args()
    
    print("=" * 60)
    print("Dify DSL 到 AIStudio DSL 转换工具")
    print("=" * 60)
    
    # 如果没有指定输入文件，使用测试数据
    if not args.input:
        print("\n💡 未指定输入文件，使用内置测试数据")
        use_test_data = True
        input_file = 'test_input.yaml'
        output_file = args.output or 'test_output.yaml'
    else:
        use_test_data = False
        input_file = args.input
        
        # 检查输入文件是否存在
        if not os.path.exists(input_file):
            print(f"\n❌ 错误: 输入文件不存在: {input_file}")
            sys.exit(1)
        
        # 如果没有指定输出文件，自动生成
        if not args.output:
            input_dir = os.path.dirname(input_file) or '.'
            input_name = os.path.basename(input_file)
            name_without_ext = os.path.splitext(input_name)[0]
            output_file = os.path.join(input_dir, f'aistudio_{name_without_ext}.yaml')
        else:
            output_file = args.output
    
    # 如果使用测试数据，创建测试文件
    if use_test_data:
        print("\n📝 创建测试数据...")
        dify_dsl = {
            'version': '0.3.1',
            'kind': 'app',
            'app': {
                'name': 'test-workflow',
                'description': '测试',
                'mode': 'advanced-chat'
            },
            'workflow': {
                'conversation_variables': [],
                'graph': {
                    'nodes': [
                        {'id': '1', 'type': 'custom', 'data': {'type': 'start', 'title': '开始'}, 
                         'position': {'x': 100, 'y': 100}, 'positionAbsolute': {'x': 100, 'y': 100}},
                        {'id': '2', 'type': 'custom', 'data': {'type': 'llm', 'title': 'LLM', 
                                                                 'model': {'provider': 'test', 'name': 'test'},
                                                                 'prompt_template': []}, 
                         'position': {'x': 400, 'y': 100}, 'positionAbsolute': {'x': 400, 'y': 100}},
                        {'id': '3', 'type': 'custom', 'data': {'type': 'code', 'title': 'Code1',
                                                                 'code': 'def main(): pass', 'code_language': 'python3',
                                                                 'outputs': {}}, 
                         'position': {'x': 700, 'y': 50}, 'positionAbsolute': {'x': 700, 'y': 50}},
                        {'id': '4', 'type': 'custom', 'data': {'type': 'code', 'title': 'Code2',
                                                                 'code': 'def main(): pass', 'code_language': 'python3',
                                                                 'outputs': {}}, 
                         'position': {'x': 700, 'y': 150}, 'positionAbsolute': {'x': 700, 'y': 150}},
                    ],
                    'edges': [
                        {'id': '1-2', 'source': '1', 'target': '2', 'sourceHandle': 'source', 
                         'targetHandle': 'target', 'data': {'sourceType': 'start', 'targetType': 'llm'}},
                        {'id': '2-3', 'source': '2', 'target': '3', 'sourceHandle': 'source', 
                         'targetHandle': 'target', 'data': {'sourceType': 'llm', 'targetType': 'code'}},
                        {'id': '2-4', 'source': '2', 'target': '4', 'sourceHandle': 'source', 
                         'targetHandle': 'target', 'data': {'sourceType': 'llm', 'targetType': 'code'}},
                    ]
                }
            }
        }
        
        # 保存测试数据
        with open(input_file, 'w', encoding='utf-8') as f:
            yaml.dump(dify_dsl, f, allow_unicode=True, default_flow_style=False)
        
        print(f"✅ 已创建测试输入文件: {input_file}")
    else:
        print(f"\n📖 读取输入文件: {input_file}")
        try:
            with open(input_file, 'r', encoding='utf-8') as f:
                dify_dsl = yaml.safe_load(f)
        except Exception as e:
            print(f"❌ 错误: 无法读取输入文件: {e}")
            sys.exit(1)
    
    # 显示输入信息
    nodes_count = len(dify_dsl.get('workflow', {}).get('graph', {}).get('nodes', []))
    edges_count = len(dify_dsl.get('workflow', {}).get('graph', {}).get('edges', []))
    
    print(f"   - 节点数: {nodes_count}")
    print(f"   - 边数: {edges_count}")
    
    # 执行转换
    print("\n🔄 开始转换...")
    print(f"   输入文件: {input_file}")
    print(f"   输出文件: {output_file}")
    print(f"   兼容性检查: {'禁用' if args.no_compat_check else '启用'}")
    
    try:
        converter = DifyToAIStudioConverter(enable_compatibility_check=not args.no_compat_check)
        result = converter.convert(input_file, output_file)
        
        print("\n✅ 转换完成!")
        
        # 显示兼容性检查结果
        if converter.conversion_plan:
            plan = converter.conversion_plan
            print("\n📋 兼容性检查结果:")
            print(f"   - 完全兼容: {plan.compatible_nodes}")
            print(f"   - 需要配置: {plan.nodes_need_config}")
            print(f"   - 需要转换: {plan.nodes_need_conversion}")
            if plan.nodes_need_conversion > 0:
                print(f"   ⚠️  已将 {plan.nodes_need_conversion} 个不兼容节点转换为 pass 节点")
        
        print(f"\n📊 转换统计:")
        print(f"   - 并行区域: {len(converter.parallel_regions)}")
        
        if args.verbose and len(converter.parallel_regions) > 0:
            print("\n📊 并行区域详情:")
            for idx, region in enumerate(converter.parallel_regions):
                print(f"   区域 {idx + 1}:")
                print(f"     - 触发节点: {region.trigger_node}")
                print(f"     - 分支数: {len(region.branches)}")
                print(f"     - 区域节点数: {len(region.all_nodes)}")
        
        print(f"   - 输出节点数: {len(result['workflow']['graph']['nodes'])}")
        print(f"   - 输出边数: {len(result['workflow']['graph']['edges'])}")
        
        # 统计节点类型
        node_types = {}
        for node in result['workflow']['graph']['nodes']:
            node_type = node['data']['type']
            node_types[node_type] = node_types.get(node_type, 0) + 1
        
        print("\n📊 转换后节点类型统计:")
        for node_type, count in sorted(node_types.items()):
            print(f"   - {node_type}: {count}")
        
        print(f"\n✅ 已生成输出文件: {output_file}")
        
        # 显示文件大小
        if os.path.exists(output_file):
            file_size = os.path.getsize(output_file)
            if file_size < 1024:
                size_str = f"{file_size} B"
            elif file_size < 1024 * 1024:
                size_str = f"{file_size / 1024:.1f} KB"
            else:
                size_str = f"{file_size / (1024 * 1024):.1f} MB"
            print(f"   - 文件大小: {size_str}")
        
        print("\n" + "=" * 60)
        print("✅ 转换成功完成！")
        print("=" * 60)
        
        if args.verbose:
            print("\n💡 提示:")
            print(f"   - 查看输出: cat {output_file}")
            print(f"   - 验证格式: python3 -c \"import yaml; yaml.safe_load(open('{output_file}'))\"")
        
    except Exception as e:
        print(f"\n❌ 转换失败: {e}")
        if args.verbose:
            import traceback
            print("\n详细错误信息:")
            traceback.print_exc()
        sys.exit(1)

if __name__ == '__main__':
    main()

