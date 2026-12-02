#!/usr/bin/env python3
"""
测试兼容性检查功能
"""

import yaml
import sys
from dsl_compatibility_checker import DifySLCompatibilityChecker, CompatibilityLevel
from dify_to_aistudio_converter import DifyToAIStudioConverter


def test_compatibility_checker():
    """测试兼容性检查器"""
    print("=" * 70)
    print("测试 1: 兼容性检查器")
    print("=" * 70)
    
    # 读取测试文件
    with open('test_compatibility_check.yaml', 'r', encoding='utf-8') as f:
        dify_dsl = yaml.safe_load(f)
    
    # 创建检查器
    checker = DifySLCompatibilityChecker()
    
    # 执行检查
    plan = checker.check_compatibility(dify_dsl)
    
    # 验证结果
    assert plan.total_nodes == 8, f"预期 8 个节点，实际 {plan.total_nodes}"
    assert plan.nodes_need_conversion == 2, f"预期 2 个需要转换的节点，实际 {plan.nodes_need_conversion}"
    assert plan.nodes_need_config > 0, f"预期有需要配置的节点，实际 {plan.nodes_need_config}"
    
    # 验证识别的不兼容工具
    tool_issues = [i for i in plan.issues if i.node_type == 'tool']
    assert len(tool_issues) == 2, f"预期识别 2 个不兼容工具，实际 {len(tool_issues)}"
    
    tool_names = {i.details['tool_name'] for i in tool_issues}
    assert 'web-scraper' in tool_names, "应该识别 web-scraper"
    assert 'time' in tool_names, "应该识别 time"
    
    # 验证识别的 LLM 节点
    llm_issues = [i for i in plan.issues if i.node_type == 'llm']
    assert len(llm_issues) >= 2, f"预期至少识别 2 个 LLM 节点，实际 {len(llm_issues)}"
    
    print("✅ 兼容性检查器测试通过")
    print(f"   - 总节点数: {plan.total_nodes}")
    print(f"   - 完全兼容: {plan.compatible_nodes}")
    print(f"   - 需要配置: {plan.nodes_need_config}")
    print(f"   - 需要转换: {plan.nodes_need_conversion}")
    return True


def test_paas_conversion():
    """测试 Paas 节点转换"""
    print("\n" + "=" * 70)
    print("测试 2: Paas 节点转换")
    print("=" * 70)
    
    # 创建转换器（启用兼容性检查）
    converter = DifyToAIStudioConverter(enable_compatibility_check=True)
    
    # 执行转换
    result = converter.convert(
        'test_compatibility_check.yaml',
        'test_compatibility_output.yaml'
    )
    
    # 验证转换结果
    nodes = result['workflow']['graph']['nodes']
    
    # 查找 paas 节点
    paas_nodes = [n for n in nodes if n['data']['type'] == 'paas']
    
    assert len(paas_nodes) == 2, f"预期 2 个 paas 节点，实际 {len(paas_nodes)}"
    
    # 验证 paas 节点结构
    for paas_node in paas_nodes:
        data = paas_node['data']
        
        # 必须字段
        assert 'service_config' in data, "paas 节点应该有 service_config"
        assert 'function_name' in data, "paas 节点应该有 function_name"
        assert 'inputs' in data, "paas 节点应该有 inputs"
        assert 'outputs' in data, "paas 节点应该有 outputs"
        assert '_original_tool' in data, "paas 节点应该保留 _original_tool"
        
        # 验证 service_config
        service_config = data['service_config']
        assert service_config['type'] == 'fc', "service_config.type 应该是 fc"
        assert 'function_name' in service_config, "service_config 应该有 function_name"
        
        # 验证原始工具信息
        original = data['_original_tool']
        assert 'tool_name' in original, "_original_tool 应该有 tool_name"
        assert 'tool_parameters' in original, "_original_tool 应该有 tool_parameters"
        
        print(f"✅ Paas 节点验证通过: {data['title']}")
        print(f"   - 工具名: {original['tool_name']}")
        print(f"   - 函数名: {data['function_name']}")
        print(f"   - 输入参数: {len(data['inputs'])}")
    
    return True


def test_conversion_with_plan():
    """测试带兼容性计划的转换"""
    print("\n" + "=" * 70)
    print("测试 3: 转换计划集成")
    print("=" * 70)
    
    # 创建转换器
    converter = DifyToAIStudioConverter(enable_compatibility_check=True)
    
    # 执行转换
    converter.convert(
        'test_compatibility_check.yaml',
        'test_compatibility_output2.yaml'
    )
    
    # 验证转换计划
    assert converter.conversion_plan is not None, "应该有转换计划"
    
    plan = converter.conversion_plan
    
    # 验证需要转换的节点被正确识别
    assert len(converter.nodes_to_convert) == plan.nodes_need_conversion, \
        "nodes_to_convert 应该与计划一致"
    
    print(f"✅ 转换计划集成测试通过")
    print(f"   - 识别需要转换的节点: {len(converter.nodes_to_convert)}")
    print(f"   - 实际转换的节点数: {plan.nodes_need_conversion}")
    
    return True


