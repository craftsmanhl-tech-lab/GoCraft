package ginitem

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/module/item/biz"
	"go-craftman/module/item/model"
	"go-craftman/module/item/repository"
	"go-craftman/module/item/storage"
	"go-craftman/module/item/storage/restapi"

	goservice "github.com/200Lab-Education/go-sdk"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ListItem(serviceCtx goservice.ServiceContext) func(*gin.Context) {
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

		db := serviceCtx.MustGet(common.PluginDBMain).(*gorm.DB)

		apiItemCaller := serviceCtx.MustGet(common.PluginItemAPI).(interface {
			GetServiceURL() string
		})

		store := storage.NewSQLStore(db)
		// likeStore := userLikeStore.NewSQLStore(db)

		// likeStore := restapi.New("http://localhost:8000", serviceCtx.Logger("restapi.itemLikes"))
		likeStore := restapi.New(apiItemCaller.GetServiceURL(), serviceCtx.Logger("restapi.itemLikes"))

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
