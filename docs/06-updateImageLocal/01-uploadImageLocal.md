# Bài 6. Upload ảnh lên server (lưu local)

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Hiểu **upload file** khác gì gửi JSON (`multipart/form-data`).
- Viết được API `PUT /api/v1/upload` nhận 1 file ảnh, lưu vào thư mục `static/` và trả về URL của ảnh.
- Cho Gin **phục vụ file tĩnh** để mở ảnh bằng trình duyệt.
- Viết kiểu `Image` lưu được vào cột JSON của MySQL (`Scan` và `Value`).
- Biết các cái bẫy bảo mật khi lưu file do người dùng gửi lên.

**Nội dung bài trước:** đã có middleware `Recover` ([Bài 5](../05-middleware/01-panicRecoverMiddleware.md)). Bài này dùng lại `panic(common.ErrInvalidRequest(err))` để trả lỗi.

---

# I. Bức tranh tổng thể

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server Go
    participant D as Thư mục static/

    C->>S: PUT /api/v1/upload (file)
    S->>D: Lưu static/<tên mới>
    S-->>C: JSON chứa url ảnh
    C->>S: GET /static/<tên mới>
    S->>D: Đọc file
    S-->>C: Trả về ảnh
```

Có hai việc riêng biệt:

1. **Upload**: nhận file từ client, lưu xuống ổ đĩa.
2. **Phục vụ file tĩnh**: cho client tải ảnh về bằng URL.

---

# II. `multipart/form-data` là gì?

Với JSON, body là một chuỗi văn bản. File ảnh là dữ liệu nhị phân nên client gửi theo dạng **`multipart/form-data`**: body chia thành nhiều phần, mỗi phần có tên (field name) riêng, có thể là chữ hoặc file.

Ở Gin, lấy file bằng tên field:

```go
fileHeader, err := c.FormFile("file") // "file" là tên field client gửi lên
```

`fileHeader` (kiểu `*multipart.FileHeader`) chứa tên file gốc (`Filename`), kích thước (`Size`) và header của phần đó. Chưa có nội dung ảnh trong biến này, nội dung chỉ được ghi ra đĩa ở bước lưu file.

> [!NOTE]
> Tên field phải **trùng** với tên client gửi. Client gửi field `image` mà server đọc `"file"` thì `FormFile` trả lỗi.

---

# III. Kiểu `Image`

Mở `common/image.go`. Đây là kiểu dùng chung để mô tả một ảnh, cả trong response lẫn trong DB.

```go
package common

type Image struct {
	Id        int    `json:"id" gorm:"column:id;"`
	Url       string `json:"url" gorm:"column:url;"`
	Width     int    `json:"width" gorm:"column:width;"`
	Height    int    `json:"height" gorm:"column:height;"`
	CloudName string `json:"cloud_name,omitempty" gorm:"-"`
	Extension string `json:"extension,omitempty" gorm:"-"`
}

func (Image) TableName() string {
	return "images"
}
```

Giải thích tag:

| Tag | Ý nghĩa |
| --- | --- |
| `json:"url"` | Tên field khi chuyển sang JSON |
| `gorm:"column:url;"` | Tên cột trong bảng |
| `gorm:"-"` | GORM **bỏ qua** field này, không lưu DB |
| `omitempty` | Giá trị rỗng thì không đưa vào JSON |

`CloudName` và `Extension` chỉ cần khi trả response, nên không lưu DB.

## 1. `Fulfill`: ghép domain vào URL

Dưới DB chỉ nên lưu **đường dẫn tương đối** (`static/123.jpg`). Domain có thể đổi (local, staging, CDN), nên ghép domain lúc trả response:

```go
func (j *Image) Fulfill(domain string) {
	j.Url = fmt.Sprintf("%s/%s", domain, j.Url)
}
```

Receiver là con trỏ `*Image` nên hàm **sửa trực tiếp** `Url` của biến gọi nó.

## 2. `Scan` và `Value`: lưu `Image` vào cột JSON

Khi muốn một struct nằm gọn trong **một cột** (ví dụ `TodoItem.Image`), GORM cần biết cách đọc và ghi nó. Kiểu của bạn phải có hai hàm:

```go
// Đọc từ DB -> struct (interface sql.Scanner)
func (j *Image) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal data from DB:", value))
	}

	var img Image
	if err := json.Unmarshal(bytes, &img); err != nil {
		return err
	}

	*j = img

	return nil
}

