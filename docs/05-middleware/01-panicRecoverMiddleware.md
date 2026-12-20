# Bài 5. `defer`, `panic`, `recover` và Gin middleware

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Hiểu và dùng được `defer`, `panic`, `recover` của Go.
- Hiểu **middleware** là gì và cách `c.Next()` hoạt động.
- Viết được middleware `Recover()` để **mọi lỗi crash** trong handler đều biến thành một response JSON `500` gọn gàng, server không sập.
- Biết cái bẫy của `panic` trong **goroutine**.

**Nội dung bài trước:** đã có `AppError` ([Bài 4](../04-error/01-appError.md)), nhưng mỗi handler phải tự lặp lại đoạn đổi lỗi thành JSON, và nếu code bị crash (ví dụ truy cập ngoài mảng) thì client không nhận được JSON chuẩn.

---

# I. Vấn đề: crash

Thử viết một handler có lỗi lập trình:

```go
var a []int
log.Println(a[0]) // mảng rỗng mà đòi lấy phần tử số 0
```

Lúc chạy Go dừng chương trình bằng một **panic**:

```text
panic: runtime error: index out of range [0] with length 0
```

**Ý tưởng:** xem crash như **một lỗi bình thường**, bắt nó lại, trả cho client `500` theo khuôn `AppError` và để server tiếp tục phục vụ request khác.

Nhưng Go không có `try/catch`. Thay vào đó Go có 3 công cụ: `defer`, `panic`, `recover`.

---

# II. Ba công cụ: `defer`, `panic`, `recover`

## 1. `defer`: "chạy sau khi hàm kết thúc"

Câu lệnh sau từ khóa `defer` **không chạy ngay** mà được hoãn đến lúc hàm sắp thoát (dù thoát bình thường hay do panic). Nhiều `defer` chạy theo thứ tự **vào sau, ra trước** (như chồng đĩa: đĩa đặt sau cùng được lấy ra trước).

```go
package main

import "fmt"

func main() {
	for i := 1; i <= 3; i++ {
		defer fmt.Println("defer số", i)
	}
	fmt.Println("hết main")
}
```

Kết quả:

```text
hết main
defer số 3
defer số 2
defer số 1
```

Công dụng điển hình: dọn dẹp (đóng file, đóng kết nối, mở khóa), viết ngay cạnh chỗ "mở" nên không bao giờ quên.

## 2. `panic`: "dừng khẩn cấp"

`panic` làm hàm hiện tại **dừng ngay**, chạy nốt các `defer` của hàm đó, rồi **lan ngược lên hàm đã gọi nó**, cứ thế cho tới `main` và chương trình chết. Có thể do ta gọi `panic("...")` hoặc do Go tự gây ra (truy cập ngoài mảng, truy cập con trỏ `nil`...).

## 3. `recover`: "bắt panic lại"

`recover()` chặn panic đang lan và trả về giá trị truyền vào `panic`. Nó **chỉ có tác dụng bên trong hàm được `defer`**.

Chạy thử chương trình sau (luồng gọi `main → f1 → f2 → f3`, panic ở `f3`):

```go
package main

import "fmt"

func main() {
	fmt.Println("main: bắt đầu")
	f1()
	fmt.Println("main: kết thúc")
}

func f1() {
	defer fmt.Println("f1: defer chạy")
	f2()
	fmt.Println("f1: chạy tiếp bình thường")
}

func f2() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("f2: recover được:", r)
		}
	}()
	f3()
	fmt.Println("f2: dòng này KHÔNG chạy")
}

func f3() {
	defer fmt.Println("f3: defer chạy")
	panic("lỗi từ f3")
}
```

Kết quả:

```text
main: bắt đầu
f3: defer chạy
f2: recover được: lỗi từ f3
f1: chạy tiếp bình thường
f1: defer chạy
main: kết thúc
```

Đọc kết quả theo từng bước:

```mermaid
flowchart TD
    A["main gọi f1"] --> B["f1 gọi f2"]
    B --> C["f2 gọi f3"]
    C --> D["f3: panic!"]
    D --> E["f3: chạy defer của f3"]
    E --> F["f2: defer có recover() bắt được panic"]
    F --> G["f2 thoát bình thường, trả quyền cho f1"]
    G --> H["f1 chạy tiếp, rồi chạy defer của f1"]
```

Điều cần nhớ:

- Dòng `f2: dòng này KHÔNG chạy` không in ra: panic cắt ngang `f2` ngay tại `f3()`.
- Sau khi `f2` `recover`, chương trình **chạy tiếp từ chỗ gọi `f2`** (trong `f1`), không sập.
- Nếu không hàm nào `recover`, panic lan tới `main` và chương trình chết.

---

# III. Middleware là gì?

**Middleware** là một hàm chạy **chen giữa** request và handler. Request đi xuống qua từng middleware tới handler, rồi response đi **ngược lên** qua chính các middleware đó.

![Mô hình middleware: request đi xuống qua từng lớp, response đi ngược lên](../images/middleware.png)

Mỗi middleware có thể:

