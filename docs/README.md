# Golang Craftman — Học xây dựng RESTful API với Go

Bộ tài liệu này dẫn bạn đi từ **máy tính trống** đến một **RESTful API hoàn chỉnh** viết bằng Go, chạy với MySQL, có chuẩn hóa lỗi và bắt lỗi panic. Mỗi bài đều có: mục tiêu, giải thích khái niệm, code mẫu gõ theo từng bước, cách chạy thử, câu hỏi kiểm tra và nguồn tham khảo.

> [!NOTE]
> Bạn **không cần biết Go** trước khi bắt đầu. Bạn chỉ cần biết dùng terminal cơ bản (`cd`, `ls`, `mkdir`) và đã nghe qua khái niệm biến, hàm.

## Bạn sẽ làm ra cái gì?

Một ứng dụng **Todo List API** quản lý các công việc (`items`):

| Việc cần làm | HTTP | Đường dẫn |
| --- | --- | --- |
| Tạo công việc mới | `POST` | `/api/v1/items` |
| Xem danh sách (có phân trang, lọc) | `GET` | `/api/v1/items?page=1&limit=3&status=Doing` |
| Xem tiếp danh sách bằng cursor | `GET` | `/api/v1/items?limit=3&cursor=<next_cursor>` |
| Xem chi tiết 1 công việc | `GET` | `/api/v1/items/:id` |
| Sửa công việc | `PATCH` | `/api/v1/items/:id` |
| Xóa công việc | `DELETE` | `/api/v1/items/:id` |

## Lộ trình học

```mermaid
flowchart LR
    Z["Bài 0<br/>Go là gì?"] --> A["Bài 1<br/>Cài đặt, struct,<br/>pointer, JSON"]
    A --> B["Bài 2<br/>RESTful API<br/>và HTTP"]
    B --> C["Bài 3<br/>CRUD theo tầng<br/>(Create, List)"]
    C --> D["Bài 4<br/>Chuẩn hóa lỗi<br/>AppError"]
    D --> E["Bài 5<br/>panic, recover<br/>và middleware"]
```

| Bài | Nội dung | File |
| --- | --- | --- |
| 0 | Go là gì, lịch sử, Gopher, static typing, goroutine, concurrency và parallelism | [00-intro/01-golangLaGi.md](./00-intro/01-golangLaGi.md) |
| 1.1 | Cài Go, Docker, MySQL; tạo project; chạy server đầu tiên | [01-setup/01-setupProjectAndMySQL.md](./01-setup/01-setupProjectAndMySQL.md) |
| 1.2 | Struct, con trỏ, `null` và `omitempty` trong JSON | [01-setup/02-structPointerJSON.md](./01-setup/02-structPointerJSON.md) |
| 2.1 | REST là gì, HTTP method, status code, JSON | [02-restful/01-restfulApiConcepts.md](./02-restful/01-restfulApiConcepts.md) |
| 2.2 | HTTP/1.1, HTTP/2, TCP 3-Way Handshake | [02-restful/02-http1VsHttp2.md](./02-restful/02-http1VsHttp2.md) |
| 3.1 | Kiến trúc 4 tầng + API tạo item (`POST`) | [03-crud/01-layersAndCreateItem.md](./03-crud/01-layersAndCreateItem.md) |
| 3.2 | API danh sách: phân trang + lọc (`GET`) | [03-crud/02-listItemPagingFilter.md](./03-crud/02-listItemPagingFilter.md) |
| 4 | Chuẩn hóa lỗi với `AppError` | [04-error/01-appError.md](./04-error/01-appError.md) |
| 5 | `defer`, `panic`, `recover` và Gin middleware | [05-middleware/01-panicRecoverMiddleware.md](./05-middleware/01-panicRecoverMiddleware.md) |
| 6 | Upload ảnh lên server (lưu local) | [06-updateImageLocal/01-uploadImageLocal.md](./06-updateImageLocal/01-uploadImageLocal.md) |
| 7.1 | Authentication: session, cookie, JWT | [07-authentication/01-authentication.md](./07-authentication/01-authentication.md) |
| 7.2 | Middleware xác thực, `Requester` và phân quyền | [07-authentication/02-authorizeRequester.md](./07-authentication/02-authorizeRequester.md) |
| 8 | Requester: ai đang gọi API? | [08-requester/01-requester.md](./08-requester/01-requester.md) |
| 9 | Preload: lấy item kèm chủ sở hữu | [09-preload/01-preload.md](./09-preload/01-preload.md) |
| 10 | The Twelve-Factor App | [10-twelveFactor/10-twelveFactor.md](./10-twelveFactor/10-twelveFactor.md) |
| 11 | Cobra và go-sdk | [11-cobra/11-cobra.md](./11-cobra/11-cobra.md) |
| 12 | Go SDK: setup và chuyển `main.go` sang `cmd` | [12-gosdk/12-gosdk.md](./12-gosdk/12-gosdk.md) |
| 13 | Phân trang (offset, seek, cursor) và tầng Repository | [13-seekPage-repository/13-seekPage-repository.md](./13-seekPage-repository/13-seekPage-repository.md) |
| 14 | Pub/Sub: cập nhật số like qua sự kiện | [14-pub-sub/14-pub-sub.md](./14-pub-sub/14-pub-sub.md) |
| 15 | Blockchain: BscScan, đăng nhập bằng ví, rút tiền | [15-blockchain/15-block-chain.md](./15-blockchain/15-block-chain.md) |
| 16 | Docker: đóng gói service, network, Docker Compose, push lên Docker Hub | [16-dockerize-service/16-docker-container.md](./16-dockerize-service/16-docker-container.md) |