// Ghi struct -> DB (interface driver.Valuer)
func (j *Image) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}
```

```mermaid
flowchart TD
    A["Image trong Go"] -- "Value: json.Marshal" --> B["Cột JSON trong MySQL"]
    B -- "Scan: json.Unmarshal" --> A
```

Cần thêm các import `database/sql/driver`, `encoding/json`, `errors`, `fmt`.

Sau đó `TodoItem` dùng được kiểu này:

```go
Image *common.Image `json:"image" gorm:"column:image"`
```

> [!WARNING]
> Hãy viết đúng tag `gorm:"column:image"`. Viết nhầm thành `orm:"..."` thì GORM không đọc tag và dùng tên cột mặc định.

Trường `Image` là con trỏ nên khi item không có ảnh, giá trị là `nil` và `Value` trả về `NULL`.

---

# IV. Viết handler upload

Tạo `module/upload/upload_hdl.go`:

```go
package upload

import (
	"fmt"
	"net/http"
	"time"

	"go-craftman/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Upload(db *gorm.DB) func(ctx *gin.Context) {
	return func(c *gin.Context) {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			panic(common.ErrInvalidRequest(err))
		}

		dst := fmt.Sprintf("static/%d.%s", time.Now().UTC().UnixNano(), fileHeader.Filename)

		if err := c.SaveUploadedFile(fileHeader, dst); err != nil {
			panic(common.ErrInternal(err))
		}

		img := common.Image{
			Id:        0,
			Url:       dst,
			Width:     100,
			Height:    100,
			CloudName: "local",
			Extension: "",
		}

		img.Fulfill("http://localhost:8080")

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(img))
	}
}
```

Từng bước:

1. `c.FormFile("file")`: lấy file từ request. Thiếu file thì `panic(ErrInvalidRequest)`, middleware `Recover` trả JSON lỗi.
2. Đặt tên mới: `UnixNano()` là thời gian tính bằng nano giây, giúp tên **không trùng** giữa các lần upload.
3. `c.SaveUploadedFile(fileHeader, dst)`: ghi file ra đĩa.
4. Tạo `Image`, gọi `Fulfill` để ghép domain, trả về bằng `SimpleSuccessResponse`.

> [!NOTE]
> Handler nhận `db` để thống nhất với các handler khác. Bài này chưa lưu gì vào DB nên chưa dùng đến.

> [!WARNING]
> `Width` và `Height` đang gán cứng `100` để đơn giản. Muốn lấy kích thước thật, đọc ảnh bằng package `image` của Go (`image.DecodeConfig`).

---

# V. Nối vào `main.go` và phục vụ file tĩnh

```go
import "go-craftman/module/upload"

r := gin.Default()
r.Use(middleware.Recover())

r.Static("/static", "./static") // GET /static/xxx -> đọc file ./static/xxx

v1 := r.Group("/api/v1")
{
	v1.PUT("/upload", upload.Upload(db))
	// ... các route items
}
```

`r.Static("/static", "./static")` ánh xạ **URL** `/static/...` vào **thư mục** `./static` trên đĩa. Chính dòng này làm URL ảnh trả về mở được trên trình duyệt.

Tạo sẵn thư mục `static`:

```bash
mkdir static
```

---

# VI. Kiểm tra kết quả

Chạy server rồi upload bằng `curl`:

```bash
go run main.go
```

```bash
curl -X PUT http://localhost:8080/api/v1/upload -F "file=@cat.jpg"
```

Kết quả mong đợi:

```json
{
  "data": {
    "id": 0,
    "url": "http://localhost:8080/static/1797993823650950721.cat.jpg",
    "width": 100,
    "height": 100,
    "cloud_name": "local"
  }
}
```

Mở `url` trong trình duyệt sẽ thấy ảnh. Trong thư mục `static/` có thêm file mới.

Thử gửi **thiếu file**:

```bash
curl -i -X PUT http://localhost:8080/api/v1/upload
```

Server trả lỗi `invalid request` (do `FormFile` lỗi).

## Lỗi thường gặp

| Hiện tượng | Nguyên nhân | Cách xử lý |
| --- | --- | --- |
| `404` khi mở URL ảnh | Domain trong `Fulfill` khác cổng server đang chạy | Đặt cùng cổng với `r.Run(...)` |
| Upload báo thành công nhưng không có file | Chưa có thư mục `static/` và lỗi bị bỏ qua | Tạo `static/` và luôn kiểm tra lỗi của `SaveUploadedFile` |
| `invalid request` | Sai tên field (không phải `file`) | Gửi `-F "file=@..."` |
| `404` khi gọi API | Gọi `/upload` thay vì `/api/v1/upload` | Dùng đúng đường dẫn đã khai báo |

---

# VII. Những cái bẫy cần nhớ

## 1. Luôn kiểm tra lỗi của `SaveUploadedFile`

Nếu bỏ qua lỗi (ví dụ để `// panic()` bị comment), lưu file thất bại mà API vẫn trả `200` kèm một URL không có ảnh.

