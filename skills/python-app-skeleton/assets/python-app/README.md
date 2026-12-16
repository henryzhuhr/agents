# Python App

这是 `uv init` 后的目标结构示例。项目版本配置和构建后端由 uv 生成。以下示例使用分发名 `python-app`、包名 `python_app`，按实际名称和入口调整。配置好入口和依赖后运行 `uv lock`，提交 `pyproject.toml` 与 `uv.lock`，不提交 `.venv/`。

## CLI

默认环境只需要标准库。

```sh
uv sync --locked
uv run --locked python-app Ada
uv run --locked python -m unittest discover -s tests -p test_cli.py -v
```

## HTTP

启用可选依赖后运行全部测试，再启动服务。

```sh
uv sync --locked --extra http
uv run --locked --extra http python -m unittest discover -s tests -v
uv run --locked --extra http uvicorn python_app.web:app --host 127.0.0.1 --port 8000
```

在另一个终端运行 `curl --fail --silent --show-error http://127.0.0.1:8000/healthz`，预期返回 `{"status":"ok"}`。按 Ctrl+C 停止服务。

## 构建

运行 `uv build` 生成 wheel 和源码包。默认安装提供 CLI，需要 HTTP 时安装 `python-app[http]`。
