# Store 仓储规范

本地行锁与外键示例限于同一数据所有者。独立服务见[数据边界](service-boundaries.md)。

Store 与 [业务实体](modules.md#业务模型的组织) 按同一业务边界划分。关系型仓储按表或紧密表组分文件，表映射、实际需要的仓储接口、私有实现和构造函数放在一起。下面的 GORM 映射和构造函数规则适用于使用 GORM 的项目，不因应用目录规范自动引入 ORM。

## 按表命名与文件内容

以 `t_user` 为例：

| 职责 | 命名与归属 |
| --- | --- |
| 数据库表 | `t_user` |
| Go 文件 | `internal/store/user.go`，省略 `t_` 前缀 |
| 表名常量 | 在同文件定义，例如 `tableNameUser`，值为 `t_user` |
| GORM 表映射 | `userRow`（私有），`TableName()` 返回表名常量 |
| 仓储接口 | `UserStore`，与映射及实现同文件定义 |
| 私有实现 | `userStore`，封装已有数据库连接 |
| 构造函数 | `NewUserStore(db *gorm.DB) UserStore`，接收已有连接并返回接口 |

其他表沿用同一套命名规则。同一业务包可以包含多张相关表，不要求一表一包。**只有存在实际存储操作时才定义仓储接口，不给每张表预建空 CRUD。**

构造函数不自行建立连接、不负责迁移表结构；连接的创建、复用和关闭由 `app` 管理。

## 实体、调用与事务边界

- `model.User` 是业务实体，`userRow`（`internal/store` 中的私有行结构）是 `t_user` 的 GORM 表映射。仓储在内部转换，对业务层返回业务实体，不返回 GORM 表模型、数据库句柄或查询构建器。
- `app` 将已有连接和运行配置传给 `svc.NewServiceContext`，由该构造函数创建仓储并将其接口放入 `svcCtx.Store`，同时把配置放入 `svcCtx.Config`。Service 通过这些接口执行存储操作，Handler 将业务请求交给 Service。
- 用例专用查询和存储事务留在仓储层。Service 负责业务条件和流程，调用仓储提供的操作，不直接操作 GORM，也不在业务层拼接表查询或事务。

## 示例中的订单事务

示例中订单与用户属于同一业务域。[订单仓储](../assets/gin-service-template/internal/store/order.go) 在同一事务内锁定用户行并写入订单与明细，不使用资料缓存判断用户是否存在。用户不存在时由订单 Handler 用 `errors.Is` 匹配 `model.ErrUserNotFound`。模块独立或需要替换用户来源时，按[模块边界](modules.md)在消费方定义能力接口。
