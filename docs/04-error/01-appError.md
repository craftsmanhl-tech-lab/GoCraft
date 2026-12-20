# Bài 4. Chuẩn hóa lỗi với `AppError`

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Giải thích được **vì sao** phải chuẩn hóa lỗi của API.
- Hiểu cách Go xử lý lỗi: kiểu `error`, `errors.New`, bọc lỗi (wrap).
- Viết được struct `AppError` và các hàm tạo lỗi, rồi áp dụng vào `storage`, `biz`, `handler`.

**Nội dung bài trước:** API tạo và liệt kê item chạy được, nhưng lỗi nào cũng trả `400` kèm `{"error": "..."}` ([Bài 3.1](../03-crud/01-layersAndCreateItem.md), [Bài 3.2](../03-crud/02-listItemPagingFilter.md)).

---

# I. Vấn đề: lỗi đang lộn xộn

Hiện tại có 3 loại sự cố rất khác nhau nhưng client nhận về giống hệt nhau:

| Sự cố | Ai gây ra? | Status đúng nên là | Hiện tại |
| --- | --- | --- | --- |
| Client gửi `title` rỗng | Client | `400` | `400` |
| Không tìm thấy item | Client (xin id không có) | `404` | `400` |
| Database sập | **Server** | `500` | `400` |

Client không phân biệt được lỗi do mình hay do server, không có mã lỗi để xử lý bằng code, và chỗ nào cũng viết lại `gin.H{"error": ...}`.

**Mục tiêu:** mọi lỗi trả ra đều theo **một khuôn JSON duy nhất**:

```json
{
  "status_code": 500,
  "message": "something went wrong with DB",
  "log": "dial tcp 127.0.0.1:3309: connect: connection refused",
  "error_key": "DB_ERROR"
}
```

| Trường | Dành cho ai | Ý nghĩa |
| --- | --- | --- |
| `status_code` | Máy (client) | Cùng giá trị với HTTP status |
| `message` | **Người dùng** | Câu thân thiện để hiển thị |
| `error_key` | Lập trình viên client | Mã cố định, dùng để `switch` xử lý hoặc dịch ngôn ngữ |
| `log` | Lập trình viên server | Lỗi gốc, phục vụ gỡ lỗi |

---

# II. Kiến thức nền: lỗi trong Go

Go không có `try/catch`. Một hàm có thể thất bại sẽ **trả lỗi như một giá trị**:

```go
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("chia cho 0")
	}
	return a / b, nil
}

result, err := divide(10, 0)
if err != nil {
	// xử lý lỗi
}
```

`error` là một **interface** rất nhỏ:

```go
type error interface {
	Error() string
}
```

Bất kỳ struct nào có hàm `Error() string` đều là một `error`. `AppError` của ta sẽ làm đúng như vậy, nhưng mang thêm `StatusCode`, `Message`, `Key`.

## Bọc lỗi (wrap)

Lỗi đi qua nhiều tầng: `storage` gặp lỗi MySQL, đưa lên `biz`, rồi lên handler. Ta muốn **giữ lỗi gốc** để gỡ lỗi nhưng trả cho client một thông điệp và status code gọn gàng:

```mermaid
flowchart LR
    DB["MySQL<br/>connection refused"] --> S["storage<br/>bọc thành ErrDB(err)<br/>status 500"]
    S --> B["biz<br/>giữ nguyên lỗi"]
    B --> H["handler<br/>trả JSON cho client"]
```

Mỗi `AppError` giữ lỗi bên dưới trong trường `RootErr`. Hàm `RootError()` lần ngược qua các lớp bọc để lấy ra lỗi gốc.

> [!WARNING]
> Khi bọc `AppError` bằng một `AppError` khác, **lớp ngoài cùng quyết định status code**. Nếu `biz` bọc lỗi `500` của database bằng một lỗi mặc định `400` thì client sẽ nhận `400` và hiểu nhầm là mình gửi sai. Vì vậy ở bài này `biz` chỉ tạo lỗi mới khi **chính nghiệp vụ** phát hiện vấn đề, còn lỗi từ `storage` thì chuyển tiếp nguyên vẹn.

---

# III. Viết code

## Bước 1. `common/app_err.go`

