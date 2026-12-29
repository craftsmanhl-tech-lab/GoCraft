package biz

import (
	"context"
	"log"

	"go-craftman/common"
	"go-craftman/common/asyncjob"
	"go-craftman/module/userlikeitem/model"
)

type UserUnlikeItemStore interface {
	Find(ctx context.Context, userId, itemId int) (*model.Like, error)
	Delete(ctx context.Context, userId, itemId int) error
}

type userUnlikeItemBiz struct {
	store     UserUnlikeItemStore
	itemStore DecreaseItemStorage
}

type DecreaseItemStorage interface {
	DecreaseLikeCount(ctx context.Context, id int) error
}

func NewUserUnlikeItemBiz(store UserUnlikeItemStore, itemStore DecreaseItemStorage) *userUnlikeItemBiz {
	return &userUnlikeItemBiz{store: store, itemStore: itemStore}
}

func (biz *userUnlikeItemBiz) UnlikeItem(ctx context.Context, userId, itemId int) error {
	_, err := biz.store.Find(ctx, userId, itemId)

	// Delete if data existed
	if err == common.RecordNotFound {
		return model.ErrDidNotLikeItem(err)
	}

	if err != nil {
		return model.ErrCannotUnlikeItem(err)
	}

	if err := biz.store.Delete(ctx, userId, itemId); err != nil {
		return model.ErrCannotUnlikeItem(err)
	}

	// go func() {
	// 	defer common.Recovery()

	// 	if err := biz.itemStore.DecreaseLikeCount(ctx, itemId); err != nil {
	// 		log.Println(err)
	// 	}
	// }()

	// new Task(func(){
	// })

	job := asyncjob.NewJob(func(ctx context.Context) error {
		if err := biz.itemStore.DecreaseLikeCount(ctx, itemId); err != nil {
			return err
		}

		return nil
	})

	if err := asyncjob.NewGroup(true, job).Run(ctx); err != nil {
		log.Println(err)
	}

	return nil
}
