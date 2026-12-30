package ginuserLikeItem

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/module/userlikeitem/biz"
	"go-craftman/module/userlikeitem/storage"
	"go-craftman/pubsub"

	goservice "github.com/200Lab-Education/go-sdk"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UnLikeItem(serviceCtx goservice.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		// id, err := strconv.Atoi(c.Param("id"))
		id, err := common.FromBase58(c.Param("id"))
		if err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		requester := c.MustGet(common.CurrentUser).(common.Requester)
		db := serviceCtx.MustGet(common.PluginDBMain).(*gorm.DB)
		store := storage.NewSQLStore(db)
		// itemStore := itemstorage.NewSQLStore(db)
		ps := serviceCtx.MustGet(common.PluginPubSub).(pubsub.PubSub)

		business := biz.NewUserUnlikeItemBiz(store, ps)

		if err := business.UnlikeItem(c.Request.Context(), requester.GetUserId(), int(id.GetLocalID())); err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(true))
	}
}
