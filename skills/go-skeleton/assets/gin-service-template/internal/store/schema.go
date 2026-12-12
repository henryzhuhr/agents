package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"example.com/gin-layout/internal/diagnostic"
)

// CheckSchema 在启动时验证用例需要的列和数量约束，不执行迁移。
func CheckSchema(ctx context.Context, db *gorm.DB) error {
	for _, query := range []string{
		"SELECT id,name FROM t_user LIMIT 0",
		"SELECT id,user_id,created_at FROM t_order LIMIT 0",
		"SELECT id,order_id,sku,quantity FROM t_order_item LIMIT 0",
	} {
		rows, err := db.WithContext(ctx).Raw(query).Rows()
		if err != nil {
			return diagnostic.Wrap("check schema (apply migrations before startup)", err)
		}
		if err := rows.Close(); err != nil {
			return diagnostic.Wrap("close schema check", err)
		}
	}
	// LIMIT 0 无法区分只应用 001 的库和已升级的库。检查 MySQL 8.4
	// 实际启用的约束及其规范化表达式，避免同名但宽松的规则被误认。
	const quantityCheck = `SELECT cc.CHECK_CLAUSE
FROM information_schema.TABLE_CONSTRAINTS AS tc
JOIN information_schema.CHECK_CONSTRAINTS AS cc
  ON cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA AND cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
JOIN information_schema.COLUMNS AS col
  ON col.TABLE_SCHEMA = tc.TABLE_SCHEMA AND col.TABLE_NAME = tc.TABLE_NAME
WHERE tc.TABLE_SCHEMA = DATABASE() AND tc.TABLE_NAME = 't_order_item'
  AND tc.CONSTRAINT_TYPE = 'CHECK' AND tc.CONSTRAINT_NAME = 'chk_order_item_quantity'
  AND tc.ENFORCED = 'YES' AND col.COLUMN_NAME = 'quantity' AND col.IS_NULLABLE = 'NO'`
	var clause string
	err := db.WithContext(ctx).Raw(quantityCheck).Row().Scan(&clause)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return diagnostic.Wrap("check order quantity constraint", err)
	}
	if !strings.EqualFold(clause, "(`quantity` > 0)") {
		return fmt.Errorf("check schema: expected enforced chk_order_item_quantity (verify migration 003)")
	}
	return nil
}
