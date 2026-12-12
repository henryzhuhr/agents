# 数据库迁移规范

本规范约定 `migrations/` 的命名、内容和执行方式。目标是让任意环境都能从空库按顺序构建，并且已应用的历史不会被改写。

## 目录与命名

```text
migrations/
├── 001_create_user_order_tables.sql
└── 003_check_order_item_quantity.sql
seeds/dev/002_seed_demo_user.sql  # 仅本地
```

- 文件放在项目根目录 `migrations/`，按文件名升序执行。
- 使用 `NNN_<动词>_<对象>.sql`：三位零填充序号 + 下划线 + 英文小写描述，例如 `001_create_user_order_tables.sql`。
- 同一项目固定一种编号方式；多人并行开发需要时间戳时，改用 UTC 时间戳（如 `20261120153000_add_order_status.sql`），不要混用。
- 一个文件只做一个逻辑变更；不要把无关变更塞进同一个迁移。

## 基本规则

- 已应用的迁移不可修改、重命名或删除；修复用新的迁移文件。
- 序号不复用，迁移按文件名顺序执行，不依赖执行顺序之外的手工步骤。
- 迁移只描述 schema 和相关数据变更，不读取业务配置、不调用外部服务。
- 应用启动不自动执行迁移；由迁移工具、部署流水线或运维显式执行，并记录已应用版本。同一项目只选一种迁移工具。
- Docker Compose 首次初始化空数据目录时由[初始化脚本](../assets/gin-service-template/scripts/init-mysql.sh)先执行 `migrations/*.sql`，再执行 `seeds/dev/*.sql`。两个目录各自按文件名升序执行。已有数据目录重启不会执行新增迁移，生产由迁移工具管理。
- 生产迁移不包含示例或开发数据。开发数据独立放在 `seeds/dev/`。
- 破坏性变更（删表、删列、改类型）先备份，采用 expand-contract：先加新结构并双写/回填，再切读，最后删除旧结构。
- 文件中的表名、列名与 Store 映射保持一致；不在迁移文件里配置 ORM 自动迁移。

## 从旧版模板升级

- 先查各环境的迁移记录。已有项目保留原来的迁移文件和校验和，按版本追加未执行的变更。不要用新模板覆盖整套目录。
- 已登记旧 002 的环境按原路径核对原件，缺失时参照[升级说明](../assets/gin-service-template/README.md#数据库升级与时限)恢复历史。归档只供核对和恢复，旧 002 会覆盖用户数据，禁止重放。未执行过它的环境只加载生产结构迁移，保留编号空缺。新项目无需复制旧归档及其兼容性测试。
- 应用 003 前检查并修复数量非正的历史明细，升级后确认已修改的用户名保持不变。

## 本地执行

清空本地数据并重新初始化：

```bash
docker compose down -v
docker compose up -d --wait
```

下列命令仅用于未初始化的空库，已有库只执行未应用的版本。手动执行（以下命令在 Compose 容器内使用 3306；宿主机映射端口是 3307）：

```bash
docker compose exec -T mysql mysql -uroot -proot gin_layout < migrations/001_create_user_order_tables.sql
docker compose exec -T mysql mysql -uroot -proot gin_layout < migrations/003_check_order_item_quantity.sql
# 仅本地示例；生产环境不要执行
docker compose exec -T mysql mysql -uroot -proot gin_layout < seeds/dev/002_seed_demo_user.sql
```

对宿主机自装 MySQL 执行时，使用 `mysql -h 127.0.0.1 -P 3306 ...`，并确保 `configs/config.yaml` 的 `infra.mysql.port` 与之一致。

## 验证清单

- 空库按文件名顺序执行成功。
- 在已有数据的库上向前执行成功；破坏性变更已评估备份与回滚。
- 已应用文件未被修改，新变更有新的文件。
- 代码与 schema 的部署顺序明确：先兼容旧代码，再切新结构。
- 启动前验证业务依赖的最低结构或迁移版本。新增约束时覆盖缺失、禁用、同名但条件错误以及正常升级，参见[模板检查](../assets/gin-service-template/internal/store/schema.go)。就绪探针保留轻量的依赖检查。
- 本地 Compose 初始化只用于开发；生产由迁移工具执行并记录版本。
