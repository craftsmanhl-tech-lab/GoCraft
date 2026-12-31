package common

import "fmt"

const (
	CurrentUser = "current_user"
)

type DbType int

const (
	DbTypeItem DbType = 1
	DbTypeUser DbType = 2
)

const (
	PluginDBMain  = "mysql"
	PluginPubSub  = "pubsub"
	PluginItemAPI = "item-api"

	TopicUserLikedItem   = "TopicUserLikedUser"
	TopicUserUnLikedItem = "TopicUserUnLikedUser"
)

func Recovery() {
	if r := recover(); r != nil {
		fmt.Println("Recovered:", r)
	}
}

type TokenPayload struct {
	UId   int    `json:"user_id"`
	URole string `json:"role"`
}

func (p TokenPayload) UserId() int {
	return p.UId
}

func (p TokenPayload) Role() string {
	return p.URole
}

// Requester là 1 struct có nhiệm vụ lấy các thông tin từ token
// Ở đây nghĩa là người thực hiện truy vấn đó
type Requester interface {
	GetUserId() int
	GetEmail() string
	GetRole() string
}

// Implement ở đâu user.go

func IsAdmin(requester Requester) bool {
	return requester.GetRole() == "admin" || requester.GetRole() == "mod"
}
