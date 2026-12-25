package common

import (
	"time"
)

type SQLModel struct {
	Id        int        `json:"-" gorm:"column:id;"`
	FakeId    *UID       `json:"id" gorm:"-"`
	CreatedAt *time.Time `json:"created_at" gorm:"column:created_at;"`           // we use * meaning allow Null in this field
	UpdatedAt *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;"` // omitempty //not assign wrong
}

// Embedded structs are a form of composition, not inheritance.
// func (SQLModel) Name() {
// }

func (sqlModel *SQLModel) Mask(dbType DbType) {
	uid := NewUID(uint32(sqlModel.Id), int(dbType), 1)
	sqlModel.FakeId = &uid
}
