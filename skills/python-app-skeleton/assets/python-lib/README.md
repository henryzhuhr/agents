# python-lib

以 uv 管理的纯 Python 库示例，不包含 CLI 或第三方运行时依赖。

```python
from python_lib import greet

assert greet("Ada") == "Hello, Ada!"
```

## 本地开发

```sh
uv lock # 仅首次生成，或在修改依赖后更新
uv sync --locked
uv run --locked python -m unittest discover -s tests -v
uv build
```

`uv.lock` 用于复现本项目的开发和测试环境。使用者安装 wheel 时，依赖由包的元数据解析，不受这个锁文件约束。
