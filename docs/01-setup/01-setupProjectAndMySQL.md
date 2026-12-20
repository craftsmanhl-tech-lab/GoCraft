# Bài 1. Cài đặt môi trường, tạo project Go và kết nối MySQL

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Cài được **Go**, **Docker**, và công cụ test API **Bruno**.
- Tạo được project Go bằng `go mod init` và hiểu file `go.mod`.
- Chạy được **MySQL trong Docker** và nạp dữ liệu mẫu.
- Viết được server Gin đầu tiên, gọi `GET /ping` nhận về `{"message":"pong"}`.
- Kết nối được từ Go sang MySQL bằng GORM.

```mermaid
flowchart LR
    U["Bạn<br/>(curl / Bruno)"] -- "HTTP :8080" --> G["Server Go<br/>(Gin)"]
    G -- "SQL qua GORM<br/>:3309" --> M[("MySQL<br/>trong Docker")]
```

---

# I. Cài đặt công cụ

| Công cụ | Dùng để làm gì | Tải về |
| --- | --- | --- |
| **Go** (>= 1.22) | Biên dịch và chạy code Go | https://go.dev/dl/ |
| **Docker** | Chạy MySQL mà không cần cài MySQL vào máy | https://docs.docker.com/get-docker/ |
| **Bruno** | Gửi request thử API (giống Postman, lưu file ngay trong repo) | https://www.usebruno.com/ |
| **VS Code** + extension **Go** | Soạn code, gợi ý lệnh, tự format | https://code.visualstudio.com/ |

Kiểm tra đã cài thành công, mở terminal gõ:

```bash
go version
docker --version
```

Kết quả mong đợi (số phiên bản có thể khác):

```text
go version go1.22.0 linux/amd64
Docker version 27.0.3, build 7d4bcd8
```

> [!TIP]
> Gõ `go version` mà báo `command not found` nghĩa là Go chưa nằm trong biến môi trường `PATH`. Đóng terminal, mở lại. Vẫn lỗi thì cài lại Go theo hướng dẫn của trang chủ.

---

# II. Tạo project Go

## Tạo thư mục và khởi tạo module

```bash
mkdir go-craftman
cd go-craftman
go mod init go-craftman
```

Lệnh `go mod init go-craftman` tạo ra file `go.mod`:

```go
module go-craftman

go 1.22
```

**Giải thích khái niệm:**

- **module**: một "gói dự án" Go. Tên module (`go-craftman`) là tiền tố khi bạn `import` code của chính mình, ví dụ `import "go-craftman/common"`.
- **go.mod**: file khai báo tên module, phiên bản Go và danh sách thư viện dự án dùng.
- **go.sum**: file Go tự sinh ra, ghi mã băm của từng thư viện để đảm bảo không bị thay đổi bất ngờ. Không sửa tay file này.

## Cài các thư viện cần dùng

```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/mysql
go get github.com/joho/godotenv
```

| Thư viện | Vai trò |
| --- | --- |
| `gin` | Web framework: nhận request HTTP, định tuyến (routing), trả JSON |
| `gorm` | ORM: thao tác database bằng struct Go thay vì tự viết SQL |
| `gorm.io/driver/mysql` | "Bộ phiên dịch" để GORM nói chuyện với MySQL |
| `godotenv` | Đọc file `.env` đưa vào biến môi trường |

> [!NOTE]
> **ORM** (Object-Relational Mapping) là kỹ thuật ánh xạ một dòng trong bảng database thành một object (trong Go là `struct`).

---

# III. Chạy MySQL bằng Docker

## Khởi động container

```bash
docker run -d \
  --name go-craftman-mysql \
  -e MYSQL_ROOT_PASSWORD='MyStrongPassword123' \
  -p 3309:3306 \
  mysql:8.0.31
```

| Phần của lệnh | Ý nghĩa |
| --- | --- |
| `-d` | Chạy nền (detached), không chiếm terminal |
| `--name go-craftman-mysql` | Đặt tên container để dễ gọi lại |
| `-e MYSQL_ROOT_PASSWORD=...` | Mật khẩu tài khoản `root` (hãy đặt mật khẩu của riêng bạn) |
| `-p 3309:3306` | Nối **cổng 3309 của máy bạn** với **cổng 3306 trong container** |
| `mysql:8.0.31` | Image MySQL phiên bản 8.0.31 |

Vì sao dùng cổng `3309` mà không phải `3306`? Để không đụng với MySQL khác (nếu có) đang chạy sẵn trên máy bạn.

## Đợi MySQL sẵn sàng

Lần chạy đầu MySQL cần khoảng 20-30 giây để khởi tạo. Xem log:

