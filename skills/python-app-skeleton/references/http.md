# 轻量 HTTP 服务

需要路由、日志和配置时，直接使用 [FastAPI 服务模板](../assets/python-service/README.md)。替换 users.py 的 Reader 实现或整个用例，在 app.py 的 lifespan 中装配自有资源并在退出时释放。入口见 main.py。按需查阅[配置](config.md)与[日志](logging.md)。

参数格式不符合请求模型时返回 422，业务参数非法返回 400，资源缺失返回 404，查询超时或连接失败返回 503，内部错误返回通用 500。新增写入时可将业务冲突映射为 409。用真实请求确认错误响应也带请求 ID。对外依赖接入后，给就绪探针增加限时检查，存活探针保持独立。

## 只需要健康接口

只有用户需要 HTTP API 时才加服务依赖。本例沿用模板的 `python_app` 包名；如果已重命名，替换下文的包路径和启动参数。用户只需要服务时，可以移除 CLI 文件、入口和专属测试，不复制其他业务层。

在应用根目录运行：

```bash
uv add fastapi uvicorn
```

新建 `src/python_app/web.py`：

```python
from fastapi import FastAPI

app = FastAPI()


@app.get("/healthz")
def health() -> dict[str, str]:
    return {"status": "ok"}
```

先验证锁文件，然后启动服务：

```bash
uv lock --check
uv run --locked uvicorn python_app.web:app --host 127.0.0.1 --port 18081
```

在另一个终端运行 `curl --fail --silent http://127.0.0.1:18081/healthz`，预期返回 `{"status":"ok"}`。端口已占用时，启动命令和 URL 要一起更换。验证完成后关闭进程。没有实际需求时，不默认加持久化、鉴权或部署配置；回环地址只供本机访问，不代表已完成生产部署。