```go
package common

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type AppError struct {
	StatusCode int    `json:"status_code"`
	RootErr    error  `json:"-"`
	Message    string `json:"message"`
	Log        string `json:"log"`
	Key        string `json:"error_key"`
}

// RootError: đi xuyên các lớp AppError để lấy lỗi gốc
func (e *AppError) RootError() error {
	if err, ok := e.RootErr.(*AppError); ok {
		return err.RootError()
	}

	return e.RootErr
}

// Error: nhờ có hàm này, *AppError là một "error" hợp lệ của Go
func (e *AppError) Error() string {
	return e.RootError().Error()
}

func NewFullErrorResponse(statusCode int, root error, msg, log, key string) *AppError {
	return &AppError{
		StatusCode: statusCode,
		RootErr:    root,
		Message:    msg,
		Log:        log,
		Key:        key,
	}
}

// Lỗi mặc định là 400 (do client)
func NewErrorResponse(root error, msg, log, key string) *AppError {
	return NewFullErrorResponse(http.StatusBadRequest, root, msg, log, key)
}

func NewCustomError(root error, msg string, key string) *AppError {
	if root != nil {
		return NewErrorResponse(root, msg, root.Error(), key)
	}

	return NewErrorResponse(errors.New(msg), msg, msg, key)
}

// ---- Các lỗi dựng sẵn ----

func ErrDB(err error) *AppError {
	return NewFullErrorResponse(
		http.StatusInternalServerError,
		err,
		"something went wrong with DB",
		err.Error(),
		"DB_ERROR",
	)
}

func ErrInvalidRequest(err error) *AppError {
	return NewErrorResponse(err, "invalid request", err.Error(), "ErrInvalidRequest")
}

func ErrInternal(err error) *AppError {
	return NewFullErrorResponse(
		http.StatusInternalServerError,
		err,
		"something went wrong in the server",
		err.Error(),
		"ErrInternal",
	)
}

func ErrCannotCreateEntity(entity string, err error) *AppError {
	return NewCustomError(
		err,
		fmt.Sprintf("Cannot Create %s", strings.ToLower(entity)),
		fmt.Sprintf("ErrCannotCreate%s", entity),
	)
}

func ErrEntityNotFound(entity string, err error) *AppError {
	return NewFullErrorResponse(
		http.StatusNotFound,
		err,
		fmt.Sprintf("%s not found", strings.ToLower(entity)),
		err.Error(),
		fmt.Sprintf("Err%sNotFound", entity),
	)
}

var RecordNotFound = errors.New("record not found")
```

> [!NOTE]
> File `common/app_err.go` trong repo còn nhiều hàm tạo lỗi khác (`ErrCannotListEntity`, `ErrCannonGetEntity`, `ErrCannotDeleteEntity`, `ErrNoPermission`, `NewUnauthorized`...). Chúng đều theo cùng một khuôn nên bạn tự thêm khi cần. Nhớ lưu ý cảnh báo ở phần II: các hàm dựng bằng `NewCustomError` mặc định là status `400`.

**Giải thích:**

- Tag `json:"-"` ở `RootErr`: **không bao giờ** đưa trường này ra JSON, vì lỗi gốc có thể chứa chi tiết nội bộ.
- Ba hàm `New...ErrorResponse` là "nhà máy": hàm dựng sẵn (`ErrDB`, `ErrInternal`...) chỉ gọi lại chúng với giá trị cố định. Muốn thêm một loại lỗi mới thì thêm một hàm 5 dòng.
- Kiểu `*AppError` (con trỏ) có hàm `Error()` nên trả được ở mọi chỗ yêu cầu kiểu `error`.
- `fmt.Sprintf("Cannot Create %s", ...)`: ghép chuỗi theo mẫu, `%s` được thay bằng giá trị truyền vào.

> [!WARNING]
> Trường `log` hiện **được gửi cho client** và có thể chứa chi tiết nhạy cảm (câu SQL, địa chỉ máy chủ database). Khi triển khai thật, hãy ghi `log` vào file log của server và **không** đưa trường này vào JSON trả về.

## Bước 2. Áp dụng ở tầng `storage`

Tầng này gặp lỗi database nên bọc bằng `ErrDB`. Sửa `module/item/storage/insert.go`:

```go
package storage

import (
	"context"

	"go-craftman/common"
	"go-craftman/module/item/model"
)

func (s *sqlStore) CreateItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := s.db.WithContext(ctx).Create(data).Error; err != nil {
		return common.ErrDB(err)
	}

	return nil
}
```

Tương tự, trong `storage/list.go` đổi hai chỗ `return nil, err` thành `return nil, common.ErrDB(err)`.

Với API lấy chi tiết (bài tập ở bài 3.2), `storage/get.go` phân biệt hai tình huống:

```go
if err := s.db.Where(cond).First(&data).Error; err != nil {
	if err == gorm.ErrRecordNotFound {
		return nil, common.RecordNotFound
	}

	return nil, common.ErrDB(err)
}
```

`RecordNotFound` là lỗi do **ta định nghĩa**, để tầng trên nhận ra "không tìm thấy" mà không cần biết GORM.

## Bước 3. Áp dụng ở tầng `biz`

Sửa `module/item/biz/create_new_item.go`:

