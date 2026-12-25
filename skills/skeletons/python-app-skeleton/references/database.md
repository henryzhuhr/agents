# 使用 SQL 存储

基于[用户服务](service.md)扩展。仅需内存时无需此组件。持久化时从[数据库组件](../assets/extensions/database/)取 database.py 放入 src/python_service/，把 alembic.ini 和 migrations/ 放在项目根。仅开发演示需要 seed.py。改名后同步修改种子脚本和 migrations/env.py 的导入。已有表或迁移历史先核对现有结构，沿用原迁移链。

## 选择一种驱动

在项目根执行 `uv add 'sqlalchemy[asyncio]>=2,<3'` 和 `uv add --group migration alembic`。按部署需要选择一行。

| 场景 | 安装 | 连接 |
| --- | --- | --- |
| SQLite 文件 | `uv add aiosqlite` | `export DATABASE_URL=sqlite+aiosqlite:///demo.db` |
| MySQL 8 | `uv add asyncmy cryptography` | 用环境注入 mysql+asyncmy URL |

SQLite 相对路径取决于工作目录，跨进程建议使用绝对路径。将本地生成的 `demo.db` 和 `mysql-public.pem` 加入 `.gitignore` 或放在项目外路径，避免误提交。

仅在独立的开发目录使用示例 Compose 文件，设置唯一的 `COMPOSE_PROJECT_NAME`，先确认回环端口空闲。清理时只针对该测试项目，临时数据卷确认可丢弃后用 `docker compose down -v`。本地 MySQL 可单独复制 [compose.yaml](../assets/extensions/database/compose.yaml)，执行 `docker compose up -d --wait mysql`，使用 `export DATABASE_URL=mysql+asyncmy://demo:local-demo@127.0.0.1:13306/demo`。示例凭据仅限本机。首次连接前执行 `docker compose exec -T mysql cat /var/lib/mysql/public_key.pem > mysql-public.pem`，然后 `export MYSQL_PUBLIC_KEY="$PWD/mysql-public.pem"` 固定服务端公钥。重建数据卷后重新获取。远程部署使用受信任的 TLS 连接。

## 迁移和查询

在空的开发库执行以下命令。迁移与部署分开，只有受控的迁移任务运行 Alembic。种子按主键查缺插入，串行运行，不覆盖已有用户。

```sh
uv run --locked --group migration alembic upgrade head
uv run --locked python seed.py
uv run --locked python -c 'import asyncio
from python_service.database import database
async def check():
    async with database() as reader:
        assert (await reader.get(1)).name == "Alice"
        assert await reader.get(2) is None
asyncio.run(check())'
```

## 接入 HTTP

在 app.py 中导入 `from sqlalchemy.exc import SQLAlchemyError` 和 `from .database import SqlReader, database`。将 lifespan 中 reader 的赋值及清理替换为下面的代码。保留显式注入的测试替身，所有权归调用者。未配置或连接失败直接启动失败。原有路由测试改为显式传 MemoryReader。

```python
if reader is not None:
    app.state.reader = reader
    try:
        yield
    finally:
        app.state.reader = None
else:
    async with database() as sql:
        app.state.reader = sql
        try:
            yield
        finally:
            app.state.reader = None
```

从原 `ready()` 移除 `@app.get("/readyz")` 装饰器（原函数仅保留 `/startupz`，只检查装配），避免旧路由遮蔽新的 `/readyz` 处理器。`/livez` 保持独立。新增 `/readyz` 处理器：

```python
@app.get("/readyz")
async def readiness() -> Response:
    current = getattr(app.state, "reader", None)
    if current is None:
        return error(503, "Not ready")
    if isinstance(current, SqlReader):
        try:
            await current.check()
        except (TimeoutError, SQLAlchemyError):
            return error(503, "Not ready")
    return JSONResponse({"status": "ok"})
```

验证用户查询后停掉开发库，确认就绪失败，恢复后重新检查。测试完成执行 `docker compose down`。

## 事务和变更

每个并发任务独占 Session。写操作用 `async with reader.sessions.begin() as session:`，把同一 session 传给所有参与写入的方法。正常退出提交，异常退出回滚。用一次主动抛错的写入和新会话查询验证回滚。MySQL 按进程预算设置 pool_size、max_overflow 和 pool_timeout，所有副本连接总和要在服务端限制以内。

新增版本执行 `uv run --locked --group migration alembic revision -m add_field` 并手写 upgrade 和 downgrade，审查后在临时库演练。001 的 downgrade 会删表，只在可丢弃的空测试库验证。MySQL DDL 可能隐式提交，失败后先检查实际表结构与版本。
