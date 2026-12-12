# Redis：连接与业务缓存分开

`cache.NewRedis(ctx, cfg, logger)` 返回 `infra.Resource[redis.UniversalClient]`，根据显式的 `mode` 创建单节点、Cluster 或 Sentinel 客户端。单节点使用 `url`，Cluster 使用种子节点 `addrs` 和可选认证，Sentinel 使用 `addrs`、`master_name` 及可选的 Redis 和 Sentinel 独立认证。Cluster 仅支持 DB 0。配置示例见模板的 `configs/config.example.yaml`。初始化时执行 PING，调用方通过 `Client()` 将客户端传给业务适配器。Cluster 健康检查采用客户端的 PING，不能证明所有分片或主节点均可用；需要更严格的就绪条件时由服务另行定义。详见 [Redis 实现](../assets/gin-service-template/internal/infra/cache/redis.go)。

- `infra/cache` 只维护客户端和通用连接配置。业务缓存的 key、TTL、读写、失效和序列化逻辑放在对应业务适配器中，例如 `internal/store/user_cache.go`，避免基础设施包引用业务 Service。
- Service 需要直接表达缓存能力时，在消费方定义小接口，由具体缓存适配器实现；只有加速存储查询的缓存也可封装为 Store 装饰器，保持 Service 的存储接口不变。
- 按实际业务明确缓存未命中、故障降级和写后失效策略。缓存用作会话、幂等或其他正确性依赖时，不把连接错误当作普通未命中。

用户资料缓存实现在 [user_cache.go](../assets/gin-service-template/internal/store/user_cache.go)。`app` 根据用户业务的 `user.cache_enabled` 决定是否用 Redis 包装 MySQL `UserStore`，启用该选项需要配置 `infra.redis`。HTTP 和 gRPC 复用装配后的接口。读取命中时返回缓存，未命中时查询 MySQL，查询成功后以五分钟 TTL 写回。未找到的用户不写缓存。

缓存读取、解码或写入失败时记录警告，继续使用 MySQL 的结果。示例未提供用户更新接口。增加写入时应定义缓存失效或更新策略，并考虑并发读写造成的旧值回填。

模板启用用户缓存时要求 Redis 启动可用，运行中允许降级且不参与就绪检查。其他用途需独立评估。

## Redis 登录限流器的归属

登录限流器提供的是 `Allow` 能力，属于基础设施能力。实现放在 `internal/infra/ratelimit/`，例如 `redis.go`；由 `app` 装配并注入 Service，业务流程在相应位置调用 `Allow`。

登录限流器不放进 `svcCtx.Store`，也不作为登录业务的 HTTP middleware。Redis 客户端仍由 `infra/cache` 等现有连接初始化模块提供；限流算法、key 和计数规则由 `infra/ratelimit` 维护，不重复建立连接。用户资料缓存等存储适配器与登录限流器按职责分别组织。