## 2. Tên file do client quyết định

`fileHeader.Filename` là chuỗi **người dùng gửi lên**. Nếu nó chứa `../` thì file có thể bị ghi ra ngoài `static/`. Dùng `filepath.Base` để chỉ giữ phần tên file:

```go
name := filepath.Base(fileHeader.Filename)
dst := fmt.Sprintf("static/%d.%s", time.Now().UTC().UnixNano(), name)
```

Cách an toàn hơn là **bỏ hẳn tên gốc**, chỉ giữ đuôi file: `filepath.Ext(fileHeader.Filename)`.

## 3. Không tin định dạng và kích thước

Client có thể gửi file `.exe` đổi tên thành `.jpg`, hoặc file rất lớn. Khi làm thật cần:

- Giới hạn kích thước (`r.MaxMultipartMemory`, hoặc kiểm tra `fileHeader.Size`).
- Kiểm tra đuôi file hoặc nội dung (`http.DetectContentType`) có đúng là ảnh.

## 4. Lưu local chỉ phù hợp khi học

Ảnh nằm trên ổ đĩa của **một** server. Chạy nhiều server, hoặc deploy lại mất ổ đĩa, thì ảnh biến mất. Dự án thật thường đưa ảnh lên dịch vụ lưu trữ (S3, Cloudinary...). Đây là lý do `Image` có field `CloudName`.

## 5. Không hard-code domain

`"http://localhost:8080"` chỉ đúng trên máy bạn. Nên đọc domain từ biến môi trường (`.env`) như chuỗi kết nối DB.

---

# Câu hỏi kiểm tra

1. `multipart/form-data` khác `application/json` ở điểm nào?
2. Vì sao dưới DB chỉ lưu `static/xxx.jpg` mà không lưu cả `http://localhost:8080/static/xxx.jpg`?
3. Tag `gorm:"-"` làm gì? Vì sao `CloudName` dùng nó?
4. `Scan` và `Value` được GORM gọi khi nào? Khi `Image` là `nil` thì `Value` trả về gì?
5. `r.Static("/static", "./static")` ánh xạ cái gì vào cái gì?
6. Nếu tên file gửi lên là `../../main.go` thì chuyện gì xảy ra với code chưa dùng `filepath.Base`?

---

# Nguồn tham khảo

- Gin — Upload files: https://gin-gonic.com/en/docs/routing/upload-file/
- Gin — Serving static files: https://gin-gonic.com/en/docs/routing/serving-static-files/
- GORM — Customize data types (`Scan`, `Value`): https://gorm.io/docs/data_types.html
- Go — `database/sql/driver` (`Valuer`): https://pkg.go.dev/database/sql/driver#Valuer
- Go — `path/filepath` (`Base`, `Ext`): https://pkg.go.dev/path/filepath
- Go — `net/http` (`DetectContentType`): https://pkg.go.dev/net/http#DetectContentType
- MDN — `multipart/form-data`: https://developer.mozilla.org/en-US/docs/Web/HTTP/Methods/POST

**Bài trước:** [Bài 5. defer, panic, recover và Gin middleware](../05-middleware/01-panicRecoverMiddleware.md) | **Quay về:** [Mục lục](../README.md)
