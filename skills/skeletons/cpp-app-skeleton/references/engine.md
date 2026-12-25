# 嵌入式引擎

按[文件清单](scaffolding.md#裁剪键值模板)选取核心库。只需嵌入时使用 `examples/embed.cpp` 验证宿主调用，省去 CLI、Worker 和安装规则。保留完整示例时关闭 BUILD_CLI，开启 BUILD_EXAMPLES。

- 宿主负责进程、信号和调度。引擎不依赖标准输入输出或隐式后台线程。用 RAII 管理资源，明确所有权、返回值有效期和并发边界。
- 示例采用实例隔离和宿主串行访问。测试独立实例、重复关闭、关闭后访问和已返回数据。并发共享时明确同步策略并增加并发测试。
- 按业务替换存储实现。只有独立调度、配置或平台资源时再拆分相关模块。对外发布时补充 [SDK 验证](libraries.md)。

## 需要性能数据时

选取 `benchmarks/lookup.cpp`，使用 Release 和 BUILD_BENCHMARKS。固定数据规模与访问模式，分离准备和计时，校验命中数。参考[运行方式与计时范围](../assets/cpp-app-skeleton/README.md#嵌入式引擎)。
