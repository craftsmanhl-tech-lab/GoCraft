package ginitem

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/module/item/biz"
	"go-craftman/module/item/model"
	"go-craftman/module/item/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// tầng storage (ORM) và ginitem (gin framework) là intergration test tầng handler setup dependency
// tầng handler này biết tuốt

// tầng biz unit test => moch test những interface mà nó đã sử dụng
// có thêm tầng repository => giống tầng business => có thể unit testing
// biz và repository là 2 tầng giữa => dùng interface bình thường

// Function value
// func CreateItem() gin.HandlerFunc {
// }
func CreateItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var itemData model.TodoItemCreation

		if err := c.ShouldBind(&itemData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		requester := c.MustGet(common.CurrentUser).(common.Requester) // này chính là con trỏ
		itemData.UserId = requester.GetUserId()

		store := storage.NewSQLStore(db)
		business := biz.NewCreateItemBiz(store)

		if err := business.CreateNewItem(c.Request.Context(), &itemData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(itemData))
	}
}
