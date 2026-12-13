# myproject

C++20 内存键值示例。需要 CMake 3.20+ 和支持 C++20 的编译器，无第三方库依赖。

默认构建键值 CLI 和核心库。按需选择[安装 SDK](#安装和使用-sdk)、[定时 Worker](#定时-worker)、[嵌入引擎](#嵌入式引擎)或[交叉编译](#交叉编译与平台验证)。

## 构建和测试

在本目录执行以下命令。debug 预设使用 Unix Makefiles，需要安装 Make。

```sh
cmake --preset debug
cmake --build --preset debug
ctest --preset debug
printf 'SET name Ada\nGET name\n' | ./build/debug/server
```

程序依次输出 `OK` 和 `Ada`。server 从标准输入逐行读取命令，收到 EOF 后退出，数据随进程释放。键和值均为不含空白的单词。查询缺失的键返回 `NOT FOUND`，格式错误返回 `ERROR`。

使用平台默认生成器时可执行以下命令。只构建库和程序时，在第一条命令末尾加上 `-DBUILD_TESTING=OFF` 并跳过测试。

```sh
cmake -S . -B build
cmake --build build --config Debug
ctest --test-dir build -C Debug --output-on-failure
```

使用多配置生成器时，可执行文件通常位于构建目录的 Debug/ 或 Release/ 子目录。下文运行路径按单配置生成器给出。

## 扩展项目

- `include/myproject/` 声明核心库的公共接口。链接 myproject 目标即可获得公共头文件路径和 C++20 要求。
- `src/server/` 处理输入输出，`src/protocol/` 存放私有命令解析器，`src/storage/` 实现存储。新增源文件时更新根目录的 CMakeLists.txt。
- `apps/server/` 连接标准输入输出。新增可执行程序时单独定义目标并链接核心库。
- `tests/unit/` 验证存储行为，`tests/integration/` 用真实程序检查完整会话。性能测试在 `benchmarks/` 下单独构建。

## 安装和使用 SDK

默认生成静态库。关闭 BUILD_CLI 后不编译命令解析逻辑，也不安装 server.hpp。切换配置时请使用新的安装目录，避免旧文件残留。以下命令构建动态库并关闭 CLI，将 SDK 安装到独立目录。需要静态 SDK 时将 BUILD_SHARED_LIBS 设为 OFF，并使用另一组构建和安装目录。

```sh
cmake -S . -B build/shared -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=ON -DBUILD_CLI=OFF
cmake --build build/shared --config Release
cmake --install build/shared --config Release --prefix "$PWD/build/sdk"
cmake -S tests/sdk -B build/consumer -DCMAKE_BUILD_TYPE=Release -DCMAKE_PREFIX_PATH="$PWD/build/sdk"
cmake --build build/consumer --config Release
ctest --test-dir build/consumer -C Release --output-on-failure
```

安装内容包括库、公共头文件、生成的导出头、许可证和 CMake 包配置。消费端使用与 SDK 的 C++ ABI 兼容的编译器和标准库。Windows 运行动态库示例时将安装目录下的 bin 加入 PATH。

```cmake
find_package(myproject 1 CONFIG REQUIRED)
target_link_libraries(consumer PRIVATE myproject::myproject)
```

新增公共类或函数时使用 `myproject_API` 标注导出。修改公共类型布局时检查 ABI 兼容性，必要时提升主版本并重新编译消费端。

## 定时 Worker

只需 Worker 时，将 `apps/worker/` 作为独立项目，使用 `cmake -S apps/worker -B build/standalone` 配置，再构建并运行 CTest。它只需要 C++20 和平台线程支持。以下命令用于在完整工程中同时构建核心库和 Worker。

```sh
cmake -S . -B build/worker -DCMAKE_BUILD_TYPE=Release -DBUILD_WORKER=ON -DBUILD_CLI=OFF
cmake --build build/worker --config Release
ctest --test-dir build/worker -C Release --output-on-failure
./build/worker/worker --once
./build/worker/worker
```

Worker 在前台运行，便于进程管理器托管。启动后立即执行一次任务，每次完成后等待一秒再执行，任务不会重叠。`--once` 只执行一次。按 Ctrl+C 或发送 SIGTERM 请求退出，当前任务完成后停止。等待期间约每 50 毫秒检查一次停止标志。将 apps/worker/main.cpp 中的 run_task 替换为实际业务。

Unix 环境若有 Python 3.7+，CTest 会额外验证 Worker 的执行间隔以及 SIGINT、SIGTERM 退出行为。

## 嵌入式引擎

宿主链接 `myproject::myproject`，包含 `<myproject/engine.hpp>` 即可使用。参考 [examples/embed.cpp](examples/embed.cpp)。键值 CLI 调用 Engine，独立 Worker 不依赖引擎。

```sh
cmake -S . -B build/engine -DCMAKE_BUILD_TYPE=Release -DBUILD_CLI=OFF \
  -DBUILD_EXAMPLES=ON -DBUILD_BENCHMARKS=ON
cmake --build build/engine --config Release
ctest --test-dir build/engine -C Release --output-on-failure
./build/engine/embed
./build/engine/lookup_benchmark
```

- 每个 Engine 实例构造时创建独立的内存存储，析构时释放。可用 `close()` 提前清空并释放资源，重复关闭安全。关闭后读写抛出 `std::logic_error`，重新使用时请创建新实例。
- `get()` 返回值的副本，键不存在时返回 `std::nullopt`。已返回的数据不受覆盖或关闭影响。
- 同一实例的访问和关闭由宿主串行化。引擎内部没有线程池、网络监听或持久化。私有实现位于 `src/core/`，通过 PImpl 将存储布局与 Engine 的公开声明分离。
- 基准程序预先写入一万个键，再按固定顺序读取一百轮，检查命中总数并输出平均每次读取耗时。计时包含返回值复制，不包含数据初始化。比较结果时保持机器、编译器和构建参数一致。

## 交叉编译与平台验证

先确定目标系统、架构和 ABI。原生构建不依赖 Zig。以下预设面向有 Make 和 /bin/sh 的 Unix 宿主，需要 PATH 中的 Zig（本模板用 0.14.1 验证）。默认生成静态 SDK。不同目标、ABI 或工具链版本使用独立的构建和安装目录。

| 预设 | Zig 目标 | 产物 |
| --- | --- | --- |
| linux-x86_64 | x86_64-linux-musl | x86-64 ELF |
| linux-arm64 | aarch64-linux-musl | AArch64 ELF |
| windows-x86_64 | x86_64-windows-gnu | x64 PE，GNU ABI |

```sh
target=linux-arm64
cmake --preset "$target" -DBUILD_WORKER=ON -DBUILD_EXAMPLES=ON
cmake --build --preset "$target"
cmake --install "build/$target" --prefix "$PWD/build/$target/sdk"
file "build/$target"/embed*
```

在 Linux ARM64 目标环境运行对应目录下的 engine_test、storage_test、embed 和 worker --once。对 Windows 使用相应的 .exe 文件。交叉构建默认只编译测试，配置 CMAKE_CROSSCOMPILING_EMULATOR 后 CTest 可以运行两个单元测试。直接启动子进程的集成测试需在目标环境原生构建运行。记录实测结果和未运行项。

使用相同工具链独立消费上述 ARM64 SDK。切换平台时同时修改预设和 ZIG_TARGET。

```sh
cmake -S tests/sdk -B "build/$target/client" \
  -DCMAKE_TOOLCHAIN_FILE="$PWD/cmake/toolchains/zig.cmake" \
  -DZIG_TARGET=aarch64-linux-musl -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_FIND_ROOT_PATH="$PWD/build/$target/sdk"
cmake --build "build/$target/client"
```

在目标环境运行 client/consumer。通过 CMAKE_FIND_ROOT_PATH 提供目标依赖，宿主提供代码生成工具。Windows GNU 产物不能假定与 MSVC 的 C++ ABI 兼容。跨目标动态库需另行验证加载路径、导出符号和运行时依赖。

### 编写可移植代码

- 核心逻辑只依赖标准库。需要系统接口时，在 src/platform/ 下隔离实现，按 CMAKE_SYSTEM_NAME 或目标条件选择源文件。宿主条件仅用于构建工具。
- 文件路径用 std::filesystem，处理非 ASCII 文件名、换行和大小写差异。约定持久化数据的宽度和字节序，避免依赖结构体布局或 long 的宽度。
- 计时使用 steady_clock。信号处理只设置退出标记。Windows 服务停止事件与 POSIX 信号的行为需分别验证。
- 新增依赖、平台代码或 CPU 专用优化后，重建受影响的目标并在目标环境验证。不要将宿主 CPU 指令集作为发布基线。
