# 存储边界

无存储需求时省略仓储。需要替换数据来源时，在用例侧定义实际消费的接口。模板的 [user.Reader](../assets/gin-service-template/internal/service/user/profile.go) 只有 GetByID，内存和 MySQL 共用这个契约，不预建 CRUD。

## 使用 GORM 时

- [UserStore](../assets/gin-service-template/internal/store/user.go) 复用应用传入的连接。文件按表名去掉前缀命名，如 `t_user` 对应 `user.go`。同文件维护表名、私有映射 `userRow`、构造函数和查询方法。
- `db.WithContext(ctx)` 传递取消和超时。将记录不存在翻译为 `model.ErrUserNotFound`，其他错误用 `database.WrapMySQL` 提取错误码并保留原始错误链。只返回[业务模型](modules.md#业务模型的组织)，不向上暴露 ORM 对象。
- 应用负责[创建及关闭连接](mysql.md)。仓储不在启动时改表。需要管理 SQL 版本时看[数据库迁移](migrations.md)。

只有写入需要原子性时再看[事务与并发](transactions.md)。独立服务之间先确认[数据所有权](service-boundaries.md)。
