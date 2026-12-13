package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/model"
)

const tableNameUser = "t_user"

// userRow 是 t_user 的表映射，只在仓储内部使用。
type userRow struct {
	ID   uint64 `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (userRow) TableName() string { return tableNameUser }

// UserStore 复用应用的 MySQL 连接池，按主键查询用户。
type UserStore struct {
	db *gorm.DB
}

func NewUserStore(db *gorm.DB) *UserStore {
	return &UserStore{db: db}
}

// GetByID implements [example.com/gin-layout/internal/service/user.Reader.GetByID].
func (r *UserStore) GetByID(ctx context.Context, id uint64) (model.User, error) {
	var row userRow
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, database.WrapMySQL("query user", err)
	}
	return model.User{ID: row.ID, Name: row.Name}, nil
}