- Chạy code **trước** handler (ghi log, kiểm tra đăng nhập, đọc header...).
- Gọi **`c.Next()`** để chuyển tiếp xuống lớp bên trong.
- Chạy code **sau** handler (đo thời gian, đóng gói response...).
- **Chặn** request không cho đi tiếp (`c.Abort...`).

Ví dụ middleware đo thời gian, để thấy `c.Next()` làm gì (chỉ để học, không bắt buộc đưa vào dự án):

```go
func Timing() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // chạy các middleware phía trong và handler

		// Dòng dưới chỉ chạy SAU khi handler đã xong
		log.Printf("%s %s mất %v", c.Request.Method, c.Request.URL.Path, time.Since(start))
	}
}
```

Gắn middleware: `r.Use(Timing())` áp dụng cho **toàn bộ** route đăng ký sau nó (middleware toàn cục).

> [!NOTE]
> `gin.Default()` đã tự gắn sẵn 2 middleware: `Logger` (ghi log request) và `Recovery` (bắt panic, trả `500` rỗng và in stack trace). Ta viết `Recover` riêng để thay phản hồi rỗng đó bằng JSON `AppError` theo khuôn của dự án.

---

# IV. Viết middleware `Recover`

## Bước 1. Tạo `middleware/recover.go`

```bash
mkdir -p middleware
touch middleware/recover.go
```

```go
package middleware

import (
	"go-craftman/common"

	"github.com/gin-gonic/gin"
)

func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.Header("Content-Type", "application/json")

				// Trường hợp 1: handler chủ động panic(*AppError)
				if appErr, ok := err.(*common.AppError); ok {
					c.AbortWithStatusJSON(appErr.StatusCode, appErr)
					return
				}

				// Trường hợp 2: crash bất ngờ (index out of range, nil pointer...)
				appErr := common.ErrInternal(err.(error))
				c.AbortWithStatusJSON(appErr.StatusCode, appErr)
				return
			}
		}()

		c.Next()
	}
}
```

**Giải thích từng phần:**

| Đoạn code | Ý nghĩa |
| --- | --- |
| `return func(c *gin.Context) {...}` | Middleware của Gin là một hàm nhận `*gin.Context`; hàm ngoài `Recover()` chỉ để trả hàm đó về cho `r.Use(...)` |
| `defer func() {...}()` | Đăng ký một hàm sẽ chạy khi middleware thoát, kể cả khi bên trong có panic |
| `recover()` | Bắt panic đang lan lên. Trả `nil` nếu không có panic |
| `c.Next()` | Chạy handler (và các middleware phía trong). **Panic xảy ra ở đây** |
| `err.(*common.AppError)` | Kiểm tra panic này có phải `AppError` do ta chủ động ném không |
| `c.AbortWithStatusJSON(code, obj)` | Dừng chuỗi xử lý và trả JSON với status code |
| `common.ErrInternal(...)` | Đóng gói lỗi bất ngờ thành `AppError` status `500` |

## Bước 2. Gắn middleware vào `main.go`

```go
import (
	// ...
	"go-craftman/middleware"
)

func main() {
	// ...
	r := gin.Default()
	r.Use(middleware.Recover()) // áp dụng cho TẤT CẢ route phía dưới

	v1 := r.Group("/api/v1")
	// ...
}
```

`r.Use(...)` phải đặt **trước** các `r.Group(...)`/`r.GET(...)` mà bạn muốn nó bảo vệ.

---

# V. Kiểm tra kết quả

## Thử 1: crash bất ngờ trả `500`

Tạm thời thêm hai dòng gây crash vào đầu handler `GetItem` (file `module/item/transport/ginitem/get_item_by_id_handler.go`):

```go
func GetItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var a []int
		log.Println(a[0]) // cố tình gây crash
		// ... phần code cũ
```

(Thêm `"log"` vào phần `import`.) Chạy server rồi gọi:

```bash
curl -i http://localhost:8080/api/v1/items/11
```

Kết quả mong đợi:

```text
HTTP/1.1 500 Internal Server Error
Content-Type: application/json

{"status_code":500,"message":"something went wrong in the server","log":"runtime error: index out of range [0] with length 0","error_key":"ErrInternal"}
```

Ảnh chụp kết quả khi gọi bằng công cụ test API:

![Response 500 với JSON AppError khi handler bị crash](../images/panic_error.png)

Server **vẫn sống**, gọi tiếp `curl http://localhost:8080/ping` vẫn nhận `pong`. Thử xong thì **xóa hai dòng crash**.

## Thử 2: handler chủ động `panic(AppError)`

Đây là cách làm cho handler gọn hơn: không cần đoạn `if appErr, ok := ...` lặp lại ở bài 4, chỉ cần `panic`. Trong `GetItem`, sửa đoạn đọc `id`:

```go
id, err := strconv.Atoi(c.Param("id"))
if err != nil {
	panic(common.ErrInvalidRequest(err))
}
```

```bash
curl -i http://localhost:8080/api/v1/items/abc
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json

{"status_code":400,"message":"invalid request","log":"strconv.Atoi: parsing \"abc\": invalid syntax","error_key":"ErrInvalidRequest"}
```

