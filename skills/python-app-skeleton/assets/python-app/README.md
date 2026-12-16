# Python App

使用 Python 3.12 和 [uv](https://docs.astral.sh/uv/) 的最小可安装应用示例。默认只有 CLI，不依赖第三方运行时库，测试使用标准库 `unittest`。

```bash
uv lock # 仅首次生成，或在修改依赖后更新
uv sync --locked
uv run --locked python-app Ada
uv run --locked python -m unittest discover -s tests -v
```

`pyproject.toml` 声明依赖，`uv.lock` 锁定解析结果，`.python-version` 指定默认解释器。安装运行依赖用 `uv add <包名>`，开发依赖用 `uv add --dev <包名>`，不要用 `pip install` 手动修改项目环境。把 `pyproject.toml` 和 `uv.lock` 一起提交，不提交 `.venv/`。

构建 wheel 或源码包时运行 `uv build`。
