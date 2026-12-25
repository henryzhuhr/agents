# Redis 缓存

仅在独立的开发目录使用示例 Compose 文件，设置唯一的 `COMPOSE_PROJECT_NAME`，先确认回环端口空闲。清理时只针对该测试项目，临时数据卷确认可丢弃后用 `docker compose down -v`。

只在确有缓存或共享状态需求时复制 [cache.py](../assets/extensions/redis/cache.py) 到应用包，运行 `uv add 'redis>=6,<9'`。本地验证可单独复制 [compose.yaml](../assets/extensions/redis/compose.yaml) 并执行以下命令，示例路径按实际包名替换。

```sh
docker compose up -d --wait redis
export REDIS_URL=redis://127.0.0.1:16379/0
uv run --locked python -m python_service.cache
docker compose down
```

探针使用唯一临时键检查读写和有效期，随后删除。服务在 lifespan 中用 `async with cache() as client:` 共享连接池，Worker 在进程入口打开。关键依赖用限时 ping 检查就绪；可降级缓存读取失败时回源。用带业务前缀和版本的键，写入时显式指定 ex，数据库提交后再失效。连接重试默认关闭，避免重复执行非幂等命令。

仅在拓扑需要时改用 redis.asyncio.RedisCluster 或 redis.asyncio.sentinel.Sentinel 的 master_for。集群验证槽位、节点可达性与故障转移，Sentinel 区分监控节点和数据节点凭据。生产连接使用受信任的 TLS 和环境注入的 URL。