def test_node_preservation():
    """测试节点信息保留"""
    print("\n" + "=" * 70)
    print("测试 4: 节点信息保留")
    print("=" * 70)
    
    # 读取原始 DSL
    with open('test_compatibility_check.yaml', 'r', encoding='utf-8') as f:
        original_dsl = yaml.safe_load(f)
    
    # 读取转换后的 DSL
    with open('test_compatibility_output.yaml', 'r', encoding='utf-8') as f:
        converted_dsl = yaml.safe_load(f)
    
    original_nodes = {
        n['id']: n 
        for n in original_dsl['workflow']['graph']['nodes']
    }
    
    converted_nodes = {
        n['id']: n 
        for n in converted_dsl['workflow']['graph']['nodes']
    }
    
    # 验证转换为 paas 的节点
    test_cases = [
        ('web_scraper_node', 'web-scraper'),
        ('time_node', 'time')
    ]
    
    for node_id, expected_tool in test_cases:
        assert node_id in original_nodes, f"原始 DSL 应该包含 {node_id}"
        assert node_id in converted_nodes, f"转换后 DSL 应该包含 {node_id}"
        
        original = original_nodes[node_id]['data']
        converted = converted_nodes[node_id]['data']
        
        # 验证类型转换
        assert original['type'] == 'tool', f"{node_id} 原始类型应该是 tool"
        assert converted['type'] == 'paas', f"{node_id} 转换后类型应该是 paas"
        
        # 验证标题保留
        assert original['title'] == converted['title'], f"{node_id} 标题应该保留"
        
        # 验证原始工具信息保留
        assert converted['_original_tool']['tool_name'] == expected_tool, \
            f"{node_id} 原始工具名应该是 {expected_tool}"
        
        print(f"✅ 节点 {node_id} 信息保留验证通过")
        print(f"   - 原始类型: {original['type']} -> 转换后类型: {converted['type']}")
        print(f"   - 标题: {converted['title']}")
    
    return True


def test_export_plan_json():
    """测试导出计划为 JSON"""
    print("\n" + "=" * 70)
    print("测试 5: 导出计划为 JSON")
    print("=" * 70)
    
    # 读取测试文件
    with open('test_compatibility_check.yaml', 'r', encoding='utf-8') as f:
        dify_dsl = yaml.safe_load(f)
    
    # 创建检查器
    checker = DifySLCompatibilityChecker()
    plan = checker.check_compatibility(dify_dsl)
    
    # 导出为 JSON
    plan_json = checker.export_plan_json(plan)
    
    # 验证 JSON 结构
    assert 'summary' in plan_json, "JSON 应该包含 summary"
    assert 'issues' in plan_json, "JSON 应该包含 issues"
    assert 'recommendations' in plan_json, "JSON 应该包含 recommendations"
    
    # 验证 summary
    summary = plan_json['summary']
    assert summary['total_nodes'] == 8, "summary 应该有正确的节点总数"
    assert summary['nodes_need_conversion'] == 2, "summary 应该有正确的转换节点数"
    
    # 验证 issues
    issues = plan_json['issues']
    assert len(issues) > 0, "应该有问题列表"
    
    for issue in issues:
        assert 'node_id' in issue, "每个 issue 应该有 node_id"
        assert 'level' in issue, "每个 issue 应该有 level"
        assert 'description' in issue, "每个 issue 应该有 description"
    
    print("✅ JSON 导出测试通过")
    print(f"   - 总节点数: {summary['total_nodes']}")
    print(f"   - 问题数量: {len(issues)}")
    print(f"   - 建议数量: {len(plan_json['recommendations'])}")
    
    return True


def main():
    """运行所有测试"""
    print("\n" + "=" * 70)
    print("🧪 兼容性检查功能测试套件")
    print("=" * 70)
    
    tests = [
        ("兼容性检查器", test_compatibility_checker),
        ("Paas 节点转换", test_paas_conversion),
        ("转换计划集成", test_conversion_with_plan),
        ("节点信息保留", test_node_preservation),
        ("JSON 导出", test_export_plan_json),
    ]
    
    passed = 0
    failed = 0
    
    for name, test_func in tests:
        try:
            if test_func():
                passed += 1
        except AssertionError as e:
            print(f"\n❌ 测试失败: {name}")
            print(f"   错误: {e}")
            failed += 1
        except Exception as e:
            print(f"\n❌ 测试异常: {name}")
            print(f"   异常: {e}")
            import traceback
            traceback.print_exc()
            failed += 1
    
    # 总结
    print("\n" + "=" * 70)
    print("📊 测试总结")
    print("=" * 70)
    print(f"✅ 通过: {passed}/{len(tests)}")
    print(f"❌ 失败: {failed}/{len(tests)}")
    
    if failed == 0:
        print("\n🎉 所有测试通过！")
        return 0
    else:
        print(f"\n⚠️  有 {failed} 个测试失败")
        return 1


if __name__ == '__main__':
    sys.exit(main())

