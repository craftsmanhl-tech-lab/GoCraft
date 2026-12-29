package biz

import (
	"context"
	"log"

	"go-craftman/common/asyncjob"
	"go-craftman/module/userlikeitem/model"
)

type UserLikeItemStore interface {
	Create(ctx context.Context, data *model.Like) error
}

type userLikeItemBiz struct {
	store     UserLikeItemStore
	itemStore IncreaseItemStorage
}

// /
type IncreaseItemStorage interface {
	IncreaseLikeCount(ctx context.Context, id int) error
}

func NewUserLikeItemBiz(store UserLikeItemStore, itemStore IncreaseItemStorage) *userLikeItemBiz {
	return &userLikeItemBiz{store: store, itemStore: itemStore}
}

func (biz *userLikeItemBiz) LikeItem(ctx context.Context, data *model.Like) error {
	if err := biz.store.Create(ctx, data); err != nil {
		return model.ErrCannotLikeItem(err)
	}

	// go func() {
	// 	defer common.Recovery()

	// 	if err := biz.itemStore.IncreaseLikeCount(ctx, data.ItemId); err != nil {
	// 		log.Println(err)
	// 	}
	// }()

	job := asyncjob.NewJob(func(ctx context.Context) error {
		if err := biz.itemStore.IncreaseLikeCount(ctx, data.ItemId); err != nil {
			return err
		}

		return nil
	})

	if err := asyncjob.NewGroup(true, job).Run(ctx); err != nil {
		log.Println(err)
	}

	return nil
}
