package main

import (
	"context"
	"log"
	"time"

	"go-craftman/cmd"
	// "go-craftman/cmd" // mở lại khi dùng cmd.Execute()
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
	// _ = godotenv.Load()
	// dsn := os.Getenv("DB_CONN")
	// systemSecret := os.Getenv("JWT_SECRET")

	// db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// db = db.Debug()

	// log.Println("DB Connection:", db)

	/////////////////////////////////////////////////////
	// service.Hàm đó
	// authStore := storage.NewSQLStore(db)
	// tokenProvider := jwt.NewTokenJWTProvider("jwt", systemSecret)
	// middlewareAuth hiện tại đang dùng chung =>
	// Vì khi mà createItem cần xác định userId nào tọa nên mình dùng ==> bắt buộc phải đi qua middleware
	// middlewareAuth := middleware.RequiredAuth(authStore, tokenProvider)

	// Kết thúc middlewareAuth

	// r := gin.Default()
	// r.Use(middleware.Recover()) // tác động xuống toàn bộ tất cả apis // Global
	// now I write to api

	// r.Static("/static", "./static")

	// v1 := r.Group("/api/v1")
	// {
	// 	v1.PUT("/upload", upload.Upload(db))
	// 	v1.POST("/register", ginuser.Register(db))
	// 	v1.POST("/login", ginuser.Login(db, tokenProvider)) // Sửa hàm login secret lấy từ file .env
	// 	// v1.GET("/profile", middleware.RequiredAuth(authStore, tokenProvider), ginuser.Profile()) // đi qua middleware để check authorize
	// 	v1.GET("/profile", middlewareAuth, ginuser.Profile()) // đi qua middleware để check authorize

	// 	// tái sử dụng middle bên trên đi
	// 	items := v1.Group("/items", middlewareAuth)
	// 	{
	// 		items.POST("", ginitem.CreateItem(db))
	// 		items.GET("", ginitem.ListItem(db))
	// 		items.GET("/:id", ginitem.GetItem(db))
	// 		// items.PUT("")
	// 		items.PATCH("/:id", ginitem.UpdateItem(db))
	// 		items.DELETE("/:id", ginitem.DeleteItem(db))
	// 		items.GET("/me", ginitem.GetMyListItem(db))
	// 	}
	// }

	// r.GET("/ping", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{"message": "pong"})
	// })

	// r.Run(":8080")

	// fix warning in main
	// if err := r.Run(":8080"); err != nil {
	// 	log.Fatal(err)
	// }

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

	// dùng service của cmd
	cmd.Execute()

	/// DEMO TIMEOUT CONTEXT

	// Context gốc: rỗng, không chứa value nào, không có cha.
	// rootCtx := context.Background()

	// ctx ( ctx ( ctx ( ctx)))
	// WithValue KHÔNG sửa context cũ, mà tạo context mới bọc bên ngoài context cha.
	// Mỗi context do WithValue tạo ra chỉ giữ đúng 1 cặp key/value và 1 tham chiếu tới cha:
	//
	//	ctx2{b: "bar"} -> ctx1{a: "foo"} -> rootCtx{}
	//
	// Value(key) tìm từ context hiện tại, không khớp key thì đi ngược lên cha,
	// tới tận gốc vẫn không thấy thì trả về nil.
	// ctx1 := context.WithValue(rootCtx, "a", "foo")

	// // ctx1 giữ sẵn key "a" => khớp ngay, trả về "foo".
	// ctx1.Value("a") // foo

	// // ctx2 bọc ctx1, nên đọc được cả value của ctx1.
	// ctx2 := context.WithValue(ctx1, "b", "bar")

	// // ctx2 chỉ giữ key "b", không khớp "a" => hỏi lên cha là ctx1 => "foo".
	// ctx2.Value("a") // foo
	// // ctx2 giữ sẵn key "b" => trả về "bar" ngay, không cần hỏi cha.
	// ctx2.Value("b") // bar

	// Chỉ tìm từ con lên cha, không có chiều ngược lại:
	// ctx1.Value("b") sẽ là nil, vì ctx1 không biết gì về ctx2.
	//
	// Lưu ý: code thật nên dùng kiểu riêng làm key (vd: type ctxKey string)
	// thay vì string thuần, để các package không vô tình trùng key của nhau.
	// context là gì = ngữ cảnh

	// Dùng := vì ctx3 và cancel là biến mới. Không bỏ cancel bằng _,
	// phải gọi nó để giải phóng tài nguyên của context.
	// ctx3, cancelFn := context.WithCancel(ctx2)

	// go func() {
	// 	time.Sleep(time.Second * 2)
	// 	cancelFn()
	// }()

	// rsChan := doSomething(ctx3)
	// <-rsChan

	// log.Println("Done")
}

func doSomething(ctx context.Context) <-chan bool {
	ch := make(chan bool)

	go func() {
		// defer phải nằm TRONG goroutine: chạy khi goroutine kết thúc.
		// Nếu đặt ngoài, ch <- true chặn doSomething trước khi kịp trả ch về cho main.
		defer func() {
			ch <- true
		}()

		for {
			select {
			case <-ctx.Done():
				return
			default:
				log.Println("Do something")
				time.Sleep(time.Second)
			}
		}
	}()

	return ch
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

// ==================================================
/*
Mô hình pub/sub kết nối với nhau thông qua broker

broker người thay mặt làm việc với tất cả các bên còn lại của 1 vòng lặp

Pod/sub:
- broker know and push
- broker should be pull
- broker it like queue

broker in pub/sub
- It should like queue
- Event Bus
*/
