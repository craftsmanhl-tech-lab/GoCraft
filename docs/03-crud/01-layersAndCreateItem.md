# Bài 3.1. Kiến trúc 4 tầng và API tạo item (`POST /api/v1/items`)

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Hiểu vì sao code API được chia thành các tầng **transport → biz → storage → model**.
- Hiểu **interface** trong Go và vì sao tầng `biz` dùng nó.
- Viết xong API **tạo công việc mới**, gửi request và thấy dòng mới xuất hiện trong MySQL.

**Nội dung bài trước:** server Gin chạy được `GET /ping` và kết nối được MySQL ([Bài 1](../01-setup/01-setupProjectAndMySQL.md)), bạn đã nắm các khái niệm REST ([Bài 2](../02-restful/01-restfulApiConcepts.md)).

---

# I. Vì sao phải chia tầng?

Cách viết "dễ nhất" là nhét hết vào một hàm handler: đọc JSON, kiểm tra, viết SQL, trả JSON. Khi dự án lớn dần, cách này gây ra 3 vấn đề: code dài và rối, khó sửa (đổi database là sửa khắp nơi) và rất khó viết test.

Giải pháp: mỗi tầng chỉ làm **một việc**.

```mermaid
flowchart LR
    C["Client"] -- "HTTP + JSON" --> T["transport/ginitem<br/>(handler)"]
    T -- "gọi" --> B["biz<br/>(nghiệp vụ)"]
    B -- "gọi qua interface" --> S["storage<br/>(GORM)"]
    S -- "SQL" --> D[("MySQL")]
    M["model<br/>(struct dữ liệu)"] -.-> T
    M -.-> B
    M -.-> S
```

| Tầng | Thư mục | Việc của nó | Việc nó **không** làm |
| --- | --- | --- | --- |
| **transport** (handler) | `module/item/transport/ginitem` | Nhận request, đọc dữ liệu, gọi `biz`, trả JSON | Không chứa luật nghiệp vụ, không viết SQL |
| **biz** (business) | `module/item/biz` | Luật nghiệp vụ: kiểm tra hợp lệ, quyết định có cho tạo không | Không biết Gin, không biết GORM |
| **storage** | `module/item/storage` | Đọc/ghi database | Không kiểm tra luật nghiệp vụ |
| **model** | `module/item/model` | Định nghĩa struct dữ liệu và hàm kiểm tra dữ liệu | Không gọi tầng nào |

Chiều gọi chỉ đi **một hướng**: `handler → biz → storage`. Tầng dưới không bao giờ `import` ngược tầng trên (nếu làm vậy Go báo lỗi `import cycle not allowed`).

## Interface: sợi dây nối `biz` với `storage`

Trong `biz`, ta không viết "tôi cần `sqlStore` của GORM" mà viết "tôi cần **bất cứ thứ gì biết hàm `CreateItem`**":

```go
type CreateItemStorage interface {
	CreateItem(ctx context.Context, data *model.TodoItemCreation) error
}
```

Go có đặc điểm: struct nào **có đủ các hàm** của interface thì tự động thỏa mãn interface, không cần khai báo `implements`. Nhờ vậy:

- `biz` không phụ thuộc GORM hay MySQL.
- Khi viết **unit test** cho `biz`, ta đưa vào một `storage` giả (mock) mà không cần database thật.

---

# II. Chuẩn bị thư mục

Ở thư mục gốc project:

```bash
mkdir -p common
mkdir -p module/item/model
mkdir -p module/item/storage
mkdir -p module/item/biz
mkdir -p module/item/transport/ginitem
```

Các file sẽ tạo trong bài này:

```text
common/
├── sql_model.go
└── app_response.go
module/item/
├── model/item.go
├── storage/sql.go
├── storage/insert.go
├── biz/create_new_item.go
└── transport/ginitem/create_new_item_handler.go
```

---

# III. Viết code, từ dưới lên trên

Ta đi từ tầng ít phụ thuộc nhất (common, model) lên tầng handler.

## Bước 1. `common/sql_model.go`: các cột dùng chung

Bảng nào cũng có `id`, `created_at`, `updated_at`. Viết một lần, dùng lại nhiều nơi:

