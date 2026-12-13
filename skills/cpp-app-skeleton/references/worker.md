# 定时 Worker

只需任务进程时，将[独立目录](../assets/cpp-app-skeleton/apps/worker/)作为根目录。保留 `main.cpp`、CMakeLists.txt 和 tests，无需核心库。默认立即执行一次，完成后等待一秒，不重叠。宿主管理进程，任务函数负责业务。

- 保留 `--once`、参数错误码和退出处理。信号处理器只设置停止标记。等待用单调时钟，长任务设置超时或定期检查停止请求，退出时释放资源。
- 使用 `worker --once` 验证单次运行，非法参数应退出并返回 2。Unix 有 Python 3.7+ 时，CTest 额外验证间隔和 SIGINT、SIGTERM。其他平台按实际停止机制验证。
- 同时交付其他程序时看[多入口](scaffolding.md#多入口)。涉及系统服务时先确认[平台边界](platforms.md)。
