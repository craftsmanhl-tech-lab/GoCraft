package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

func (s *sqlStore) CreateItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := s.db.WithContext(ctx).Create(data).Error; err != nil {
		return common.ErrDB(err)
	}

	return nil
}

// Why did we use context
// ctx: dùng khi nào, should use khi mà các hàm .io ghi file đọc file
// gọi xuống database, gọi qua remote proceture call gì đó
// đầy là 1 trong những công cụ giúp mình kiểm soát đc những routine
// truyền đc 1 số các key value từ bên ngoài vào
