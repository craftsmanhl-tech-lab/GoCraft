package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/userlikeitem/model"
)

func (s *sqlStore) ListUsers(
	ctx context.Context,
	itemId int,
	paging *common.Paging,
) ([]common.SimpleUser, error) {
	var result []model.Like

	// Model giúp Count biết phải đếm trên bảng nào
	db := s.db.Table(model.Like{}.TableName()).Where("item_id = ?", itemId)

	if err := db.Table(model.Like{}.TableName()).Select("user_id").Count(&paging.Total).Error; err != nil {
		return nil, common.ErrDB(err)
	}

	if err := db.Select("*").
		Order("created_at desc").
		Offset((paging.Page - 1) * paging.Limit).
		Limit(paging.Limit).
		Preload("User").
		Find(&result).Error; err != nil {
		return nil, common.ErrDB(err)
	}

	users := make([]common.SimpleUser, 0, len(result))

	// for i := range result {
	// 	// User là nil nếu user đã like không còn trong bảng users
	// 	if result[i].User != nil {
	// 		users = append(users, *result[i].User)
	// 	}
	// }

	// Phải lặp theo result: users đang rỗng (len = 0) nên range users không chạy lần nào
	for i := range result {
		// User là nil nếu user đã like không còn trong bảng users
		if result[i].User == nil {
			continue
		}

		user := *result[i].User
		user.UpdatedAt = nil
		user.CreatedAt = result[i].CreatedAt // thời điểm like
		users = append(users, user)
	}

	return users, nil
}
