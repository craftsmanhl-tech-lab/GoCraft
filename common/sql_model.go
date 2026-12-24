package common

import (
	"time"
)

type SQLModel struct {
	Id        int        `json:"id" gorm:"column:id;"`
	CreatedAt *time.Time `json:"created_at" gorm:"column:created_at;"`           // we use * meaning allow Null in this field
	UpdatedAt *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;"` // omitempty //not assign wrong
}

// Embedded structs are a form of composition, not inheritance.
// func (SQLModel) Name() {
// }
