package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"go-craftman/component/tokenprovider/jwt"
	"go-craftman/middleware"
	"go-craftman/module/item/transport/ginitem"
	"go-craftman/module/upload"
	"go-craftman/module/user/storage"
	"go-craftman/module/user/transport/ginuser"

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

// CREATE
type TodoItemCreation struct {
	Id          int    `json:"id" gorm:"column:id;"`
	Title       string `json:"title" gorm:"column:title;"`
	Description string `json:"description" gorm:"column:description;"`
}

func (TodoItemCreation) TableName() string {
	return TodoItem{}.TableName()
}

// UPDATE
type TodoItemUpdate struct {
	Title       *string `json:"title" gorm:"column:title;"`
	Description *string `json:"description" gorm:"column:description;"`
	Status      *string `json:"status" gorm:"column:status;"`
}

func (TodoItemUpdate) TableName() string {
	return TodoItem{}.TableName()
}

type Paging struct {
	Page  int   `json:"page" form:"page"`
	Limit int   `json:"limit" form:"limit"`
	Total int64 `json:"total" form:"-"`
}

func (p *Paging) Process() {
	if p.Page < 1 {
		p.Page = 1
	}

	if p.Limit <= 1 {
		p.Limit = 1
	}

	if p.Limit >= 100 {
		p.Limit = 100
	}
}

func main() {
	// ORM
	// dsn := "root:MyStrongPassword@123@tcp(127.0.0.1:3309)/todo_db?charset=utf8mb4&parseTime=True&loc=Local"
	_ = godotenv.Load()
	dsn := os.Getenv("DB_CONN")
	systemSecret := os.Getenv("JWT_SECRET")

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	db = db.Debug()

	log.Println("DB Connection:", db)

	/////////////////////////////////////////////////////
	// service.Hàm đó
	authStore := storage.NewSQLStore(db)
	tokenProvider := jwt.NewTokenJWTProvider("jwt", systemSecret)
	// middlewareAuth hiện tại đang dùng chung =>
	// Vì khi mà createItem cần xác định userId nào tọa nên mình dùng ==> bắt buộc phải đi qua middleware
	middlewareAuth := middleware.RequiredAuth(authStore, tokenProvider)

	// Kết thúc middlewareAuth

	r := gin.Default()
	r.Use(middleware.Recover()) // tác động xuống toàn bộ tất cả apis // Global
	// now I write to api

	r.Static("/static", "./static")

	v1 := r.Group("/api/v1")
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
			items.GET("", ginitem.ListItem(db))
			items.GET("/:id", ginitem.GetItem(db))
			// items.PUT("")
			items.PATCH("/:id", ginitem.UpdateItem(db))
			items.DELETE("/:id", ginitem.DeleteItem(db))
			items.GET("/me", ginitem.GetMyListItem(db))
		}
	}

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// r.Run(":8080")

	// fix warning in main
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}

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
// defer là nghĩa là thằng vào vào sau thì ra trước
// cái nào vào đầu tiên sẽ ra cuối dùng
// Gin giúp bảo kê handler khi mà có gì xảy ra

/*
Gin middleware: khi mà đi qua từng middleware này thì dữ liệu sẽ được chuyển đổi
nó sẽ được làm khác đi. Nó sẽ được thêm vào, nó sẽ có logic gì đó liên quan tới, để mà nó sẽ
tái sử dụng được những cái lớp này

Middleware functions are functions that
have access to the request data, and the
next middleware function in the
application’s request-response cycle.

• Execute any code.
• Make changes to the request and the response
  objects.
• End the request-response cycle.
• Call the next middleware function in the stack

Filter => phối hợp để tạo ra kết quả cuối cùng có thể tái sử dụng

CDN: nó cache ngay chỗ nào gần nhất
content delivery network
cache lên tren proxy cuối cùng luôn

ví dụ: bạn có user ở mỹ thì nó sẽ lấy chỗ nào gần nhất
Nó cache ở đó luôn rồi, nó ko cần phải chui về cái package của mình có lấy
Việt Nam thì chạy qua server của singapore gần mình nhất
*/
