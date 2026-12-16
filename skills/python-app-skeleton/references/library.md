# 库模式

把 [可运行的库模板](../assets/python-lib/)（含点文件）复制到新项目。保留 `src/` 布局，替换示例公开 API 和测试。默认不生成 `[project.scripts]`，也不引入 CLI 或 Web 框架；如果明确需要同时提供库和 CLI，再单独加入口。

重命名时同步修改 `[project].name`、`src/` 下的包目录、测试导入和 README。示例中分发名是 `python-lib`，导入名是 `python_lib`。一并填好初始版本、Python 兼容范围和依赖声明，运行 `uv lock` 更新锁文件。锁文件只约束本项目开发/CI；安装者按发布包元数据中的依赖范围解析。

## 从使用者角度验证

1. 在库项目根运行 `uv lock --check`、`uv sync --locked` 和 `uv run --locked python -m unittest discover -s tests -v`。
2. 用 `uv build` 生成 wheel 和源码包。用空输出目录，或选定本次构建的具体 wheel，避免测到旧版本。
3. 在项目目录之外创建干净虚拟环境，用 `uv pip install --python <环境解释器> <本次构建的 wheel>` 安装，再用该环境的解释器导入公开 API、调用一个代表性功能。不要把这一步替换成项目内的可编辑安装测试。

## 发布前

确认 PyPI 分发名称可用或由你管理，准备正确的版本、README、许可证和项目链接。构建和本地验收不会上传任何文件。只有用户明确要求发布、确认目标仓库和版本后，才用 `uv publish <刚验证的 wheel> <配套源码包>`；不要把令牌写进模板或提交到 Git。