```go
package common

import "time"

type SQLModel struct {
	Id        int        `json:"id" gorm:"column:id;"`
	CreatedAt *time.Time `json:"created_at" gorm:"column:created_at;"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" gorm:"column:updated_at;"`
}
```

**Giải thích:**

- **Struct tag** `` `json:"id" gorm:"column:id;"` ``: `json:"id"` cho biết khi chuyển sang JSON thì trường này tên là `id`; `gorm:"column:id;"` cho biết nó ứng với cột `id` trong bảng.
- `*time.Time` (có dấu `*`): con trỏ, cho phép giá trị là `nil`. Cột `datetime` trong database có thể `NULL`, nên cần kiểu cho phép "không có giá trị".
- `omitempty`: nếu giá trị rỗng thì **bỏ hẳn** trường đó khỏi JSON.

## Bước 2. `common/app_response.go`: khuôn JSON khi thành công

Mọi response thành công đều có dạng `{"data": ...}`. Khi có phân trang thì thêm `paging`, `filter`:

```go
package common

type successRes struct {
	Data   interface{} `json:"data"`
	Paging interface{} `json:"paging,omitempty"`
	Filter interface{} `json:"filter,omitempty"`
}

func NewSuccessResponse(data, paging, filter interface{}) *successRes {
	return &successRes{Data: data, Paging: paging, Filter: filter}
}

func SimpleSuccessResponse(data interface{}) *successRes {
	return NewSuccessResponse(data, nil, nil)
}
```

`interface{}` là kiểu "nhận được mọi giá trị", nên `Data` chứa được một item, một mảng item hay `true`.

## Bước 3. `module/item/model/item.go`: struct dữ liệu

```go
package model

import (
	"errors"
	"strings"

	"go-craftman/common"
)

var (
	ErrTitleCannotBeEmpty           = errors.New("title cannot be empty")
	ErrItemIsDeleted                = errors.New("item is deleted")
	ErrTitleCannotBeEmptyWhenCreate = errors.New("title can not be empty when create")
)

const EntityName = "Item"

// TodoItem: dữ liệu đầy đủ của một dòng trong bảng todo_items
type TodoItem struct {
	common.SQLModel
	Title       string `json:"title" gorm:"column:title;"`
	Description string `json:"description" gorm:"column:description;"`
	Status      string `json:"status" gorm:"column:status;"`
}

func (TodoItem) TableName() string {
	return "todo_items"
}

// TodoItemCreation: dữ liệu client được phép gửi lên khi TẠO
type TodoItemCreation struct {
	Id          int    `json:"id" gorm:"column:id;"`
	Title       string `json:"title" gorm:"column:title;"`
	Description string `json:"description" gorm:"column:description;"`
}

func (TodoItemCreation) TableName() string {
	return TodoItem{}.TableName()
}

func (i *TodoItemCreation) Validate() error {
	i.Title = strings.TrimSpace(i.Title)

	if i.Title == "" {
		return ErrTitleCannotBeEmpty
	}

	return nil
}

// TodoItemUpdate: dữ liệu client được phép gửi lên khi SỬA (sẽ dùng ở bài tập)
type TodoItemUpdate struct {
	Title       *string `json:"title" gorm:"column:title;"`
	Description *string `json:"description" gorm:"column:description;"`
	Status      *string `json:"status" gorm:"column:status;"`
}

func (TodoItemUpdate) TableName() string {
	return TodoItem{}.TableName()
}
```

**Giải thích khái niệm:**

- **Embedded struct** (`common.SQLModel` viết không kèm tên trường): `TodoItem` "mượn" luôn các trường `Id`, `CreatedAt`, `UpdatedAt`. Đây là **composition** (ghép), không phải kế thừa.
- **`TableName()`**: GORM gọi hàm này để biết struct ứng với bảng nào. Không khai báo thì GORM tự đoán tên bảng và có thể sai.
- **Vì sao tách `TodoItemCreation` khỏi `TodoItem`?** Client chỉ được phép gửi `title` và `description` khi tạo. Nếu dùng chung một struct, client có thể gửi cả `status`, `created_at` để can thiệp dữ liệu mà ta không muốn.
- **Vì sao `TodoItemUpdate` dùng con trỏ `*string`?** Để phân biệt "client **không gửi** trường này" (`nil`) với "client gửi chuỗi rỗng" (`""`). Khi sửa một phần (`PATCH`) ta chỉ cập nhật các trường được gửi.
- **Receiver `(i *TodoItemCreation)`**: hàm `Validate` gắn vào struct, dùng được qua `data.Validate()`. Dùng `*` để sửa được trực tiếp `Title` (gọt khoảng trắng thừa) trên bản gốc.

## Bước 4. `module/item/storage/sql.go`: kho dữ liệu

```go
package storage

