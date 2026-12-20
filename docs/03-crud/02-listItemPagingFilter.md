# Bài 3.2. API danh sách: phân trang và lọc (`GET /api/v1/items`)

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Hiểu **phân trang** (paging) và công thức tính `OFFSET`.
- Đọc được **query string** (`?page=1&limit=3&status=Doing`) vào struct Go.
- Viết xong API danh sách có phân trang, có lọc theo `status`, và không trả về item đã xóa.
- Tự làm 3 API còn lại (chi tiết, sửa, xóa) bằng cách lặp lại khuôn mẫu.

**Nội dung bài trước:** đã có khung 4 tầng và API `POST /api/v1/items` ([Bài 3.1](./01-layersAndCreateItem.md)).

---

# I. Vì sao phải phân trang?

Bảng có 100.000 dòng mà API trả về hết một lần thì chậm, tốn RAM, tốn băng thông. Phân trang là chia dữ liệu thành từng "trang" nhỏ, client xin trang nào thì server trả trang đó.

Hai tham số điều khiển:

| Tham số | Ý nghĩa | Ví dụ |
| --- | --- | --- |
| `page` | Số thứ tự trang, bắt đầu từ 1 | `page=2` |
| `limit` | Số dòng mỗi trang | `limit=3` |

Công thức bỏ qua bao nhiêu dòng đầu (`OFFSET`):

```text
offset = (page - 1) * limit
```

Ví dụ `limit = 3`, bảng có 8 dòng sắp theo `id` giảm dần:

```text
id:     8  7  6 | 5  4  3 | 2  1
        trang 1   trang 2   trang 3
page=1 -> offset 0 -> lấy 3 dòng: 8,7,6
page=2 -> offset 3 -> lấy 3 dòng: 5,4,3
page=3 -> offset 6 -> lấy 3 dòng: 2,1
```

Ngoài danh sách, client còn cần biết **tổng số dòng** (`total`) để vẽ nút chuyển trang.

---

# II. Viết code

Các file mới của bài:

```text
common/paging.go
module/item/model/filter.go
module/item/storage/list.go
module/item/biz/list_item.go
module/item/transport/ginitem/list_item_handler.go
```

## Bước 1. `common/paging.go`

```go
package common

type Paging struct {
	Page  int   `json:"page" form:"page"`
	Limit int   `json:"limit" form:"limit"`
	Total int64 `json:"total" form:"-"`
}

// Process: chuẩn hóa giá trị client gửi lên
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
```

**Giải thích:**

- Tag `form:"page"` nói với Gin: lấy giá trị từ **query string** `?page=...` đổ vào trường `Page`. (`json` tag dành cho body JSON, `form` tag dành cho query string và form.)
- `form:"-"` nghĩa là **bỏ qua**: `Total` do server tính, client không được phép gửi.
- **Không bao giờ tin dữ liệu client gửi lên.** Client có thể gửi `page=-5` hay `limit=1000000`. Hàm `Process()` kẹp giá trị về khoảng hợp lý: `page >= 1` và `1 <= limit <= 100`. Client không gửi thì `page` và `limit` bằng `0` và cũng được đưa về mức tối thiểu.

## Bước 2. `module/item/model/filter.go`

```go
package model

type Filter struct {
	Status string `json:"status,omitempty" form:"status"`
}
```

Filter là điều kiện lọc client gửi lên: `?status=Doing`. Sau này thêm điều kiện lọc mới thì thêm trường vào struct này.

## Bước 3. `module/item/storage/list.go`

```go
package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

func (s *sqlStore) ListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
	moreKeys ...string,
) ([]model.TodoItem, error) {
	var result []model.TodoItem

	// Luôn loại bỏ item đã xóa mềm
	db := s.db.WithContext(ctx).Where("status <> ?", "Deleted")

	// Lọc thêm theo status nếu client có gửi
	if f := filter; f != nil {
		if v := f.Status; v != "" {
			db = db.Where("status = ?", v)
		}
	}

	// Đếm tổng số dòng thỏa điều kiện (để tính tổng số trang)
	if err := db.Select("id").Table(model.TodoItem{}.TableName()).Count(&paging.Total).Error; err != nil {
		return nil, err
	}

	// Lấy đúng 1 trang
	if err := db.Select("*").Order("id desc").
		Offset((paging.Page - 1) * paging.Limit).
		Limit(paging.Limit).
		Find(&result).Error; err != nil {
		return nil, err
	}

	return result, nil
}
```

