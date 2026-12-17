package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"

	"gorm.io/gorm"
)

func (s *sqlStore) GetItem(ctx context.Context, cond map[string]interface{}) (*model.TodoItem, error) {
	var data model.TodoItem

	// if err := s.db.WithContext(ctx).Where(cond).First(&data).Error; err != nil {
	// 	return nil, err
	// }
	if err := s.db.Where(cond).First(&data).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, common.RecordNotFound
		}
		return nil, common.ErrDB(err)
	}

	return &data, nil
}
