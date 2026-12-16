# 测试与安装验证

新项目首次生成时运行 `uv lock`。从项目根执行 uv lock --check、uv sync --locked 和 uv run --locked python -m unittest discover -s tests -v。核对实际运行数、跳过和失败。已有 pytest 工程运行其既有测试命令。用替身覆盖业务分支，再用真实进程验证入口、输出、错误码和退出。

构建时使用新的临时目录。以下命令适用于 POSIX shell。

```sh
check_dir=$(mktemp -d)
uv build --out-dir "$check_dir/dist"
uv venv "$check_dir/env"
uv pip install --python "$check_dir/env/bin/python" "$check_dir"/dist/*.whl
cd "$check_dir"
```

从 env/bin 运行安装后的命令，或用 env/bin/python -I 导入公开 API。核对 wheel 中的 Requires-Dist 和命令声明，确认没有借用源码目录、其他入口或开发依赖。服务选空闲端口，限制请求等待时间，在 finally 发送终止信号并等待进程退出。

## 自动检查独立入口

在 Skill 根目录执行 [check-entry.py](../scripts/check-entry.py)。它校验锁文件，构建并安装到临时环境，在项目目录外运行命令，最后清理。--forbid 接收需要排除的顶层导入名，可重复。只传入能自行退出的命令。

```sh
samples=$(mktemp -d)
for name in python-app python-lib python-worker python-service
do
    cp -R "assets/$name" "$samples/$name"
    uv lock --directory "$samples/$name"
done
python3 scripts/check-entry.py --forbid fastapi "$samples/python-app" -- python-app Ada
python3 scripts/check-entry.py --forbid python_app "$samples/python-lib" -- python -I -c 'from python_lib import greet; print(greet("Ada"))'
python3 scripts/check-entry.py --forbid uvicorn "$samples/python-worker" -- worker --once
python3 scripts/check-entry.py --forbid httpx "$samples/python-service" -- user-api --help
```

服务的 --help 只检查入口。仍需按模板说明启动并验证真实 HTTP 请求。
