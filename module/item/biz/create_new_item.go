package biz

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

// Handler -> Biz {-> Repository} -> Store
type CreateItemStorage interface {
	CreateItem(ctx context.Context, data *model.TodoItemCreation) error // public function
}

type createItemBiz struct { // private function
	store CreateItemStorage
}

func NewCreateItemBiz(store CreateItemStorage) *createItemBiz {
	return &createItemBiz{store: store}
}

func (biz *createItemBiz) CreateNewItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := data.Validate(); err != nil {
		return common.ErrorNotEmptyWhenCreate(common.ErrorNotEmptyWhenCreate(err))
	}

	if err := biz.store.CreateItem(ctx, data); err != nil {
		return common.ErrCannotCreateEntity(model.EntityName, err)
	}

	return nil
}

// circle import