import "gorm.io/gorm"

type sqlStore struct {
	db *gorm.DB
}

func NewSQLStore(db *gorm.DB) *sqlStore {
	return &sqlStore{db: db}
}
```

`sqlStore` giữ kết nối `db`. Mọi hàm đọc/ghi database sẽ là **method** của nó. Hàm `NewSQLStore` là "hàm khởi tạo" theo thông lệ của Go (Go không có constructor).

## Bước 5. `module/item/storage/insert.go`: ghi vào database

```go
package storage

import (
	"context"

	"go-craftman/module/item/model"
)

func (s *sqlStore) CreateItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := s.db.WithContext(ctx).Create(data).Error; err != nil {
		return err
	}

	return nil
}
```

**Giải thích:**

- `Create(data)`: GORM tự sinh câu `INSERT INTO todo_items (title, description) VALUES (...)`, rồi **ghi ngược `id` mới sinh vào `data.Id`**.
- `.Error`: GORM không trả `error` trực tiếp mà để trong trường `Error` của kết quả.
- **`context.Context`**: "phiếu theo dõi" đi kèm request. Khi client hủy request hoặc quá thời gian chờ, `ctx` báo cho tầng database biết để dừng sớm, tránh tốn tài nguyên. Quy ước của Go: `ctx` luôn là **tham số đầu tiên**.

## Bước 6. `module/item/biz/create_new_item.go`: nghiệp vụ

```go
package biz

import (
	"context"

	"go-craftman/module/item/model"
)

// biz chỉ biết "một thứ có hàm CreateItem", không biết đó là GORM hay gì khác
type CreateItemStorage interface {
	CreateItem(ctx context.Context, data *model.TodoItemCreation) error
}

type createItemBiz struct {
	store CreateItemStorage
}

func NewCreateItemBiz(store CreateItemStorage) *createItemBiz {
	return &createItemBiz{store: store}
}

func (biz *createItemBiz) CreateNewItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := data.Validate(); err != nil {
		return err
	}

	return biz.store.CreateItem(ctx, data)
}
```

**Quy ước viết hoa của Go:** tên **viết hoa chữ đầu** (`CreateItemStorage`, `NewCreateItemBiz`) là **public**, package khác dùng được. Tên **viết thường** (`createItemBiz`) là **private**, chỉ dùng trong package.

## Bước 7. `module/item/transport/ginitem/create_new_item_handler.go`: handler

```go
package ginitem

import (
	"net/http"

	"go-craftman/common"
	"go-craftman/module/item/biz"
	"go-craftman/module/item/model"
	"go-craftman/module/item/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var itemData model.TodoItemCreation

		// 1. Đọc JSON client gửi lên và đổ vào struct
		if err := c.ShouldBind(&itemData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 2. Lắp các tầng lại với nhau: storage -> biz
		store := storage.NewSQLStore(db)
		business := biz.NewCreateItemBiz(store)

		// 3. Gọi nghiệp vụ
		if err := business.CreateNewItem(c.Request.Context(), &itemData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 4. Trả kết quả
		c.JSON(http.StatusOK, common.SimpleSuccessResponse(itemData))
	}
}
```

**Giải thích:**

- Hàm `CreateItem(db)` **trả về một hàm** (`func(c *gin.Context)`). Đây là cách "bơm" `db` vào handler: hàm ngoài nhận `db`, hàm trong (closure) nhớ lại `db` và dùng mỗi khi có request.
- `c.ShouldBind(&itemData)`: Gin đọc body JSON và điền vào struct theo `json` tag. Dữ liệu sai định dạng thì trả lỗi.
- `c.Request.Context()`: lấy `context.Context` của request để truyền xuống `biz` và `storage`.
- **Handler là nơi duy nhất "biết tuốt"**: nó biết Gin, GORM, `biz`, `storage` và là chỗ lắp ghép chúng (gọi là *dependency injection* thủ công). Các tầng giữa chỉ làm việc qua interface.
- Tạm thời, mọi lỗi đều trả `400` với `{"error": "..."}`. Bài 4 và bài 5 sẽ chuẩn hóa lại.

## Bước 8. Khai báo route trong `main.go`

Thay nội dung `main.go` của bài 1 bằng:

```go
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
	_ = godotenv.Load()

	db, err := gorm.Open(mysql.Open(os.Getenv("DB_CONN")), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	db = db.Debug() // in câu SQL ra terminal để bạn quan sát

	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		items := v1.Group("/items")
		{
			items.POST("", ginitem.CreateItem(db))
		}
	}

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	r.Run(":8080")
}
```

**Giải thích `Group`:** `r.Group("/api/v1")` rồi `.Group("/items")` ghép thành tiền tố `/api/v1/items`. `items.POST("", ...)` nghĩa là `POST /api/v1/items`. Các route khác của `items` sẽ thêm vào đây ở các bài sau.

---

# IV. Kiểm tra kết quả

Chạy server:

```bash
go run main.go
```

## Trường hợp thành công

```bash
curl -i -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{"title":"Học Golang","description":"Làm xong bài 3"}'
```

Kết quả mong đợi (`id` có thể khác nếu bạn đã tạo nhiều lần):

```text
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"data":{"id":6,"title":"Học Golang","description":"Làm xong bài 3"}}
```

Terminal của server in câu SQL nhờ `db.Debug()`:

```text
INSERT INTO `todo_items` (`title`,`description`) VALUES ('Học Golang','Làm xong bài 3')
```

Kiểm tra trong MySQL:

```bash
docker exec -it go-craftman-mysql mysql -uroot -p'MyStrongPassword123' \
  -e "SELECT id, title, status FROM todo_db.todo_items ORDER BY id DESC LIMIT 1;"
