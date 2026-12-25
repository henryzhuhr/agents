# 编码约定

公开函数标注参数和返回类型。库用明确的导出列表，避免导入时读取配置、连接网络或修改全局日志。数据值对象优先 dataclass，外部请求校验用 Pydantic，具有行为和生命周期的资源用普通类。仅在需要替换实现的边界引入 Protocol。

在入口组装依赖，业务层不导入框架。阻塞文件或数据库操作使用同步入口或隔离到线程，异步调用传递取消和期限。用 with、async with 或 finally 释放资源。仅捕获可处理的异常，用 raise ... from exc 保留原因，对外隐藏内部细节。

沿用已有质量工具。新项目需要检查时执行 `uv add --dev ruff mypy`，再运行 `uv run --locked ruff check .`、`uv run --locked ruff format --check .`、`uv run --locked mypy src`。测试按[入口页的验证步骤](../SKILL.md#验证)执行。
