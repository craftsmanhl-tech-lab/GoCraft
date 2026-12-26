# Cobra và go-sdk

![cmd/root.go trong project mẫu của khóa học](image.png)

## Mục tiêu

- Biết Cobra dùng để làm gì.
- Hiểu cách project mẫu ghép Cobra với `go-sdk`.

> Ghi chú: `go-craftman` hiện chưa dùng Cobra và chưa import `go-sdk`. Code trong bài là ví dụ để làm theo.

## Vấn đề

Hiện `main.go` làm tất cả: đọc config, mở DB, tạo token provider, khai báo route, chạy server. Khi cần thêm cronjob, consumer hay lệnh in biến môi trường, `main.go` sẽ phình to.

Project mẫu tách ra thư mục `cmd/`:

```text
cmd/
├── root.go       # lệnh mặc định: chạy HTTP server
├── cronjob.go    # lệnh chạy cronjob
├── outenv.go     # lệnh in các biến môi trường
├── sub_*.go      # các consumer pub/sub
└── handlers/
```

## Cobra

[spf13/cobra](https://github.com/spf13/cobra) là thư viện tạo CLI có lệnh con, flag và trợ giúp tự sinh. `kubectl`, `hugo` và GitHub CLI dùng nó.

```bash
go get github.com/spf13/cobra
```

Ví dụ tối thiểu:

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "Start the HTTP server",
	Run: func(cmd *cobra.Command, args []string) {
		// Chuyển phần khởi động server trong main.go vào đây.
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("1.0.0")
	},
}

func Execute() {
	rootCmd.AddCommand(versionCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
```

`main.go` chỉ còn:

```go
func main() {
	cmd.Execute()
}
```

```bash
go run .          # chạy server
go run . version  # chạy lệnh con
go run . --help   # trợ giúp tự sinh
```

## go-sdk

[200Lab-Education/go-sdk](https://github.com/200lab-Education/go-sdk) quản lý vòng đời service: đọc flag và env, khởi tạo DB, chạy HTTP server, tắt khi nhận tín hiệu.

```bash
go get github.com/200Lab-Education/go-sdk@v0.0.0-20220814133633-076f1c6888d0
```

Trong project mẫu (ảnh trên):

```go
func newService() goservice.Service {
	service := goservice.New(
		goservice.WithName("food-delivery"),
		goservice.WithVersion("1.0.0"),
		goservice.WithInitRunnable(sdkgorm.NewGormDB("main", common.DBMain)),
		goservice.WithInitRunnable(jwt.NewTokenJWTProvider(common.JWTProvider)),
		// ... các plugin khác
	)

	return service
}
```

- `WithName`, `WithVersion`: thông tin service.
- `WithInitRunnable`: đăng ký thành phần phải khởi tạo trước khi server chạy (DB, JWT, pub/sub).
- Mỗi thành phần là một plugin, tự khai báo flag của mình.

`sdkgorm` và `jwt` trong ảnh là plugin nằm trong project mẫu. `go-craftman` chưa có chúng, và `NewTokenJWTProvider` hiện tại nhận `(prefix, secret)` nên chưa dùng được với `WithInitRunnable`.

## Các framework khác

| Thư viện | Dùng khi |
|----------|----------|
| [go-micro](https://github.com/micro/go-micro) | Framework cho hệ microservice |
| [go-kit](https://github.com/go-kit/kit) | Bộ công cụ cho microservice, tách lớp rõ |
| [go-sdk](https://github.com/200lab-Education/go-sdk) | Thư viện dùng trong khóa học |

## Câu hỏi ôn tập

1. Lệnh con của Cobra khác gì với một `if os.Args[1] == ...`?
2. Vì sao DB phải khởi tạo trước HTTP server?
3. Factor nào trong [12-Factor](../10-twelveFactor/10-twelveFactor.md) được giải quyết nhờ tách lệnh quản trị ra `cmd/`?
