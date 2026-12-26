# The Twelve-Factor App

Nguồn: <https://12factor.net>

![Trang 12factor.net](image.png)

## Mục tiêu

- Biết 12-Factor là gì và dùng để làm gì.
- Đối chiếu từng factor với project `go-craftman`.

## 12-Factor là gì?

Là bộ 12 nguyên tắc xây dựng ứng dụng dạng dịch vụ (SaaS), do các kỹ sư Heroku tổng kết. Áp dụng được cho mọi ngôn ngữ.

Mục tiêu:

- Cài đặt tự động, khai báo rõ ràng, người mới vào chạy được nhanh.
- Ít phụ thuộc hệ điều hành, dễ chuyển môi trường.
- Deploy được lên cloud.
- Môi trường dev và production giống nhau nhất có thể.
- Scale mà không phải đổi kiến trúc.

## 12 nguyên tắc

| # | Factor | Ý nghĩa | Trong `go-craftman` |
|---|--------|---------|---------------------|
| 1 | Codebase | Một codebase trong version control, deploy nhiều nơi | Đạt: một repo Git |
| 2 | Dependencies | Khai báo và cô lập dependency | Đạt: `go.mod`, `go.sum` |
| 3 | Config | Cấu hình nằm trong biến môi trường | Đạt một phần: `DB_CONN`, `JWT_SECRET` đọc từ env; port `:8080` còn viết cứng |
| 4 | Backing services | DB, cache, queue là tài nguyên gắn ngoài | Đạt: đổi MySQL chỉ cần đổi `DB_CONN` |
| 5 | Build, release, run | Tách ba giai đoạn | Chưa có pipeline |
| 6 | Processes | Process không lưu trạng thái | Chưa đạt: file upload được phục vụ từ `./static` trên máy |
| 7 | Port binding | App tự mở port để phục vụ | Đạt: Gin `r.Run(":8080")` |
| 8 | Concurrency | Scale bằng cách chạy thêm process | Làm được cho API; vướng factor 6 với file upload |
| 9 | Disposability | Khởi động nhanh, tắt êm | Chưa có graceful shutdown |
| 10 | Dev/prod parity | Các môi trường giống nhau | Một phần: MySQL chạy bằng `.docker/docker-compose.yml` |
| 11 | Logs | Log là luồng sự kiện ghi ra stdout | Đạt: `log` và Gin ghi ra console |
| 12 | Admin processes | Tác vụ quản trị chạy như lệnh riêng | Chưa: chạy tay các file trong `db/` |

## Factor 3: Config

`main.go` đọc cấu hình từ môi trường:

```go
_ = godotenv.Load()
dsn := os.Getenv("DB_CONN")
systemSecret := os.Getenv("JWT_SECRET")
```

- `.env` chứa giá trị thật, đã nằm trong `.gitignore`.
- `.env.example` được commit để người khác biết cần khai báo biến nào. File này hiện còn thiếu `JWT_SECRET`.
- Cách kiểm tra: nếu public repo ngay bây giờ, có lộ mật khẩu hay secret nào không?

Lưu ý hiện tại:

- `main.go` còn một dòng comment chứa DSN kèm mật khẩu. Nếu đó là mật khẩu thật thì phải đổi.
- App không báo lỗi khi `JWT_SECRET` rỗng, nên token có thể bị giả mạo. Nên dừng app ngay khi thiếu biến này.

## Liên hệ với bài sau

Các phần còn thiếu (factor 3, 9, 12) thường được giải quyết bằng một CLI và một service framework. Xem [11 - Cobra](../11-cobra/11-cobra.md).

## Câu hỏi ôn tập

1. Vì sao không viết cứng DSN trong code?
2. Nếu chạy 2 instance API, file upload vào `./static` gặp vấn đề gì?
3. Graceful shutdown giúp gì khi deploy phiên bản mới?
