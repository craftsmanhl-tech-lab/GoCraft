package cmd

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go-craftman/common"
	"go-craftman/component/tokenprovider/jwt"
	"go-craftman/middleware"
	"go-craftman/module/item/transport/ginitem"
	"go-craftman/module/upload"
	userstorage "go-craftman/module/user/storage"
	"go-craftman/module/user/transport/ginuser"
	ginuserLikeItem "go-craftman/module/userlikeitem/transport/gin"
	"go-craftman/pubsub"
	"go-craftman/subscriber"

	"go-craftman/plugin/rpccaller"
	"go-craftman/plugin/simple"
	"go-craftman/plugin/storage/sdkgorm"

	goservice "github.com/200Lab-Education/go-sdk"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

func newService() goservice.Service {
	service := goservice.New(
		goservice.WithName("social-todo-list"),
		goservice.WithVersion("1.0.0"),
		goservice.WithInitRunnable(sdkgorm.NewGormDB("main", common.PluginDBMain)),
		goservice.WithInitRunnable(simple.NewSimplePlugin("simple")),
		goservice.WithInitRunnable(pubsub.NewPubSub(common.PluginPubSub)),
		goservice.WithInitRunnable(rpccaller.NewApiItemCaller(common.PluginItemAPI)),
	)

	return service
}

var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "Start social TODO service",
	Run: func(cmd *cobra.Command, args []string) {
		service := newService()
		systemSecret := os.Getenv("JWT_SECRET")

		serviceLogger := service.Logger("service")

		if err := service.Init(); err != nil {
			serviceLogger.Fatalln(err)
		}

		service.HTTPServer().AddHandler(func(engine *gin.Engine) {
			engine.Use(middleware.Recover())

			// Lấy đò chơi ra từ service
			db := service.MustGet(common.PluginDBMain).(*gorm.DB)

			type CanGetValue interface {
				GetValue() string
			}

			// service.MustGet("simple").(interface {
			// 	GetValue() string
			// }).GetValue()

			log.Println(service.MustGet("simple").(CanGetValue).GetValue())

			// service.Hàm đó
			authStore := userstorage.NewSQLStore(db)
			tokenProvider := jwt.NewTokenJWTProvider("jwt", systemSecret)
			// middlewareAuth hiện tại đang dùng chung =>
			// Vì khi mà createItem cần xác định userId nào tọa nên mình dùng ==> bắt buộc phải đi qua middleware
			middlewareAuth := middleware.RequiredAuth(authStore, tokenProvider)

			v1 := engine.Group("/api/v1")
			{
				v1.PUT("/upload", upload.Upload(db))
				v1.POST("/register", ginuser.Register(db))
				v1.POST("/login", ginuser.Login(db, tokenProvider)) // Sửa hàm login secret lấy từ file .env
				// v1.GET("/profile", middleware.RequiredAuth(authStore, tokenProvider), ginuser.Profile()) // đi qua middleware để check authorize
				v1.GET("/profile", middlewareAuth, ginuser.Profile()) // đi qua middleware để check authorize

				// tái sử dụng middle bên trên đi
				items := v1.Group("/items", middlewareAuth)
				{
					items.POST("", ginitem.CreateItem(db))
					items.GET("", ginitem.ListItem(service))
					items.GET("/:id", ginitem.GetItem(db))
					// items.PUT("")
					items.PATCH("/:id", ginitem.UpdateItem(db))
					items.DELETE("/:id", ginitem.DeleteItem(db))
					items.GET("/me", ginitem.GetMyListItem(db))
					items.POST("/:id/like", ginuserLikeItem.LikeItem(service))
					items.DELETE("/:id/unlike", ginuserLikeItem.UnLikeItem(service))
					items.GET("/:id/liked-users", ginuserLikeItem.ListUserLiked(service))

				}

				rpc := v1.Group("rpc")
				{
					rpc.POST("/get_item_likes", ginitem.GetItemLikes(service))
				}
			}

			engine.POST("/ping", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "pong"})
			})
		})

		_ = subscriber.NewEngine(service).Start() // do not have errors

		if err := service.Start(); err != nil {
			serviceLogger.Fatalln(err)
		}
	},
}

func Execute() {
	// TransAddPoint outenv as a sub command
	rootCmd.AddCommand(outEnvCmd)
	rootCmd.AddCommand(cronDemoCmd)
	// rootCmd.AddCommand(cronjob)

	// rootCmd.AddCommand(startSubUserLikedRestaurantCmd)
	// rootCmd.AddCommand(startSubUserDislikedRestaurantCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
