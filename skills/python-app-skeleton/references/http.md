# 轻量 HTTP 服务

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
uv run --locked uvicorn python_app.web:app --host 127.0.0.1 --port 8000
```

在另一个终端运行 `curl --fail --silent http://127.0.0.1:8000/healthz`，预期返回 `{"status":"ok"}`。端口已占用时，启动命令和 URL 要一起更换。验证完成后关闭进程。没有实际需求时，不默认加持久化、鉴权或部署配置；回环地址只供本机访问，不代表已完成生产部署。
