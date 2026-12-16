# Python Worker

在 Python 3.12+ 下首次创建项目时运行 `uv lock`。运行 `uv sync --locked`，再运行 `uv run --locked worker --once` 查看一次 tick，或 `uv run --locked worker --interval 5 --timeout 30 --retries 0` 常驻。启动立即执行，完成后开始计时间隔。秒数必须为有限正数。单次成功返回 0，失败返回 1，参数错误返回 2。常驻模式记录失败并继续下一周期。

用异步任务替换 run_task。超时依赖任务响应取消。只有连接错误和超时会触发可选重试，启用前确认任务幂等。POSIX 下 SIGTERM 和 SIGINT 允许当前尝试结束，跳过后续等待和重试。Windows 依赖 asyncio 对 Ctrl+C 的处理。

测试运行 `uv run --locked python -m unittest discover -s tests -v`。