```

Cột `status` tự là `Doing` nhờ giá trị mặc định (`DEFAULT 'Doing'`) khai báo trong `database.sql`.

## Trường hợp lỗi: title rỗng

```bash
curl -i -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{"title":"   "}'
```

```text
HTTP/1.1 400 Bad Request

{"error":"title cannot be empty"}
```

Dùng **Bruno**: mở thư mục `bruno/` của repo (File → Open Collection), chọn môi trường `local`, mở request `create-item` rồi bấm Send.

---

# Lỗi thường gặp

| Triệu chứng | Nguyên nhân | Cách sửa |
| --- | --- | --- |
| `404 page not found` | Gọi sai đường dẫn (ví dụ `/v1/items` thay vì `/api/v1/items`) | Kiểm tra lại `r.Group(...)` và URL |
| `404 page not found` dù đường dẫn đúng | Gọi sai method (ví dụ `GET` cho route chỉ khai báo `POST`) | Dùng đúng method |
| `import cycle not allowed` | Một tầng `import` ngược lên tầng trên | Chỉ cho phép hướng `handler → biz → storage` |
| `{"error":"..."}` mà title có đủ | Quên header `Content-Type: application/json` | Thêm header khi gửi JSON |
| `undefined: storage.NewSQLStore` | Tên package/thư mục không khớp | Kiểm tra `package storage` ở đầu file và đường dẫn `import` |

---

# Câu hỏi kiểm tra

1. Vì sao `biz` định nghĩa interface `CreateItemStorage` mà không dùng thẳng `*sqlStore`?
2. Vì sao tách `TodoItemCreation` ra khỏi `TodoItem`?
3. `TodoItemUpdate` dùng `*string` thay vì `string` để giải quyết bài toán gì?
4. Vì sao hàm `CreateItem(db *gorm.DB)` trả về một hàm?
5. Hàm `Validate()` nên đặt ở tầng nào và vì sao?

---

# Nguồn tham khảo

- Go — Interfaces (A Tour of Go): https://go.dev/tour/methods/9
- Go — Struct tags và `encoding/json`: https://pkg.go.dev/encoding/json
- Go — `context` package: https://pkg.go.dev/context
- Go blog — Go Concurrency Patterns: Context: https://go.dev/blog/context
- Gin — Model binding and validation: https://gin-gonic.com/en/docs/binding/binding-and-validation/
- Gin — Grouping routes: https://gin-gonic.com/en/docs/routing/grouping-routes/
- GORM — Create: https://gorm.io/docs/create.html
- GORM — Declaring Models (`TableName`, `column` tag): https://gorm.io/docs/models.html

**Bài trước:** [Bài 2.2. HTTP/1.1, HTTP/2 và TCP](../02-restful/02-http1VsHttp2.md)
