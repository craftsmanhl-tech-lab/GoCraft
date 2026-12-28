package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

func (s *sqlStore) ListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
	moreKeys ...string,
) ([]model.TodoItem, error) {
	var result []model.TodoItem

	db := s.db.WithContext(ctx).Where("status <> ?", "Deleted")

	// Get items of requester only
	// Thằng giúp tui mình lấy đúng những phần nào của mình thôi
	// requester := ctx.Value(common.CurrentUser).(common.Requester) // ép kiểu
	// db = db.Where("user_id = ?", requester.GetUserId())

	if f := filter; f != nil {
		if v := f.Status; v != "" {
			db = db.Where("status = ?", v)
		}
	}

	if err := db.Select("id").Table(model.TodoItem{}.TableName()).Count(&paging.Total).Error; err != nil {
		return nil, common.ErrDB(err)
	}

	for i := range moreKeys {
		db = db.Preload(moreKeys[i])
	}

	if v := paging.FakeCursor; v != "" {
		uid, err := common.FromBase58(v)
		if err != nil {
			return nil, common.ErrDB(err)
		}
		db = db.Where("id < ?", uid.GetLocalID())
	} else {
		db = db.Offset((paging.Page - 1) * paging.Limit)
	}

	// db = db.Preload("Owner")
	if err := db.Select("*").Order("id desc").
		Order("id desc").
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, common.ErrDB(err)
	}

	if len(result) > 0 {
		result[len(result)-1].Mask()
		paging.NextCursor = result[len(result)-1].FakeId.String()
	}

	return result, nil
}

// phân trang seeking dùng cho phân trang cho các đoạn giống như chat
// nhìn vào thì có thể thấy đc tất cả các lịch sử luôn