Lần này `status_code` là `400` vì ta đã chủ động ném một `AppError` mang status `400`, còn middleware chỉ việc đọc `StatusCode` rồi trả ra. **Status code được quyết định ở nơi sinh ra lỗi, việc đóng gói JSON làm ở một chỗ duy nhất.**

```mermaid
sequenceDiagram
    participant C as Client
    participant R as Recover middleware
    participant H as Handler
    C->>R: GET /api/v1/items/abc
    R->>H: c.Next()
    H-->>R: panic(AppError 400)
    R->>R: defer + recover() bắt được
    R-->>C: 400 + JSON AppError
```

---

# VI. Những cái bẫy cần nhớ

## 1. `panic` trong goroutine **không** được middleware bắt

Middleware chỉ bắt được panic xảy ra **trong cùng goroutine** với handler. Nếu handler tạo ra một goroutine mới bằng `go func() {...}()` và panic xảy ra trong đó thì `recover` của middleware **không với tới**, và **cả chương trình sập**.

```go
go func() {
	var a []int
	log.Println(a[0]) // panic ở goroutine khác: Recover() không cứu được, server chết
}()
```

Muốn an toàn, mỗi goroutine tự `defer recover()` ở **bên trong** nó. Repo có sẵn hàm hỗ trợ trong `common/const.go`:

```go
func Recovery() {
	if r := recover(); r != nil {
		fmt.Println("Recovered:", r)
	}
}
```

```go
go func() {
	defer common.Recovery() // dòng bảo hiểm đầu tiên của mọi goroutine
	// ... code có thể panic
}()
```

> [!NOTE]
> `defer common.Recovery()` hoạt động vì `recover` được gọi **trực tiếp** trong hàm được `defer`. Chỉ in log, không có response cho client, vì lúc đó request có thể đã kết thúc.

## 2. `err.(error)` có thể tự panic

Dòng `common.ErrInternal(err.(error))` giả định giá trị panic luôn là `error`. Lỗi của runtime (index out of range, nil pointer) đúng là `error`, nhưng nếu ai đó viết `panic("chuỗi")` thì `err.(error)` lại gây **panic thứ hai bên trong `defer`**. Cách an toàn hơn:

```go
appErr := common.ErrInternal(fmt.Errorf("%v", err))
```

(Thêm `"fmt"` vào `import`.) `fmt.Errorf("%v", ...)` biến **mọi** giá trị thành `error`.

## 3. Ném lại panic (`panic(err)`) để làm gì?

Bạn có thể thấy một số bản code gọi lại `panic(err)` sau khi đã trả JSON. Khi đó panic **tiếp tục lan lên** middleware `Recovery` mặc định của `gin.Default()`, nó in stack trace ra terminal giúp bạn gỡ lỗi. Nhưng nếu server tạo bằng `gin.New()` (không có middleware mặc định) thì panic được ném lại này **không ai bắt** và request bị hỏng. Quy tắc: chỉ ném lại khi chắc chắn có lớp bên ngoài bắt.

## 4. Không dùng panic cho lỗi nghiệp vụ thường gặp

`panic` dành cho tình huống **bất thường**. Lỗi nghiệp vụ quen thuộc (không tìm thấy, dữ liệu sai) thông thường vẫn nên `return err`. Bài này dùng `panic(AppError)` ở handler như một **kỹ thuật tập trung hóa việc trả lỗi**, nhưng mỗi dự án có thể chọn cách khác, miễn là nhất quán.

---

# Câu hỏi kiểm tra

1. Ba `defer` được đăng ký theo thứ tự A, B, C thì chạy theo thứ tự nào?
2. Vì sao `recover()` phải được gọi bên trong hàm `defer`?
3. Trong `Recover()`, panic xảy ra ở dòng nào của code middleware? Vì sao `defer` được đặt **trước** `c.Next()` mà không phải sau?
4. Vì sao `recover` của middleware không cứu được panic trong `go func() {...}()`? Cách xử lý?
5. Khác nhau giữa `c.JSON(...)` và `c.AbortWithStatusJSON(...)` là gì?

---

# Nguồn tham khảo

- Go blog — Defer, Panic, and Recover: https://go.dev/blog/defer-panic-and-recover
- Go Tour — Defer: https://go.dev/tour/flowcontrol/12
- Go Tour — Stacking defers: https://go.dev/tour/flowcontrol/13
- Effective Go — Recover: https://go.dev/doc/effective_go#recover
- Go spec — Handling panics: https://go.dev/ref/spec#Handling_panics
- Gin — Using middleware: https://gin-gonic.com/en/docs/middleware/using-middleware/
- Gin — Custom Middleware: https://gin-gonic.com/en/docs/middleware/custom-middleware/
- Gin — Custom Recovery behavior: https://gin-gonic.com/en/docs/middleware/custom-recovery/
- Gin — package docs (`Context.Next`, `Context.AbortWithStatusJSON`): https://pkg.go.dev/github.com/gin-gonic/gin

**Bài trước:** [Bài 4. Chuẩn hóa lỗi với AppError](../04-error/01-appError.md) | **Quay về:** [Mục lục](../README.md)
