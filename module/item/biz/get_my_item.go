package biz

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

type ListMyItemStorage interface {
	GetMyListItem(
		ctx context.Context,
		filter *model.Filter,
		paging *common.Paging,
		moreKeys ...string,
	) ([]model.TodoItem, error)
}

type listMyItemBiz struct {
	store     ListMyItemStorage
	requester common.Requester
}

func NewListMyItemBiz(store ListMyItemStorage, requester common.Requester) *listMyItemBiz {
	return &listMyItemBiz{store: store, requester: requester}
}

func (biz *listMyItemBiz) GetMyListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
) ([]model.TodoItem, error) {
	ctxStore := context.WithValue(ctx, common.CurrentUser, biz.requester)
	data, err := biz.store.GetMyListItem(ctxStore, filter, paging)
	if err != nil {
		return nil, err
	}

	return data, nil
}
