# 定时任务

从[任务示例](../assets/extensions/worker/)取 worker.py 放入生成的包，test_worker.py 放入 tests/ 并替换包名。将命令映射设为 `worker = "python_worker.worker:main"`，按实际包名调整。独立任务移除占位命令，不引入 Web 依赖。示例使用 Python 3.11 起提供的 asyncio.timeout，目标更早时改用 asyncio.wait_for。按需替换 run_task。单次任务交给外部调度器时用 --once，避免叠加定时器。常驻模式在每次完成后再等待，单进程内串行执行。多副本需要外部协调或幂等去重。

用 async with 管理连接，在 finally 释放资源。超时按单次尝试计，取消需要协作，不要吞掉 CancelledError。阻塞任务如需强制终止应使用独立子进程并回收。重试默认关闭，开启后等待 1、2、4 秒递增，最多 32 秒。停机宽限期应覆盖单次超时与清理。

运行 worker --once 确认仅执行一次。再用 --interval 1 验证相邻执行间隔，分别发送 SIGINT、SIGTERM 检查退出。单测用替身模拟超时、连接失败与重试。按需复用[日志](logging.md)。
