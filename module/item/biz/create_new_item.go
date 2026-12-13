package biz

import (
	"context"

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
		return err
	}

	if err := biz.store.CreateItem(ctx, data); err != nil {
		return err
	}

	return nil
}

// circle import