```go
func (biz *createItemBiz) CreateNewItem(ctx context.Context, data *model.TodoItemCreation) error {
	if err := data.Validate(); err != nil {
		return common.ErrInvalidRequest(err)
	}

	// storage đã trả *AppError đúng status (500), chuyển tiếp nguyên vẹn
	return biz.store.CreateItem(ctx, data)
}
```

(Nhớ thêm `"go-craftman/common"` vào phần `import`.)

Với API chi tiết, `biz` là nơi dịch `RecordNotFound` thành `404`:

```go
data, err := biz.store.GetItem(ctx, map[string]interface{}{"id": id})
if err != nil {
	if err == common.RecordNotFound {
		return nil, common.ErrEntityNotFound(model.EntityName, err)
	}

	return nil, err
}
```

> [!NOTE]
> Source trong repo bọc mọi lỗi từ `storage` bằng `ErrCannotCreateEntity` hoặc `ErrCannonGetEntity`. Cách đó cho thông điệp dễ đọc hơn nhưng, đúng như cảnh báo ở trên, làm status `500` của database biến thành `400`. Đây là điểm bạn có thể cải thiện trong repo như một bài tập.

## Bước 4. Áp dụng ở tầng `handler`

Handler nhận `error` từ `biz`. Nếu là `*AppError` thì dùng đúng `StatusCode` của nó:

```go
if err := business.CreateNewItem(c.Request.Context(), &itemData); err != nil {
	if appErr, ok := err.(*common.AppError); ok {
		c.JSON(appErr.StatusCode, appErr)
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	return
}
```

`err.(*common.AppError)` gọi là **type assertion**: hỏi "biến `err` này có đang chứa `*AppError` không?". `ok` là `true` nếu đúng.

> [!NOTE]
> Đoạn `if appErr, ok := ...` này sẽ phải lặp lại ở **mọi handler**. Đó chính là lý do bài sau ta dùng **middleware**: handler chỉ cần `panic(err)`, còn việc đổi lỗi thành JSON làm ở một chỗ duy nhất.

---

# IV. Kiểm tra kết quả

Gửi `title` rỗng:

```bash
curl -i -X POST http://localhost:8080/api/v1/items \
  -H "Content-Type: application/json" \
  -d '{"title":"   "}'
```

```text
HTTP/1.1 400 Bad Request

{"status_code":400,"message":"invalid request","log":"title cannot be empty","error_key":"ErrInvalidRequest"}
```

Tắt MySQL (`docker stop go-craftman-mysql`) rồi tạo một item hợp lệ. Mong đợi: HTTP `500`, `"message": "something went wrong with DB"`, `"error_key": "DB_ERROR"`, và lỗi gốc của MySQL driver nằm ở trường `log` (nội dung chính xác phụ thuộc phiên bản driver). Bật lại bằng `docker start go-craftman-mysql`.

---

# Lỗi thường gặp

| Triệu chứng | Nguyên nhân | Cách sửa |
| --- | --- | --- |
| `undefined: common.ErrDB` | Chưa tạo hàm trong `app_err.go` hoặc sai chính tả | Kiểm tra tên hàm |
| `nil pointer dereference` ở `Error()` | Tạo `AppError` mà `RootErr` là `nil` rồi gọi `.Error()` | Luôn truyền lỗi gốc, dùng `NewCustomError` (nó tự tạo lỗi gốc khi `root == nil`) |
| JSON trả về thiếu `status_code` | Trả `err.Error()` (chuỗi) thay vì trả cả `*AppError` | `c.JSON(appErr.StatusCode, appErr)` |

---

# Câu hỏi kiểm tra

1. `error` trong Go là gì? Một struct cần có gì để trở thành `error`?
2. Vì sao `RootErr` có tag `json:"-"`?
3. Vì sao lỗi "không tìm thấy item" nên là `404` còn lỗi "database sập" là `500`?
4. Tầng nào chịu trách nhiệm đổi `gorm.ErrRecordNotFound` thành `RecordNotFound`? Vì sao tầng `biz` không nên `import "gorm.io/gorm"`?
5. Vì sao trường `log` không nên trả về cho client ở môi trường thật?

---

# Nguồn tham khảo

- Go blog — Error handling and Go: https://go.dev/blog/error-handling-and-go
- Go blog — Working with Errors in Go 1.13 (wrap, `errors.Is`, `errors.As`): https://go.dev/blog/go1.13-errors
- Go — package `errors`: https://pkg.go.dev/errors
- Effective Go — Errors: https://go.dev/doc/effective_go#errors
- Go Tour — Type assertions: https://go.dev/tour/methods/15
- MDN — HTTP response status codes: https://developer.mozilla.org/en-US/docs/Web/HTTP/Status
- OWASP — Error Handling Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Error_Handling_Cheat_Sheet.html

**Bài trước:** [Bài 3.2](../03-crud/02-listItemPagingFilter.md)
