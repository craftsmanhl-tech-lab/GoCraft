package main

import (
	"log"
	"net/http"
	"os"

	"go-craftman/module/item/transport/ginitem"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// TodoItem{}.SQLModel.Name()
	// ORM
	// dsn := "root:MyStrongPassword@123@tcp(127.0.0.1:3309)/todo_db?charset=utf8mb4&parseTime=True&loc=Local"
	_ = godotenv.Load()
	dsn := os.Getenv("DB_CONN")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	db = db.Debug()

	log.Println("DB Connection:", db)

	/////////////////////////////////////////////////////
	// service.Hàm đó

	r := gin.Default()
	// now I write to api
	v1 := r.Group("v1")
	{
		items := v1.Group("/items")
		{
			items.POST("", ginitem.CreateItem(db))
			items.GET("", ginitem.ListItem(db))
			items.GET("/:id", ginitem.GetItem(db))
			// items.PUT("")
			items.PATCH("/:id", ginitem.UpdateItem(db))
			items.DELETE("/:id", ginitem.DeleteItem(db))
		}
	}

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	r.Run(":8080")

	/*
		RESTfull API:
		REpresentaional
		State
		Transfer
		Who create it ? => Roy Fielding

		Client sends a request <====== json =======> HTTP methods()  <====== HTTP =====> Server sends q request
		State Transfer
	*/
	//go get -u gorm.io/gorm@xx.xx.xx => map to version want to install
	//go get -u gorm.io/driver/mysql
	//mapping .env go get github.com/joho/godotenv
}

// Strategy design pattern
// Tôi ko biết bạn là ai, nhưng tôi biết bạn có thể đc cái tôi cần
// Saga
// Microservice in action: 3 loại saga và implement 3 loại
// pod, sub đúng giữa để mà nó đi
// nhận từng message về làm n bước tiếp theo
// mỗi bước fail thì submit 1 cái event lên
// service mà sụp cái event fail thì nó sẽ tự rollback lại
// Observation: có 1 thằng master lưu các bước bị fail, fail ở step mấy, commit đc hay ko

// Thằng kia thì dynamic hơn

// panic và recover trong golang là gì ?
// Sử dụng middleware để xử lí lỗi
// Tại sao chúng ta lại cần phải xử lý chuẩn hóa lỗi
// Status code nằm ở header, message dành cho người dùng
//
