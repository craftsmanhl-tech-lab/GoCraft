package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type TodoItem struct {
	// tag_name
	Id          int        `json:"id" gorm:"column:id;"`
	Title       string     `json:"title" gorm:"column:title;"`
	Description string     `json:"description" gorm:"column:description;"`
	Status      string     `json:"status" gorm:"column:status;"`
	CreatedAt   *time.Time `json:"created_at" gorm:"column:created_at;"`           // we use * meaning allow Null in this field
	UpdatedAt   *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;"` // omitempty //not assign wrong
}

func (TodoItem) TableName() string {
	return "todo_items"
}

type TodoItemCreation struct {
	Id          int    `json:"id" gorm:"column:id;"`
	Title       string `json:"title" gorm:"column:title;"`
	Description string `json:"description" gorm:"column:description;"`
}

func (TodoItemCreation) TableName() string {
	return TodoItem{}.TableName()
}

func main() {
	// ORM
	// dsn := "root:MyStrongPassword@123@tcp(127.0.0.1:3309)/todo_db?charset=utf8mb4&parseTime=True&loc=Local"
	_ = godotenv.Load()
	dsn := os.Getenv("DB_CONN")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("DB Connection:", db)

	/////////////////////////////////////////////////////
	r := gin.Default()
	// now I write to api
	v1 := r.Group("v1")
	{
		items := v1.Group("/items")
		{
			items.POST("", CreateItem(db))
			items.GET("")
			items.GET("/:id")
			items.PUT("")
			items.PATCH("/:id")
			items.DELETE("/:id")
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

// Function value
// func CreateItem() gin.HandlerFunc {
// }
func CreateItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var itemData TodoItemCreation

		if err := c.ShouldBind(&itemData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := db.Create(&itemData).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"data": itemData.Id,
		})
	}
}
