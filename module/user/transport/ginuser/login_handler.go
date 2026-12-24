package ginuser

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/component/tokenprovider"
	"go-craftman/module/user/biz"
	"go-craftman/module/user/model"
	"go-craftman/module/user/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Login(db *gorm.DB, tokenprovider tokenprovider.Provider) gin.HandlerFunc {
	return func(c *gin.Context) {
		var loginUserData model.UserLogin

		if err := c.ShouldBind(&loginUserData); err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		// tokenProvider := jwt.NewTokenJWTProvider("jwt", "MyStrongPassword@123") // secret này chỉ để demo thôi ko đưa vào dự án thực tế

		store := storage.NewSQLStore(db)
		md5 := common.NewMd5Hash()

		business := biz.NewLoginBusiness(store, tokenprovider, md5, 60*60*24*30)
		account, err := business.Login(c.Request.Context(), &loginUserData)
		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(account))
	}
}