```bash
docker logs -f go-craftman-mysql
```

Khi thấy dòng có chữ `ready for connections` thì nhấn `Ctrl + C` để thoát khỏi chế độ xem log (container vẫn chạy).

## Tạo database và dữ liệu mẫu

Tạo file `db/database.sql` trong project:

```bash
mkdir db
touch db/database.sql
```

Nội dung file (tạo database `todo_db`, bảng `todo_items` và vài dòng dữ liệu mẫu):

```sql
CREATE DATABASE IF NOT EXISTS todo_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_0900_ai_ci;

USE todo_db;

DROP TABLE IF EXISTS `todo_items`;

CREATE TABLE `todo_items` (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` varchar(150) DEFAULT NULL,
  `description` text,
  `image` json DEFAULT NULL,
  `status` enum('Doing','Done','Deleted') DEFAULT 'Doing',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `todo_items_status_idx` (`status`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO `todo_items` (`title`, `description`, `status`) VALUES
('Learn Golang',       'Finish the basic Golang course',       'Doing'),
('Setup MySQL Docker', 'Run MySQL container on port 3309',     'Done'),
('Design database',    'Design tables for todo app',           'Doing'),
('Build REST API',     'Create CRUD endpoints for todo items', 'Doing'),
('Old task',           'This task was removed',                'Deleted');
```

> [!NOTE]
> File đầy đủ của dự án (có thêm bảng `user_like_items`) nằm ở [`db/database.sql`](../../db/database.sql). Bản trên đủ để học đến hết bài 5.

Nạp file vào MySQL:

```bash
docker exec -i go-craftman-mysql mysql -uroot -p'MyStrongPassword123' < db/database.sql
```

Kiểm tra dữ liệu đã vào:

```bash
docker exec -it go-craftman-mysql mysql -uroot -p'MyStrongPassword123' \
  -e "SELECT id, title, status FROM todo_db.todo_items;"
```

Kết quả mong đợi:

```text
+----+--------------------+---------+
| id | title              | status  |
+----+--------------------+---------+
|  1 | Learn Golang       | Doing   |
|  2 | Setup MySQL Docker | Done    |
|  3 | Design database    | Doing   |
|  4 | Build REST API     | Doing   |
|  5 | Old task           | Deleted |
+----+--------------------+---------+
```

Các lệnh Docker hay dùng:

```bash
docker ps                          # xem container đang chạy
docker stop go-craftman-mysql      # tắt MySQL
docker start go-craftman-mysql     # bật lại (dữ liệu vẫn còn)
```

---

# IV. File `.env` và `.gitignore`

Chuỗi kết nối database chứa **mật khẩu**, nên không được viết cứng trong code và không được đưa lên git. Ta để nó trong file `.env`.

```bash
touch .env .gitignore
```

Nội dung `.env`:

```text
DB_CONN='root:MyStrongPassword123@tcp(127.0.0.1:3309)/todo_db?charset=utf8mb4&parseTime=True&loc=Local'
```

Nội dung `.gitignore`:

```text
.env
```

**Giải thích chuỗi kết nối (DSN - Data Source Name):**

| Đoạn | Ý nghĩa |
| --- | --- |
| `root:MyStrongPassword123` | Tài khoản và mật khẩu |
| `@tcp(127.0.0.1:3309)` | Kết nối qua TCP tới máy này, cổng 3309 |
| `/todo_db` | Tên database |
| `charset=utf8mb4` | Bộ ký tự, hỗ trợ tiếng Việt và emoji |
| `parseTime=True` | Cho phép đọc cột `datetime` thành kiểu `time.Time` của Go |
| `loc=Local` | Dùng múi giờ của máy |

Hình dưới là dòng khởi tạo kết nối trong code (`dsn` rồi `gorm.Open`):

![Chuỗi DSN và gorm.Open](../images/gorm-dsn.png)

Tài liệu GORM ghi chú rõ hai tham số hay bị quên:

![Ghi chú của GORM về parseTime và charset=utf8mb4](../images/gorm-dsn-note.png)

> [!NOTE]
> **ORM** (Object-Relational Mapping) là loại thư viện **ánh xạ** bảng trong database thành struct trong code. **GORM** là ORM phổ biến nhất của Go: ta làm việc với struct, GORM tự viết câu SQL. Nếu thiếu `parseTime=True`, cột thời gian sẽ không đọc được vào `time.Time`.

> [!WARNING]
> Quên thêm `.env` vào `.gitignore` rồi `git push` là lộ mật khẩu cho cả thế giới. Hãy làm bước này **trước** lần commit đầu tiên.

---

# V. Server Gin đầu tiên: `GET /ping`

Tạo file `main.go` ở thư mục gốc:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 1. Đọc file .env (nếu không có file thì bỏ qua, dùng biến môi trường của máy)
	_ = godotenv.Load()

	// 2. Kết nối MySQL
	db, err := gorm.Open(mysql.Open(os.Getenv("DB_CONN")), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	_ = db // ở bài 3 ta sẽ dùng biến db này

	log.Println("Đã kết nối MySQL")

	// 3. Tạo server Gin và khai báo route
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// 4. Chạy server ở cổng 8080
	r.Run(":8080")
}
```

**Giải thích từng phần:**

- `package main` + `func main()`: điểm bắt đầu của mọi chương trình Go chạy được.
- `import (...)`: khai báo thư viện dùng. Go **báo lỗi nếu import mà không dùng**.
- `err != nil`: Go không có `try/catch`. Hàm nào có thể thất bại sẽ trả về thêm một biến `err`, và bạn tự kiểm tra nó.
- `gin.Default()`: tạo router có sẵn 2 middleware: ghi log request và tự phục hồi khi panic (bài 5 sẽ nói kỹ).
- `gin.H`: viết tắt của `map[string]any`, dùng để dựng nhanh một object JSON.
- `c *gin.Context`: "chiếc túi" chứa mọi thứ của một request (dữ liệu gửi lên, hàm để trả response).

## Chạy thử

```bash
go run main.go
```

Terminal in ra (rút gọn):

```text
Đã kết nối MySQL
[GIN-debug] GET    /ping    --> main.main.func1 (3 handlers)
[GIN-debug] Listening and serving HTTP on :8080
```

Khi kết nối thành công, terminal in ra thông tin `DB Connection` (một con trỏ tới đối tượng `gorm.DB`). Hình sau là kết quả chụp lại khi chạy bản code mẫu:

![Terminal in DB Connection khi kết nối MySQL thành công](../images/gorm-db-connection-log.png)

Hình dưới chụp lúc đã khai báo thêm đủ các route CRUD (`POST`, `GET`, `PUT`, `PATCH`, `DELETE` cho `/v1/items`). Gin in từng route kèm số handler, và cảnh báo `debug mode` là bình thường khi học:

![Gin in danh sách route và chạy ở cổng 8080](../images/gin-debug-routes.png)

> [!NOTE]
> Hình chụp ở giai đoạn đầu nên đường dẫn là `/v1/items`. Dự án hoàn chỉnh dùng tiền tố `/api/v1/items` như trong README.

Mở terminal thứ hai:

```bash
curl -i http://localhost:8080/ping
```

Kết quả mong đợi:

```text
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"message":"pong"}
```

---

# Lỗi thường gặp

| Triệu chứng | Nguyên nhân | Cách sửa |
| --- | --- | --- |
| `dial tcp 127.0.0.1:3309: connect: connection refused` | MySQL chưa chạy hoặc chưa khởi tạo xong | `docker ps` kiểm tra, `docker logs go-craftman-mysql` đợi `ready for connections` |
| `Error 1049: Unknown database 'todo_db'` | Chưa nạp `database.sql` | Chạy lại lệnh `docker exec -i ... < db/database.sql` |
| `Access denied for user 'root'` | Mật khẩu trong `.env` khác `MYSQL_ROOT_PASSWORD` | Sửa cho giống nhau |
| `bind: address already in use` | Cổng 8080 đang bị chương trình khác dùng | Tắt chương trình đó hoặc đổi `r.Run(":8081")` |
| `"github.com/..." imported and not used` | Import mà không dùng | Xóa dòng import hoặc dùng nó |

---

# Câu hỏi kiểm tra

1. File `go.mod` dùng để làm gì? Tên module `go-craftman` xuất hiện ở đâu khác trong code?
2. Vì sao mật khẩu database để trong `.env` mà không viết thẳng vào `main.go`?
3. Trong `-p 3309:3306`, số nào là cổng của máy bạn, số nào là cổng trong container?
4. Vì sao Go dùng `if err != nil` mà không dùng `try/catch`?

---

# Nguồn tham khảo

- Cài đặt Go: https://go.dev/doc/install
- Hướng dẫn bắt đầu với Go và modules: https://go.dev/doc/tutorial/getting-started
- Go Modules Reference: https://go.dev/ref/mod
- Image MySQL trên Docker Hub: https://hub.docker.com/_/mysql
- Gin — Quickstart: https://gin-gonic.com/en/docs/quickstart/
- GORM — Connecting to a Database (MySQL): https://gorm.io/docs/connecting_to_the_database.html
- `godotenv`: https://github.com/joho/godotenv

