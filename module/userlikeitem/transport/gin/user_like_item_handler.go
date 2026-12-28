package ginuserLikeItem

import (
	"net/http"
	"time"

	"go-craftman/common"
	itemstorage "go-craftman/module/item/storage"
	"go-craftman/module/userlikeitem/biz"
	"go-craftman/module/userlikeitem/model"
	"go-craftman/module/userlikeitem/storage"

	goservice "github.com/200Lab-Education/go-sdk"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func LikeItem(serviceCtx goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		// id, err := strconv.Atoi(c.Param("id"))
		id, err := common.FromBase58(c.Param("id"))
		if err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		requester := c.MustGet(common.CurrentUser).(common.Requester)
		db := serviceCtx.MustGet(common.PluginDBMain).(*gorm.DB)
		now := time.Now().UTC()

		store := storage.NewSQLStore(db)
		itemStore := itemstorage.NewSQLStore(db)
		business := biz.NewUserLikeItemBiz(store, itemStore)

		if err := business.LikeItem(c.Request.Context(), &model.Like{
			UserId:    requester.GetUserId(),
			ItemId:    int(id.GetLocalID()),
			CreatedAt: &now,
		}); err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(true))
	}
}
