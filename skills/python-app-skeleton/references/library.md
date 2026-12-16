# 纯库

从[项目模板](../assets/python-app/)保留公共文件，省去 `cli.py`、`web.py` 和两个入口的测试。删除 `[project.scripts]` 与 `[project.optional-dependencies]`，保留构建后端。把 README 的启动说明换成公开 API 的导入和调用示例。

在包的 `__init__.py` 定义或导出公开函数，在 `tests/test_public_api.py` 从包顶层导入并用 `unittest` 验证。确定版本、Python 兼容范围和依赖后运行 `uv lock`。锁文件只约束本项目开发和 CI，安装者按包元数据解析依赖。

## 从使用者角度验证

1. 在库项目根运行 `uv lock --check`、`uv sync --locked` 和 `uv run --locked python -m unittest discover -s tests -v`。
2. 用 `uv build` 生成 wheel 和源码包。用空输出目录，或选定本次构建的具体 wheel，避免测到旧版本。
3. 在项目目录之外创建干净虚拟环境，用 `uv pip install --python <环境解释器> <本次构建的 wheel>` 安装，再用该环境的解释器导入公开 API、调用一个代表性功能。不要把这一步替换成项目内的可编辑安装测试。

## 发布前

确认 PyPI 分发名称可用或由你管理，准备正确的版本、README、许可证和项目链接。构建和本地验收不会上传任何文件。只有用户明确要求发布、确认目标仓库和版本后，才用 `uv publish <刚验证的 wheel> <配套源码包>`；不要把令牌写进模板或提交到 Git。
