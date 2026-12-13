---
name: cpp-app-skeleton
description: 初始化、裁剪或审查 C++20 与 CMake 项目骨架，覆盖 CLI、Worker、多入口、静态库、动态库、SDK 安装导出和嵌入式引擎。也适用于跨平台设计、交叉编译、目标验证及 CTest 布局。普通业务逻辑修改无需触发。
---

# C++ 项目骨架

先确认交付物、宿主和目标平台。未指定目标时采用可移植的 C++20，先验证本机。已有项目先检查仓库约定、CMake 目标和工具链，按需迁移并保留接口。仅要求规划或审查时直接给出方案或发现。

## 选择起点

按任务只选一个起点。简单程序直接使用对应目录作为项目根目录，按实际需求替换示例和测试。

| 需求 | 起点 |
| --- | --- |
| 单一命令行工具 | [最小 CLI](assets/cli/)，替换工具名和参数处理，同步更新测试 |
| 定时任务或常驻进程 | [独立 Worker](assets/cpp-app-skeleton/apps/worker/)，替换 `run_task`。涉及调度或退出时看 [Worker](references/worker.md) |
| 静态库、动态库或可安装 SDK | [库与安装导出](references/libraries.md) |
| 嵌入式引擎、键值示例或性能测试 | [引擎与基准](references/engine.md) |
| 多入口、目标拆分或裁剪完整模板 | [目标与文件选择](references/scaffolding.md) |
| 指定跨平台约束或交叉编译 | [平台与工具链](references/platforms.md) |

只交付需要的源码、测试、构建配置和文档。复用模板时保留 [MIT 声明](assets/cpp-app-skeleton/LICENSE)。系统调用隔离在私有实现中。涉及目标 ABI、平台接口或 CPU 专用优化时先核对平台约束。

## 本机验证

使用 CMake 3.20+ 和支持 C++20 的编译器。在项目根目录运行：

```sh
cmake -S . -B build -DCMAKE_BUILD_TYPE=Debug
cmake --build build --config Debug
ctest --test-dir build -C Debug --output-on-failure --no-tests=error
```

实际运行交付物，核对构建目标和依赖，按平台报告结果与未验证项。独立消费端、跨目标和裁剪检查见[场景验收](references/acceptance.md)。
