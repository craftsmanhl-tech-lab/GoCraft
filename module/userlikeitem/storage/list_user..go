package storage

import (
	"context"
	"time"

	"go-craftman/common"
	"go-craftman/module/userlikeitem/model"

	"github.com/btcsuite/btcd/btcutil/base58"
)

const timeLayout = "2006-01-02T15:04:05.999999"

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

	if v := paging.FakeCursor; v != "" {
		timeCreated, err := time.Parse(timeLayout, string(base58.Decode(v)))
		if err != nil {
			return nil, common.ErrDB(err)
		}
		db = db.Where("created_at < ?", timeCreated.Format(timeLayout))
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}

	if err := db.Select("*").
		Order("created_at desc").
		// Offset((paging.Page - 1) * paging.Limit).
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

	if len(users) > 0 {
		users[len(result)-1].Mask()
		paging.NextCursor = base58.Encode([]byte(users[len(result)-1].CreatedAt.Format(timeLayout)))
	}

	return users, nil
}

func (s *sqlStore) GetItemLikes(ctx context.Context, ids []int) (map[int]int, error) {
	result := make(map[int]int)

	type sqlData struct {
		ItemId int `gorm:"column:item_id"`
		Count  int `gorm:"column:count"`
	}

	var listLike []sqlData

	if err := s.db.Table(model.Like{}.TableName()).Select("item_id, COUNT(item_id) as `count`").
		Where("item_id in (?)", ids).
		Group("item_id").Find(&listLike).Error; err != nil {
		return nil, common.ErrDB(err)
	}

	for _, item := range listLike {
		result[item.ItemId] = item.Count
	}

	return result, nil
}
