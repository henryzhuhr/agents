# 库与安装导出

只有库需求时，从实际公共接口出发。最小库保留根 CMakeLists.txt、`include/<项目>/`、`src/` 和对应测试。无需 CLI、Worker、键值模型或引擎。示例以 mathkit 为名，在 project 声明后定义目标。

```cmake
add_library(mathkit src/add.cpp)
add_library(mathkit::mathkit ALIAS mathkit)
target_compile_features(mathkit PUBLIC cxx_std_20)
target_include_directories(mathkit PUBLIC
    "$<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>"
    "$<INSTALL_INTERFACE:include>")
```

不写死库类型，使用 `BUILD_SHARED_LIBS` 选择静态或动态。共享库按[完整目标](../assets/cpp-app-skeleton/CMakeLists.txt)配置 GenerateExportHeader、生成目录和可见性。公开符号标注导出宏，静态消费者继承静态宏。分别用不同目录构建两种库。

## 需要向外分发时

1. 定义项目版本，包含 GNUInstallDirs，安装接口路径与 `CMAKE_INSTALL_INCLUDEDIR` 一致。参考[安装规则](../assets/cpp-app-skeleton/cmake/install.cmake)，仅保留实际库、公共头、生成导出头、许可证和包配置。移除键值 CLI 的头文件特例。
2. 采用[独立消费端](../assets/cpp-app-skeleton/tests/sdk/)的构建方式，用真实 API 替换引擎调用。公开依赖需要在包配置中先解析。核对 ABI、运行库、资源释放边界与版本兼容策略。
3. 按[安装与验证命令](../assets/cpp-app-skeleton/README.md#安装和使用-sdk)使用空前缀安装，消费端只从安装目录查找包。Windows 上将安装的 DLL 目录加入 PATH。检查[安装产物](acceptance.md)。
