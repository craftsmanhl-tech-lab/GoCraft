package biz

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

// biz do not work with storage. It works with repository
type ListItemRepository interface {
	ListItem(
		ctx context.Context,
		filter *model.Filter,
		paging *common.Paging,
		moreKeys ...string,
	) ([]model.TodoItem, error)
}

type listItemBiz struct {
	repo      ListItemRepository
	requester common.Requester
}

func NewListItemBiz(repo ListItemRepository, requester common.Requester) *listItemBiz {
	return &listItemBiz{repo: repo, requester: requester}
}

func (biz *listItemBiz) ListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
	moreKeys ...string,
) ([]model.TodoItem, error) {
	ctxStore := context.WithValue(ctx, common.CurrentUser, biz.requester)
	data, err := biz.repo.ListItem(ctxStore, filter, paging, "Owner")
	if err != nil {
		return nil, err
	}

	return data, nil
}
