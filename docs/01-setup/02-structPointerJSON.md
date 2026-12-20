# Bài 1.2. Struct, con trỏ (pointer) và JSON: vì sao `updated_at` lúc `null`, lúc biến mất?

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Viết được **struct** và gắn **tag** `json:"..."`.
- Hiểu **zero value** (giá trị mặc định) và **`nil`** là gì.
- Giải thích vì sao field kiểu `time.Time` ra `"0001-01-01T00:00:00Z"` còn `*time.Time` ra `null`.
- Dùng `omitempty` để **ẩn** field khỏi JSON khi nó `nil`.

> [!NOTE]
> Đây là bài nền cho `common.SQLModel` (`created_at`, `updated_at`) mà bạn sẽ dùng ở bài 3. Bài này chạy độc lập, chỉ cần Go (không cần MySQL).

---

# I. Chuẩn bị

```bash
mkdir struct-demo && cd struct-demo
go mod init struct-demo
```

---

# II. Struct và tag `json`

**Struct** là kiểu dữ liệu gom nhiều field lại, giống "bản mẫu" của một đối tượng. **Tag** nằm trong dấu huyền (`` ` ``) cho `encoding/json` biết tên field khi chuyển sang JSON.

Tạo `main.go`:

```go
package main

import (
	"encoding/json"
	"log"
	"time"
)

type TodoItems struct {
	Id          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"` // chưa dùng con trỏ
}

func main() {
	now := time.Now().UTC()

	item := TodoItems{
		Id:          1,
		Title:       "Task 1",
		Description: "Content 1",
		Status:      "Doing",
		CreatedAt:   &now, // &now = địa chỉ của biến now (con trỏ)
		// UpdatedAt: không gán
	}

	// chuyển struct sang JSON
	jsData, err := json.Marshal(item)
	if err != nil {
		log.Fatalln(err)
	}

	log.Println(jsData)         // []byte: một dãy số
	log.Println(string(jsData)) // đổi sang chuỗi để đọc
}
```

Hình dưới là struct và hàm `main` giống đoạn code trên (ảnh chụp từ VS Code):

![Struct TodoItems với UpdatedAt là time.Time](../images/struct-updatedat-value.png)

![Hàm main không gán UpdatedAt](../images/main-updatedat-not-set.png)

Chạy:

```bash
go run main.go
```

Kết quả (giờ của bạn sẽ khác):

```text
2026/12/07 10:59:40 {"id":1,"title":"Task 1","description":"Content 1","status":"Doing","created_at":"2026-12-07T03:59:40.373041275Z","updated_at":"0001-01-01T00:00:00Z"}
```

![Kết quả JSON: updated_at là 0001-01-01T00:00:00Z](../images/json-updatedat-zero-time.png)

Ta **không gán** `UpdatedAt`, nhưng JSON vẫn có `"updated_at":"0001-01-01T00:00:00Z"`. Đây là **zero value** của `time.Time`: một mốc thời gian vô nghĩa (năm 1). Với client thì đây là **dữ liệu sai**, vì thực tế là "chưa từng cập nhật".

---

# III. Zero value và `nil`

Go **luôn gán giá trị mặc định** cho biến chưa gán (gọi là **zero value**):

| Kiểu | Zero value |
| --- | --- |
| `int` | `0` |
| `string` | `""` (chuỗi rỗng) |
| `bool` | `false` |
| `time.Time` | `0001-01-01 00:00:00 UTC` |
| **con trỏ**, slice, map, channel, interface | **`nil`** |

`nil` nghĩa là **"không có giá trị"**. Chỉ những kiểu con trỏ (và slice, map...) mới có thể là `nil`. Kiểu `time.Time` thì **không thể** `nil`, nên Go tự điền mốc năm 1.

> [!NOTE]
> Con trỏ là một **địa chỉ** trỏ tới giá trị. `*time.Time` đọc là "con trỏ tới `time.Time`". `&now` là "lấy địa chỉ của `now`". Dấu `*` ở **kiểu** thì tạo kiểu con trỏ; ta cần nó để có thể diễn tả "trống".

---

# IV. Dùng con trỏ để field có thể `null`

Đổi `UpdatedAt` thành con trỏ:

```go
type TodoItems struct {
	Id          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	CreatedAt   *time.Time `json:"created_at"` // dùng * nghĩa là cho phép NULL
	UpdatedAt   *time.Time `json:"updated_at"`
}
```

![Cả hai field thời gian dùng con trỏ](../images/struct-both-pointers.png)

Chạy lại, **không gán** `UpdatedAt`:

```text
{"id":1,"title":"Task 1","description":"Content 1","status":"Doing","created_at":"2026-12-07T04:06:09.792827864Z","updated_at":null}
```

![Kết quả JSON: updated_at là null](../images/json-updatedat-null.png)

Giờ `updated_at` là `null`, đúng nghĩa "chưa có". Đây cũng là cách **MySQL** hiểu: cột `updated_at` cho phép `NULL` thì field con trỏ `nil` sẽ được lưu thành `NULL`, và đọc `NULL` ra sẽ thành `nil`.

> [!NOTE]
> Đó là lý do `common.SQLModel` trong dự án khai báo `CreatedAt *time.Time` và `UpdatedAt *time.Time`.

---

# V. Ẩn field khỏi JSON bằng `omitempty`

Nếu không muốn JSON có `"updated_at": null` mà muốn **bỏ hẳn** field khi nó trống, thêm `omitempty` vào tag:

```go
UpdatedAt *time.Time `json:"updated_at,omitempty"` // omitempty: nil thì không xuất hiện
```

![Struct dùng omitempty cho UpdatedAt](../images/struct-omitempty.png)

![Hàm main giữ nguyên, UpdatedAt vẫn bị comment](../images/main-omitempty.png)

Kết quả khi **không gán** `UpdatedAt`:

```text
{"id":1,"title":"Task 1","description":"Content 1","status":"Doing","created_at":"2026-12-07T04:06:09Z"}
```

Khi **có gán** (`UpdatedAt: &now`) thì field vẫn xuất hiện bình thường.

So sánh ba cách khai báo (kết quả này đã chạy thật):

| Khai báo | `UpdatedAt` không gán | `UpdatedAt` có gán |
| --- | --- | --- |
| `UpdatedAt time.Time` | `"updated_at":"0001-01-01T00:00:00Z"` (sai nghĩa) | có giá trị |
| `UpdatedAt *time.Time` | `"updated_at":null` | có giá trị |
| `UpdatedAt *time.Time` + `omitempty` | **không có** key `updated_at` | có giá trị |

Chọn cách nào là tùy thiết kế API. Dự án này dùng `omitempty` cho `updated_at`, còn `created_at` luôn có nên không cần.

## `omitempty` coi giá trị nào là "trống"?

Đây là phần học sinh hay hiểu sai. `omitempty` chỉ bỏ field khi giá trị là: `false`, `0`, chuỗi rỗng `""`, con trỏ `nil`, `interface` `nil`, và mảng, slice, map **rỗng** (độ dài 0). Ta thử trực tiếp:

```go
type Demo struct {
	Title     string     `json:"title,omitempty"`
	Count     int        `json:"count,omitempty"`
	Done      bool       `json:"done,omitempty"`
	Tags      []string   `json:"tags,omitempty"`
	PtrCount  *int       `json:"ptr_count,omitempty"`
	TimePtr   *time.Time `json:"time_ptr,omitempty"`
	TimeValue time.Time  `json:"time_value,omitempty"` // time.Time là struct
	TimeZero  time.Time  `json:"time_zero,omitzero"`   // omitzero: Go 1.24 trở lên
}
```

Kết quả (đã chạy thật bằng Go 1.27):

| Trường hợp | JSON |
| --- | --- |
| `Demo{}` (mọi field là zero value) | `{"time_value":"0001-01-01T00:00:00Z"}` |
| `Demo{PtrCount: &zero}` với `zero := 0` | `{"ptr_count":0,"time_value":"0001-01-01T00:00:00Z"}` |
| `Demo{TimePtr: &now}` | `{"time_ptr":"2026-12-07T04:06:09Z","time_value":"0001-01-01T00:00:00Z"}` |
| Gán đủ giá trị thật | `{"title":"Task 1","count":2,"done":true,"tags":["go"],"time_value":"2026-12-07T04:06:09Z","time_zero":"2026-12-07T04:06:09Z"}` |

Rút ra ba điều:

1. **`string`, `int`, `bool`, slice rỗng** đều bị bỏ khi trống. Nghĩa là `"count": 0` hoặc `"done": false` **cũng biến mất**. Nếu `0` hay `false` là dữ liệu có nghĩa thì **đừng** dùng `omitempty` cho field đó.
2. **`time.Time` (không phải con trỏ) không bao giờ bị bỏ** bằng `omitempty`, vì nó là `struct` và Go không coi struct là "trống". Ở dòng 1, `time_value` vẫn xuất hiện còn `time_zero` thì biến mất. Có hai cách sửa: dùng `*time.Time` (như bài này), hoặc dùng `omitzero` (Go 1.24 trở lên) để bỏ field khi nó đúng bằng zero value.
3. **Con trỏ trỏ tới giá trị 0 thì không phải `nil`**, nên field vẫn xuất hiện (`"ptr_count":0` ở dòng 2). Con trỏ cho phép phân biệt **"không gửi"** (`nil`) với **"gửi giá trị 0 hoặc rỗng"**.

> [!TIP]
> Ý thứ ba chính là lý do struct `TodoItemUpdate` trong `module/item/model/item.go` khai báo `Title`, `Description`, `Status` là `*string`. Khi client gọi `PATCH` và chỉ gửi `{"title":"Mới"}` thì hai con trỏ còn lại là `nil` (không sửa). Nếu client chủ động gửi `{"description":""}` thì con trỏ trỏ tới chuỗi rỗng và field này vẫn được cập nhật. Với `string` thường, ta không phân biệt được hai trường hợp này.

> [!NOTE]
> `omitempty` chỉ ảnh hưởng đến lúc **xuất** JSON (`json.Marshal`, hay `c.JSON` của Gin). Nó không ảnh hưởng khi **đọc** JSON vào struct.
> Bài này dùng gói `encoding/json` hiện hành (v1). Go đang thử nghiệm bản `encoding/json/v2` với định nghĩa "trống" khác một chút; tài liệu Go khuyên dùng `omitzero` cho `bool`, số, con trỏ và `interface` để kết quả không đổi giữa hai bản.

---

# Lỗi thường gặp

| Hiện tượng | Nguyên nhân | Cách sửa |
| --- | --- | --- |
| JSON ra `0001-01-01T00:00:00Z` | Field là `time.Time`, không phải con trỏ | Đổi thành `*time.Time` |
| `cannot use now (variable of type time.Time) as *time.Time value` | Gán giá trị vào field con trỏ | Gán địa chỉ: `&now` |
| `panic: invalid memory address or nil pointer dereference` | Đọc nội dung (`*p`) của con trỏ đang `nil` | Kiểm tra `if p != nil` trước khi dùng |
| Field không xuất hiện trong JSON | Field viết **thường** (`title`) hoặc dính `omitempty` và đang trống | Tên field phải **viết hoa** chữ đầu để xuất ra ngoài |

---

# Câu hỏi kiểm tra

1. Zero value của `string`, `int`, `*time.Time` là gì?
2. Vì sao `time.Time` không thể là `nil`?
3. `&now` và `*time.Time` khác nhau thế nào?
4. Khi nào dùng `omitempty`? Nó khác `null` ở chỗ nào trong JSON?
5. Vì sao cột `updated_at` trong MySQL (cho phép `NULL`) hợp với kiểu `*time.Time` hơn `time.Time`?

---

# Nguồn tham khảo

- A Tour of Go — Pointers: https://go.dev/tour/moretypes/1
- A Tour of Go — Zero values: https://go.dev/tour/basics/12
- Package `encoding/json` (xem phần Marshal, `omitempty` và `omitzero`): https://pkg.go.dev/encoding/json#Marshal
- Go 1.24 Release Notes (thêm `omitzero`): https://go.dev/doc/go1.24
- Package `time` — `time.Time` và zero value: https://pkg.go.dev/time#Time