**Giải thích:**

- `Where("status <> ?", "Deleted")`: dấu `?` là chỗ đặt giá trị, GORM tự thay vào **an toàn**. Không bao giờ nối chuỗi tự do vào SQL vì sẽ bị tấn công **SQL Injection**.
- `db` được **nối tiếp** điều kiện (`db = db.Where(...)`): đây là kỹ thuật dựng câu truy vấn từng mảnh.
- Gọi `Count` **trước** để đếm tổng, rồi gọi `Find` với `Offset/Limit` để lấy dữ liệu.
- `Count(&paging.Total)`: ghi tổng số dòng thẳng vào biến của `paging`, vì `paging` là con trỏ nên handler đọc được.
- `moreKeys ...string`: tham số "biến thiên" (nhận 0 hoặc nhiều chuỗi), dự phòng cho việc thêm tùy chọn sau này, bài này chưa dùng.

## Bước 4. `module/item/biz/list_item.go`

```go
package biz

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

type ListItemStorage interface {
	ListItem(
		ctx context.Context,
		filter *model.Filter,
		paging *common.Paging,
		moreKeys ...string,
	) ([]model.TodoItem, error)
}

type listItemBiz struct {
	store ListItemStorage
}

func NewListItemBiz(store ListItemStorage) *listItemBiz {
	return &listItemBiz{store: store}
}

func (biz *listItemBiz) ListItem(
	ctx context.Context,
	filter *model.Filter,
	paging *common.Paging,
) ([]model.TodoItem, error) {
	data, err := biz.store.ListItem(ctx, filter, paging)
	if err != nil {
		return nil, err
	}

	return data, nil
}
```

Tầng `biz` ở đây mỏng vì API danh sách chưa có luật nghiệp vụ nào. Ta vẫn giữ nó để mọi API đều theo **cùng một khuôn**. Sau này thêm luật (ví dụ chỉ cho xem item của chính mình) thì chỉ sửa ở đây.

## Bước 5. `module/item/transport/ginitem/list_item_handler.go`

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

