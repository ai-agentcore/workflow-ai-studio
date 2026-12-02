"""
FunFlowDSLConverter Custom Runtime HTTP Server
支持 FC HTTP 触发器和原 Python Runtime 事件格式
"""

import json
import os
import sys
from flask import Flask, request, jsonify

# 导入原有 handler
from index import handler as python_handler

app = Flask(__name__)


@app.route("/invoke", methods=["POST"])
def invoke():
    """
    处理 FC HTTP 触发器请求
    兼容 FC Custom Runtime 规范
    """
    request_id = request.headers.get("x-fc-request-id", "unknown")
    print(f"FC Invoke Start RequestId: {request_id}")
    
    try:
        # 获取请求 body
        if request.is_json:
            event = request.get_json()
        else:
            body = request.get_data()
            try:
                event = json.loads(body.decode('utf-8')) if body else {}
            except:
                event = body.decode('utf-8') if body else {}
        
        # 构造 context（模拟 FC context）
        class Context:
            def __init__(self):
                self.request_id = request_id
                self.function_name = os.environ.get('FC_FUNCTION_NAME', 'FunFlowDSLConverter')
                self.function_handler = os.environ.get('FC_HANDLER', 'index.handler')
                self.memory_limit_in_mb = int(os.environ.get('FC_MEMORY_SIZE', '1024'))
                self.time_limit_in_ms = int(os.environ.get('FC_TIMEOUT', '120000'))
                self.service_name = os.environ.get('FC_SERVICE_NAME', 'default')
                self.region = os.environ.get('FC_REGION', 'cn-hangzhou')
                self.account_id = os.environ.get('FC_ACCOUNT_ID', '')
        
        context = Context()
        
        # 调用原有 handler
        result = python_handler(event, context)
        
        print(f"FC Invoke End RequestId: {request_id}")
        
        # 返回结果
        return jsonify(result), 200
        
    except Exception as e:
        print(f"FC Invoke Error RequestId: {request_id}, Error: {str(e)}")
        import traceback
        traceback.print_exc()
        
        return jsonify({
            'success': False,
            'data': None,
            'errorMsg': str(e),
            'errorStack': traceback.format_exc(),
        }), 500


@app.route("/initialize", methods=["POST"])
def initialize():
    """
    处理 FC 初始化请求
    Custom Runtime 生命周期回调
    """
    request_id = request.headers.get("x-fc-request-id", "unknown")
    print(f"FC Initialize RequestId: {request_id}")
    
    try:
        # 执行初始化逻辑（如果需要）
        # 例如：预热 TypeScript Bridge
        from typescript_bridge import get_typescript_bridge
        bridge = get_typescript_bridge()
        print("TypeScript Bridge initialized")
        
        return jsonify({
            'status': 'ok',
            'message': 'Initialization complete'
        }), 200
    except Exception as e:
        print(f"Initialize Error: {str(e)}")
        return jsonify({
            'status': 'error',
            'message': str(e)
        }), 500


@app.route("/health", methods=["GET"])
def health():
    """健康检查端点"""
    return jsonify({
        'status': 'healthy',
        'service': 'FunFlowDSLConverter',
        'version': '2.0-custom-runtime'
    }), 200


@app.route("/", defaults={"path": ""}, methods=["GET", "POST", "PUT", "DELETE"])
@app.route("/<path:path>", methods=["GET", "POST", "PUT", "DELETE"])
def default_handler(path):
    """
    默认路由处理器
    用于调试和信息查询
    """
    return jsonify({
        'message': 'FunFlowDSLConverter Custom Runtime',
        'version': '2.0',
        'path': path,
        'method': request.method,
        'endpoints': {
            'POST /invoke': 'Main conversion endpoint',
            'POST /initialize': 'Initialization endpoint',
            'GET /health': 'Health check',
        }
    }), 200


if __name__ == "__main__":
    # 从环境变量获取端口（FC Custom Runtime 默认 9000）
    port = int(os.environ.get("FC_SERVER_PORT", 9000))
    host = "0.0.0.0"
    
    print(f"Starting Flask server on {host}:{port}")
    print(f"Python version: {sys.version}")
    print(f"Working directory: {os.getcwd()}")
    
    # 启动 Flask 应用
    app.run(
        host=host,
        port=port,
        debug=False,  # 生产环境不启用 debug
        threaded=True,  # 支持并发请求
    )
