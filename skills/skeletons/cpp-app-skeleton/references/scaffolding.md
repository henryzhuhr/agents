# 目标与文件选择

已有项目先按现有目标增量接入。新项目只需命令或定时任务时，直接用[工具](../assets/cli/)或[任务](../assets/cpp-app-skeleton/apps/worker/)目录。完整模板的 `BUILD_CLI` 指键值会话程序 `server`，关闭它仍会构建核心库。

## 多入口

- 每个程序独立定义可执行目标和 `main`。入口放在 `apps/<name>/`，按需链接共享库。多个简单工具可以直接用 `add_executable` 分别构建。
- 根目录启用 `include(CTest)` 后可用 `add_subdirectory(apps/worker)` 接入独立 Worker。共享业务时显式链接所需目标，不让一个入口依赖另一个入口。
- 只在有独立复用或依赖边界时拆库。公共头文件能独立包含，公开依赖用 PUBLIC 传播，私有头文件跟随实现，内部依赖用 PRIVATE。显式列出源文件，避免全局编译参数。

## 裁剪键值模板

从[模板构建文件](../assets/cpp-app-skeleton/CMakeLists.txt)选取需要的块。保留核心库时取 `include/myproject/{engine,storage}.hpp`、`src/core/`、`src/storage/`、`tests/unit/` 和生成导出头的配置。替换业务时同步替换这些文件和测试。

| 需要的功能 | 在核心库上增加 |
| --- | --- |
| 键值 CLI | `apps/server/`、`src/server/`、`src/protocol/`、`server.hpp`、`tests/integration/session.*` 和对应目标、测试 |
| 安装 SDK | [安装规则与消费端](libraries.md)，保留 LICENSE |
| 宿主演示或基准 | 按需选取 [引擎示例](engine.md)及对应目标 |
| 定时任务 | `apps/worker/` 和对应子目录调用 |
| 交叉编译 | [所需预设及工具链](platforms.md) |

删除未选功能对应的选项、源文件引用、测试、安装规则和文档。只需嵌入时可省去 `include(cmake/install.cmake)`。原生构建不需要交叉预设。仅选用相关隐藏文件，避免覆盖已有配置。

更名时用合法 C++ 标识符替换 `myproject`，同步重命名公共头目录、命名空间、导出宏、生成路径、安装包和消费端。按[场景验收](acceptance.md)从空构建目录验证。
