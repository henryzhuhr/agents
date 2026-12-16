# 进程日志与请求上下文

[logs.py](../assets/python-service/src/python_service/logs.py)只依赖标准库，可单独复制到应用包。可执行入口调用 configure("INFO", "json") 或 configure("DEBUG", "text") 配置根日志到 stderr。库只用 logging.getLogger(__name__)。接入第三方库时核对传播设置，避免重复输出。

[HTTP 中间件](../assets/python-service/src/python_service/app.py)校验或创建 X-Request-ID 与 X-Trace-ID，写入 ContextVar，在 finally 恢复。跨进程或消息边界显式传递标识。访问日志只记录方法、路由模板、状态码、耗时与标识。不要传入查询串、认证头、请求体、密钥或个人数据。格式器遮盖常见 key=value 或 key: value 敏感字段及其后内容，异常仅记录调用帧。任意文本仍需调用方筛选。
