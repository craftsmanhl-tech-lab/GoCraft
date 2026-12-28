package repository

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

// This is layer upper storage can receive n storage

type ListItemStorage interface {
	ListItem(
		ctx context.Context,
		filter *model.Filter,
		paging *common.Paging,
		moreKeys ...string,
	) ([]model.TodoItem, error)
}

type ItemLikeStorage interface {
	GetItemLikes(ctx context.Context, ids []int) (map[int]int, error)
}

type listItemBizRepo struct {
	store     ListItemStorage
	likeStore ItemLikeStorage
	requester common.Requester
}

func NewListItemRepo(store ListItemStorage, likeStore ItemLikeStorage, requester common.Requester) *listItemBizRepo {
	return &listItemBizRepo{store: store, likeStore: likeStore, requester: requester}
}

func (repo *listItemBizRepo) ListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
	moreKeys ...string,
) ([]model.TodoItem, error) {
	ctxStore := context.WithValue(ctx, common.CurrentUser, repo.requester)

	data, err := repo.store.ListItem(ctxStore, filter, paging, moreKeys...)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return data, nil
	}

	ids := make([]int, len(data))

	for i := range ids {
		ids[i] = data[i].Id
	}

	likeUserMap, err := repo.likeStore.GetItemLikes(ctx, ids)
	if err != nil {
		return data, nil
	}

	for i := range data {
		data[i].LikeCount = likeUserMap[data[i].Id]
	}

	return data, nil
}
