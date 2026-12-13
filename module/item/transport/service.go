// package transport

// import (
// 	"context"

// 	"go-craftman/module/item/model"
// )

// type ItemUseCase interface {
// 	CreateItem(ctx context.Context, data *model.TodoItemCreation) error
// 	GetItem(ctx context.Context, cond map[string]interface{}) (*model.TodoItem, error)
// 	UpdateItem(ctx context.Context, cond map[string]interface{}, dataUpdate *model.TodoItemUpdate) error
// }

// type itemService struct {
// 	useCase ItemUseCase
// }

// // viết 5 cái handle trong này