func ListItem(db *gorm.DB) func(*gin.Context) {
	return func(c *gin.Context) {
		// Gộp Paging và Filter vào một struct để đọc query string một lần
		var queryString struct {
			common.Paging
			model.Filter
		}

		if err := c.ShouldBind(&queryString); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		queryString.Paging.Process()

		store := storage.NewSQLStore(db)
		business := biz.NewListItemBiz(store)

		result, err := business.ListItem(c.Request.Context(), &queryString.Filter, &queryString.Paging)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, common.NewSuccessResponse(result, queryString.Paging, queryString.Filter))
	}
}
```

**Giải thích:**

- `var queryString struct { common.Paging; model.Filter }`: **struct vô danh** chứa hai struct nhúng. Gin đọc `?page=1&limit=3&status=Doing` và điền vào cả hai cùng lúc.
- Thứ tự quan trọng: **bind trước, `Process()` sau**, để chuẩn hóa giá trị client gửi.
- Response trả cả `result`, `paging` (có `total`) và `filter`, nên client biết "đang xem trang mấy, lọc theo gì".

## Bước 6. Thêm route trong `main.go`

Trong khối `items := v1.Group("/items")` thêm một dòng:

```go
items := v1.Group("/items")
{
	items.POST("", ginitem.CreateItem(db))
	items.GET("", ginitem.ListItem(db)) // <- thêm dòng này
}
```

---

# III. Kiểm tra kết quả

Chạy lại server (`Ctrl + C` rồi `go run main.go`).

```bash
curl -s "http://localhost:8080/api/v1/items?page=1&limit=3"
```

Kết quả có dạng (rút gọn, các giá trị phụ thuộc dữ liệu của bạn):

```json
{
  "data": [
    { "id": 5, "title": "...", "status": "Done", "created_at": "..." },
    { "id": 4, "title": "...", "status": "Doing", "created_at": "..." },
    { "id": 3, "title": "...", "status": "Doing", "created_at": "..." }
  ],
  "paging": { "page": 1, "limit": 3, "total": 4 },
  "filter": {}
}
```

Nếu bạn dùng dữ liệu mẫu của bài 1 (5 dòng, trong đó 1 dòng `Deleted`) và chưa tạo thêm item thì `total` là `4`. Item đã xóa mềm không bao giờ xuất hiện.

Thử các biến thể và đối chiếu với kết quả:

| Request | Mong đợi |
| --- | --- |
| `?page=2&limit=3` | Trang 2, các item còn lại |
| `?status=Done` | Chỉ item có `status = Done`, `total` đổi theo |
| `?status=Deleted` | Mảng rỗng (đã bị lọc bỏ) |
| `?page=-5&limit=99999` | Vẫn chạy, được kẹp về `page=1`, `limit=100` |
| `?page=abc` | `400` với `{"error": "..."}` vì không đổi được `abc` sang số |

Terminal của server in câu SQL (dạng gần đúng, dấu nháy có thể khác đôi chút), đối chiếu với công thức offset:

```text
SELECT count(id) FROM `todo_items` WHERE status <> 'Deleted'
SELECT * FROM `todo_items` WHERE status <> 'Deleted' ORDER BY id desc LIMIT 3
SELECT * FROM `todo_items` WHERE status <> 'Deleted' ORDER BY id desc LIMIT 3 OFFSET 3   -- khi page=2
```

---

# IV. Bài tập: 3 API còn lại

Bạn đã có đủ kiến thức. Hãy tự làm theo đúng khuôn: **model → storage → biz → handler → route**.

| API | Route | Gợi ý |
| --- | --- | --- |
| Chi tiết item | `GET /api/v1/items/:id` | Lấy id bằng `c.Param("id")`, đổi sang số bằng `strconv.Atoi`. Storage dùng `Where(cond).First(&data)` |
| Sửa item | `PATCH /api/v1/items/:id` | Bind vào `model.TodoItemUpdate`, storage dùng `Where("id = ?", id).Updates(data)` |
| Xóa item | `DELETE /api/v1/items/:id` | **Xóa mềm:** đổi `status` thành `Deleted` bằng `Updates(map[string]interface{}{"status": "Deleted"})`, không dùng `Delete` |

Quy tắc dùng chung:

- Mỗi API có **interface riêng** trong `biz` (ví dụ `GetItemStorage`, `UpdateItemStore`, `DeleteItemStore`): chỉ khai báo đúng hàm nó cần.
- `id` không phải số thì trả `400`.
- `PATCH` và `DELETE` thành công trả `common.SimpleSuccessResponse(true)`.

Làm xong, so sánh với đáp án trong repo:

```text
module/item/storage/get.go, update.go, delete.go
module/item/biz/get_item_by_id.go, update_item_by_id.go, delete_item_by_id.go
module/item/transport/ginitem/get_item_by_id_handler.go, update_item_by_id_handler.go, delete_item_by_id_handler.go
```

> [!TIP]
> Nếu `GET /items/:id` gọi một id không tồn tại, GORM trả lỗi `gorm.ErrRecordNotFound`. Hãy xử lý riêng lỗi này (bài 4 nói cách làm).

---

# Câu hỏi kiểm tra

1. Với `limit=5`, `page=4` thì `OFFSET` bằng bao nhiêu?
2. Vì sao cần hàm `Process()` mà không tin thẳng `page` và `limit` client gửi?
3. Vì sao phải gọi `Count` trước `Find` và vì sao `Total` không có `form:"-"` thì nguy hiểm?
4. Vì sao không viết `Where("status = " + status)`?
5. Xóa mềm khác xóa cứng ở điểm nào? Vì sao API danh sách phải thêm `status <> 'Deleted'`?

---

# Nguồn tham khảo

- Gin — Only bind query string: https://gin-gonic.com/en/docs/binding/only-bind-query-string/
- Gin — Model binding and validation: https://gin-gonic.com/en/docs/binding/binding-and-validation/
- GORM — Query (`Where`, `Order`, `Limit & Offset`): https://gorm.io/docs/query.html
- GORM — Advanced Query (`Count`): https://gorm.io/docs/advanced_query.html
- GORM — Update: https://gorm.io/docs/update.html
- GORM — Security (chống SQL Injection): https://gorm.io/docs/security.html
- OWASP — SQL Injection: https://owasp.org/www-community/attacks/SQL_Injection
- MySQL — `LIMIT` và `OFFSET`: https://dev.mysql.com/doc/refman/8.0/en/select.html

**Bài trước:** [Bài 3.1](./01-layersAndCreateItem.md)
