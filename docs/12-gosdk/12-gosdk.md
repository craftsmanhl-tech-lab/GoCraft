# Bài 12: Go SDK - Setup, build và chuyển `main.go` sang `cmd`

## Mục tiêu

- Hiểu `go-sdk` làm gì thay cho code viết tay.
- Chuyển app từ `main.go` cũ sang `cmd/root.go`.
- Cấu hình bằng `.env`, build và chạy.
- Biết ba loại "version" trong project.

## 1. Cũ và mới

| Việc | `main.go` cũ | Với `go-sdk` |
|---|---|---|
| Nạp `.env` | `godotenv.Load()` | `goservice.New()` tự nạp |
| Kết nối DB | `gorm.Open(mysql.Open(dsn))` | plugin `sdkgorm` + `service.Init()` |
| HTTP server | `gin.Default()` + `r.Run()` | `service.HTTPServer()` + `service.Start()` |
| Cổng | viết trong code / `PORT` | `GINPORT` (mặc định 3000) |
| Tắt server | không xử lý | nhận tín hiệu, dừng server và DB |
| Lệnh con | không có | Cobra: `./app outenv` |

```mermaid
flowchart TD
    A[main] --> B[cmd.Execute]
    B --> C[newService]
    C --> D[service.Init]
    D --> E[AddHandler]
    E --> F[service.Start]
```

## 2. Cài đặt

```bash
go get github.com/200Lab-Education/go-sdk@v0.0.0-20220814133633-076f1c6888d0
go get github.com/spf13/cobra
```

Plugin `sdkgorm` được chép vào `plugin/storage/sdkgorm`, vì bản này dùng GORM v2
(`gorm.io/gorm`) giống code của project. Bản `sdkgorm` trong `go-sdk` dùng
`github.com/jinzhu/gorm` (GORM v1).

## 3. Chuyển `main.go`

### Bước 1: `main.go` chỉ còn gọi `cmd`

```go
package main

import "go-craftman/cmd"

func main() {
	cmd.Execute()
}
```

Thiếu dòng `cmd.Execute()` thì app không chạy server.

### Bước 2: khai báo service (`cmd/root.go`)

```go
func newService() goservice.Service {
	return goservice.New(
		goservice.WithName("social-todo-list"),
		goservice.WithVersion("1.0.0"),
		goservice.WithInitRunnable(sdkgorm.NewGormDB("main", common.PluginDBMain)),
	)
}
```

- `"main"`: tên plugin, hiện trong log.
- `common.PluginDBMain` (`"mysql"`): khóa để lấy DB, đồng thời là tiền tố của
  biến môi trường (`MYSQL_...`).

### Bước 3: chạy service, đăng ký route

```go
service := newService()
systemSecret := os.Getenv("JWT_SECRET") // phải đứng SAU newService()

serviceLogger := service.Logger("service")

if err := service.Init(); err != nil { // mở kết nối DB
	serviceLogger.Fatalln(err)
}

service.HTTPServer().AddHandler(func(engine *gin.Engine) {
	db := service.MustGet(common.PluginDBMain).(*gorm.DB)
	// khai báo route ở đây, giống r.Group(...) trước đây
})

if err := service.Start(); err != nil { // phải đứng NGOÀI AddHandler
	serviceLogger.Fatalln(err)
}
```

Hai lỗi dễ gặp:

| Sai | Hậu quả |
|---|---|
| Đọc `JWT_SECRET` trước `newService()` | `.env` chưa được nạp, secret rỗng, ai cũng giả được token |
| Đặt `service.Start()` trong `AddHandler` | server không bao giờ khởi động |

### Bước 4: `Execute` và lệnh con

```go
func Execute() {
	rootCmd.AddCommand(outEnvCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
```

## 4. File `.env`

`go-sdk` đổi mỗi flag thành một biến môi trường: viết hoa, `-` thành `_`.
Ví dụ flag `-mysql-gorm-db-uri` thành `MYSQL_GORM_DB_URI`.

```bash
MYSQL_GORM_DB_TYPE=mysql
MYSQL_GORM_DB_URI='user:password@tcp(127.0.0.1:3309)/todo_db?charset=utf8mb4&parseTime=True&loc=Local'
JWT_SECRET=thay-bang-chuoi-ngau-nhien-dai
GINPORT=3000
```

- `.env` đã nằm trong `.gitignore`. Không commit mật khẩu thật, kể cả trong
  comment của `.env.example`.
- Muốn dùng file khác: `ENV_FILE=.env.prod ./app`.
- Cấu hình qua biến môi trường. Cobra không nhận flag kiểu `-ginPort=4000`
  trên dòng lệnh.
- Log kết nối DB của `sdkgorm` in cả URI, gồm mật khẩu. Cẩn thận khi gửi log
  cho người khác.

## 5. Build và chạy

```bash
go mod tidy          # đồng bộ go.mod, go.sum
go build -o app .    # build ra file ./app
./app outenv         # liệt kê biến môi trường
./app                # chạy server
curl localhost:3000/ping
```

Chạy không cần build: `go run .`

File `app` là file build, thêm `/app` vào `.gitignore`.

## 6. Ba loại version

| Version | Khai báo ở đâu | Ý nghĩa |
|---|---|---|
| Go | `go.mod`: `go 1.27.4` | phiên bản Go tối thiểu |
| SDK | `go.mod`: dòng `require` | khóa đúng bản `go-sdk` |
| App | `goservice.WithVersion("1.0.0")` | phiên bản của service |

`v0.0.0-20220814133633-076f1c6888d0` là **pseudo-version**, dùng khi repo không
có tag:

- `v0.0.0`: chưa có tag phiên bản.
- `20220814133633`: thời điểm commit (UTC).
- `076f1c6888d0`: 12 ký tự đầu của mã commit.

Xem và đổi phiên bản:

```bash
go list -m github.com/200Lab-Education/go-sdk
go get github.com/200Lab-Education/go-sdk@<commit-hoac-tag>
```

Khi đổi version của app, sửa chuỗi trong `WithVersion`.

## Câu hỏi ôn tập

1. Vì sao `JWT_SECRET` phải đọc sau `newService()`?
2. `service.Init()` và `service.Start()` khác nhau thế nào?
3. Biến `MYSQL_GORM_DB_URI` được tạo ra từ đâu?
4. Pseudo-version gồm những phần nào?
