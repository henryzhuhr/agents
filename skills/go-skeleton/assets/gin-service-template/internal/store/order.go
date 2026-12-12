package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"example.com/gin-layout/internal/model"
)

const (
	tableNameOrder     = "t_order"
	tableNameOrderItem = "t_order_item"
)

type orderRow struct {
	ID     uint64 `gorm:"column:id;primaryKey"`
	UserID uint64 `gorm:"column:user_id"`
}

func (orderRow) TableName() string { return tableNameOrder }

type orderItemRow struct {
	ID       uint64 `gorm:"column:id;primaryKey"`
	OrderID  uint64 `gorm:"column:order_id"`
	SKU      string `gorm:"column:sku"`
	Quantity int    `gorm:"column:quantity"`
}

func (orderItemRow) TableName() string { return tableNameOrderItem }

// OrderStore 描述订单存储能力。
type OrderStore interface {
	// Create 保存订单并返回持久化后的副本；订单与明细在同一事务中写入，
	// 写入时用户已不存在则返回 model.ErrUserNotFound。返回值的 Items 与仓储内部切片不共享底层数组。
	Create(ctx context.Context, order model.Order) (model.Order, error)
}

type orderStore struct {
	db *gorm.DB
}

// NewOrderStore 使用已有数据库连接创建订单仓储。
func NewOrderStore(db *gorm.DB) OrderStore {
	return &orderStore{db: db}
}

// Create implements [OrderStore.Create].
func (r *orderStore) Create(ctx context.Context, order model.Order) (model.Order, error) {
	if err := ctx.Err(); err != nil {
		return model.Order{}, err
	}
	var created model.Order
	err := r.transaction(ctx, func(tx *gorm.DB) error {
		// 事务内只读用户主键并持有共享锁，避免用户在检查与插入之间被删除。
		var user userRow
		err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Select("id").Where("id = ?", order.UserID).Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("lock ordering user: %w", err)
		}
		row := orderRow{UserID: order.UserID}
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		items := make([]orderItemRow, len(order.Items))
		for i, item := range order.Items {
			items[i] = orderItemRow{
				OrderID:  row.ID,
				SKU:      item.SKU,
				Quantity: item.Quantity,
			}
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("insert order items: %w", err)
			}
		}
		created = model.Order{
			ID:     row.ID,
			UserID: row.UserID,
			Items:  itemEntities(items),
		}
		return nil
	})
	if err != nil {
		return model.Order{}, err
	}
	return created, nil
}

// MySQL 的行锁等待超时是会话变量，必须在同一连接上设置、执行事务并恢复。
func (r *orderStore) transaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return r.db.WithContext(ctx).Connection(func(db *gorm.DB) error {
		conn := db.Statement.ConnPool.(*sql.Conn)
		var original int
		if err := conn.QueryRowContext(ctx, "SELECT @@SESSION.innodb_lock_wait_timeout").Scan(&original); err != nil {
			return fmt.Errorf("read lock wait timeout: %w", err)
		}
		const limitSeconds = 2
		if original <= limitSeconds {
			return db.Transaction(fn)
		}
		const setTimeout = "SET SESSION innodb_lock_wait_timeout = ?"
		// 即使请求取消或 SET 结果不确定，也不能让其他请求复用配置未知的连接。
		defer func() {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
			defer cancel()
			if _, err := conn.ExecContext(cleanup, setTimeout, original); err != nil {
				_ = conn.Raw(func(any) error { return driver.ErrBadConn })
			}
		}()
		if _, err := conn.ExecContext(ctx, setTimeout, limitSeconds); err != nil {
			return fmt.Errorf("set lock wait timeout: %w", err)
		}
		return db.Transaction(fn)
	})
}

func itemEntities(rows []orderItemRow) []model.OrderItem {
	items := make([]model.OrderItem, len(rows))
	for i, row := range rows {
		items[i] = model.OrderItem{SKU: row.SKU, Quantity: row.Quantity}
	}
	return items
}
