package ginitem

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/module/item/biz"
	"go-craftman/module/item/model"
	"go-craftman/module/item/repository"
	"go-craftman/module/item/storage"
	userLikeStore "go-craftman/module/userlikeitem/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ListItem(db *gorm.DB) func(*gin.Context) {
	/*
		var paging common.Paging

		if err := c.ShouldBind(&paging); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
						"error": err.Error(),
				})

				return
		}

		paging.Process()

		var filter model.Filter

		if err := c.ShouldBind(&filter); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
						"error": err.Error(),
				})

				return
		}

	*/

	return func(c *gin.Context) {
		var queryString struct {
			common.Paging
			model.Filter
		}
		// app.MainDb(), app.RedisConnection()
		if err := c.ShouldBind(&queryString); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		queryString.Paging.Process()

		store := storage.NewSQLStore(db)
		likeStore := userLikeStore.NewSQLStore(db)

		requester := c.MustGet(common.CurrentUser).(common.Requester) // này chính là con trỏ
		repo := repository.NewListItemRepo(store, likeStore, requester)

		business := biz.NewListItemBiz(repo, requester)

		result, err := business.ListItem(c.Request.Context(), &queryString.Filter, &queryString.Paging)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		for i := range result {
			result[i].Mask()
		}

		c.JSON(http.StatusOK, common.NewSuccessResponse(result, queryString.Paging, queryString.Filter))
	}
}

// go build -o app
// ./app cronbjob get_x