Các API còn lại (xem chi tiết, sửa, xóa) là **bài tập** ở cuối bài 3.2. Đáp án nằm sẵn trong source của repo.

## Cách học đề xuất cho mỗi bài

1. **Đọc phần mục tiêu** để biết cuối bài mình làm được gì.
2. **Gõ lại code bằng tay**, đừng copy-paste. Gõ tay giúp nhớ cú pháp và sửa lỗi nhanh hơn.
3. **Chạy thử** theo phần "Kiểm tra kết quả". Kết quả khác mô tả thì đọc phần "Lỗi thường gặp".
4. **Trả lời câu hỏi** cuối bài mà không nhìn tài liệu.

## Cấu trúc project khi học xong

```text
go-craftman/
├── main.go                         # khởi động server, nối DB, khai báo route
├── .env                            # chuỗi kết nối DB (KHÔNG đưa lên git)
├── db/database.sql                 # tạo bảng + dữ liệu mẫu
├── bruno/                          # bộ request mẫu để test API
├── common/                         # code dùng chung cho mọi module
│   ├── app_err.go                  # AppError + các hàm tạo lỗi
│   ├── app_response.go             # khuôn JSON trả về khi thành công
│   ├── paging.go                   # phân trang
│   └── sql_model.go                # id, created_at, updated_at
├── middleware/
│   └── recover.go                  # bắt panic, trả JSON chuẩn
└── module/item/
    ├── model/                      # struct dữ liệu + validate
    ├── storage/                    # nói chuyện với MySQL (GORM)
    ├── repository/                 # ghép dữ liệu từ nhiều storage
    ├── biz/                        # luật nghiệp vụ
    └── transport/ginitem/          # handler của Gin (nhận request, trả response)
```

## Nguồn tham khảo chung

- Tour of Go (học cú pháp Go qua trình duyệt): https://go.dev/tour/
- Tài liệu chính thức của Go: https://go.dev/doc/
- Gin Web Framework: https://gin-gonic.com/en/docs/
- GORM: https://gorm.io/docs/
- MDN — HTTP: https://developer.mozilla.org/en-US/docs/Web/HTTP
