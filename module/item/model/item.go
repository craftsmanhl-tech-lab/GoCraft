package model

import (
	"errors"
	"strings"

	"go-craftman/common"
)

// Client get this error
var (
	ErrTitleCannotBeEmpty           = errors.New("title cannot be empty")
	ErrItemIsDeleted                = errors.New("item is deleted")
	ErrTitleCannotBeEmptyWhenCreate = errors.New("title can not be empty when create")
)

const (
	EntityName = "Item"
)

// Thằng này dùng cho những phần nào dùng GET
type TodoItem struct {
	// tag_name
	common.SQLModel
	Title       string        `json:"title" gorm:"column:title;"`
	UserId      int           `json:"-" gorm:"column:user_id;"`
	Description string        `json:"description" gorm:"column:description;"`
	Status      string        `json:"status" gorm:"column:status;"`
	Image       *common.Image `json:"image" gorm:"column:image"`
	// User        *usermodel.User `json:"user" gorm:`
	// Owner *usermodel.User `json:"owner" gorm:"foreignKey:UserId;"`
	LikeCount int                `json:"liked_count" gorm:"-"`
	Owner     *common.SimpleUser `json:"owner" gorm:"foreignKey:UserId;"`
}

func (TodoItem) TableName() string {
	return "todo_items"
}

func (i *TodoItem) Mask() {
	i.SQLModel.Mask(common.DbTypeItem)

	if v := i.Owner; v != nil {
		v.Mask()
	}
}

func (i *TodoItemCreation) Validate() error {
	i.Title = strings.TrimSpace(i.Title)

	if i.Title == "" {
		return ErrTitleCannotBeEmpty
	}
	return nil
}

// CREATE
type TodoItemCreation struct {
	Id          int           `json:"id" gorm:"column:id;"`
	UserId      int           `json:"-" gorm:"column:user_id;"` //-: nghĩa là user ko đc phép định nghĩa
	Title       string        `json:"title" gorm:"column:title;"`
	Description string        `json:"description" gorm:"column:description;"`
	Image       *common.Image `json:"image" orm:"column:image"`
}

func (TodoItemCreation) TableName() string {
	return TodoItem{}.TableName()
}

// UPDATE
type TodoItemUpdate struct {
	Title       *string `json:"title" gorm:"column:title;"`
	Description *string `json:"description" gorm:"column:description;"`
	Status      *string `json:"status" gorm:"column:status;"`
}

func (TodoItemUpdate) TableName() string {
	return TodoItem{}.TableName()
}
