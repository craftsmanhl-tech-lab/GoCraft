# Bài 2.1. Khái niệm RESTful API

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Giải thích được **API**, **REST**, **RESTful API** là gì bằng lời của mình.
- Đọc được một **HTTP request** và **HTTP response**.
- Biết chọn đúng **HTTP method** (`GET`, `POST`, `PATCH`, `DELETE`) và **status code** cho từng thao tác.
- Đặt tên đường dẫn (URL) đúng chuẩn REST cho dự án Todo List.

> [!NOTE]
> Bài này chủ yếu là khái niệm, bạn chỉ cần dùng `curl` để thử với `/ping` ở bài 1. Phần code bắt đầu từ bài 3.

---

# I. API là gì?

**API** (Application Programming Interface) là "cái cửa" để chương trình này nói chuyện với chương trình khác.

Ví dụ ngoài đời: bạn vào nhà hàng (client), **người phục vụ** (API) nhận món bạn gọi, đem vào bếp (server + database), rồi mang món ra. Bạn không cần biết bếp nấu thế nào, chỉ cần biết **gọi món theo thực đơn**.

```mermaid
sequenceDiagram
    participant C as Client (app, web, curl)
    participant S as Server Go (API)
    participant D as MySQL
    C->>S: Request: GET /api/v1/items/1
    S->>D: SELECT * FROM todo_items WHERE id = 1
    D-->>S: 1 dòng dữ liệu
    S-->>C: Response: 200 OK + JSON
```

Thực đơn của chúng ta gồm các **endpoint**. Mỗi endpoint là một cặp **(method + đường dẫn)**, ví dụ `GET /api/v1/items`.

---

# II. REST là gì?

**REST** (Representational State Transfer) là một **phong cách thiết kế** API do **Roy Fielding** đề xuất trong luận án tiến sĩ năm 2000. Một API tuân theo phong cách này gọi là **RESTful API**.

Ý tưởng cốt lõi:

1. Mọi thứ là **tài nguyên (resource)**: một công việc, một người dùng, một đơn hàng... Mỗi tài nguyên có một địa chỉ (URL) riêng.
2. Ta dùng **HTTP method** để nói muốn làm gì với tài nguyên đó.
3. Server trả về **biểu diễn (representation)** của tài nguyên, thường là **JSON**.

Các nguyên tắc (ràng buộc) của REST:

| Nguyên tắc | Hiểu đơn giản |
| --- | --- |
| Client - Server | Tách phần giao diện (client) và phần xử lý dữ liệu (server) |
| **Stateless** | Mỗi request tự mang đủ thông tin, server **không nhớ** request trước |
| Cacheable | Response có thể ghi rõ cho phép lưu tạm (cache) hay không |
| Uniform Interface | Cách gọi thống nhất: URL + method + status code theo quy ước chung |
| Layered System | Giữa client và server có thể có nhiều lớp (proxy, load balancer) mà client không biết |

## Hình ảnh: State Transfer

Chữ **State Transfer** (chuyển trạng thái) có thể hiểu qua hình sau. Server giữ **tài nguyên thật** (Actual Resources). Client không lấy bản gốc mà nhận về một **bản đại diện** (representation) của tài nguyên, ví dụ JSON, rồi giữ bản đó ở phía mình:

![State Transfer: client gửi request, server trả response chứa representation của tài nguyên](../images/rest-state-transfer.png)

Ghi nhớ tên gọi **RE**presentational **S**tate **T**ransfer:
- **Representational**: dữ liệu được biểu diễn dưới dạng đại diện (thường là JSON).
- **State**: trạng thái, tức dữ liệu của tài nguyên.
- **Transfer**: chuyển trạng thái đó qua lại giữa client và server bằng HTTP.

> [!NOTE]
> REST do **Roy Fielding** đề xuất. Đọc thêm bài tiếng Việt của 200Lab: [REST API là gì? Cách thiết kế RESTful API](https://200lab.io/blog/rest-api-la-gi).

> [!TIP]
> Trong dự án này, **stateless** thể hiện ở chỗ: handler chỉ dùng dữ liệu trong request (`c.Param`, `c.ShouldBind`) và database, không lưu gì trong biến toàn cục giữa hai request.

---

# III. Cấu tạo của HTTP request và response

## Request

```text
POST /api/v1/items HTTP/1.1          <- dòng đầu: METHOD + ĐƯỜNG DẪN
Host: localhost:8080                 <- headers: thông tin kèm theo
Content-Type: application/json

{"title":"Học Golang"}               <- body: dữ liệu gửi lên (không phải request nào cũng có)
```

## Response

```text
HTTP/1.1 200 OK                      <- STATUS CODE + lý do
Content-Type: application/json       <- headers

{"data":{"id":10,"title":"Học Golang"}}   <- body
```

| Thành phần | Vai trò |
| --- | --- |
| **Method** | Muốn làm gì (lấy, tạo, sửa, xóa) |
| **URL / Path** | Làm với tài nguyên nào |
| **Header** | Thông tin phụ: kiểu dữ liệu (`Content-Type`), xác thực (`Authorization`)... |
| **Body** | Dữ liệu chính, thường là JSON |
| **Status code** | Kết quả xử lý, **nằm ở dòng đầu của response** |

> [!NOTE]
> **Status code** cho máy đọc (client dựa vào nó để biết thành công hay thất bại). **Message** trong body là để hiển thị cho người dùng. Hai thứ này khác nhau và cần có đủ cả hai.

## JSON là gì?

**JSON** là định dạng văn bản để trao đổi dữ liệu, gồm cặp `"khóa": giá trị`:

```json
{
  "id": 10,
  "title": "Học Golang",
  "done": false,
  "tags": ["go", "api"],
  "image": null
}
```

Trong Go, struct được chuyển qua lại với JSON nhờ **struct tag** (bài 3 sẽ dùng):

```go
type TodoItem struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}
```

---

# IV. HTTP method: nói cho server biết ta muốn làm gì

| Method | Việc làm | Ví dụ trong dự án | Có body? |
| --- | --- | --- | --- |
| `GET` | **Lấy** dữ liệu | `GET /api/v1/items` hoặc `GET /api/v1/items/5` | Không |
| `POST` | **Tạo** mới | `POST /api/v1/items` | Có |
| `PATCH` | **Sửa một phần** | `PATCH /api/v1/items/5` (chỉ gửi trường cần đổi) | Có |
| `PUT` | **Thay thế toàn bộ** | (dự án chưa dùng) | Có |
| `DELETE` | **Xóa** | `DELETE /api/v1/items/5` | Không |

Bốn thao tác cơ bản trên dữ liệu gọi là **CRUD**: **C**reate (tạo), **R**ead (đọc), **U**pdate (sửa), **D**elete (xóa).

Hai tính chất quan trọng của method:

| Method | An toàn (safe)? | Idempotent? |
| --- | --- | --- |
| `GET` | Có (không làm thay đổi dữ liệu) | Có |
| `POST` | Không | **Không** (gọi 2 lần tạo ra 2 bản ghi) |
| `PUT` | Không | Có |
| `PATCH` | Không | Không đảm bảo |
| `DELETE` | Không | Có (xóa 2 lần, kết quả cuối vẫn là "đã xóa") |

> [!NOTE]
> **Idempotent** nghĩa là gọi một request 1 lần hay nhiều lần liên tiếp thì **trạng thái cuối cùng của server như nhau**.

---

# V. Status code: kết quả xử lý

| Nhóm | Ý nghĩa | Mã hay gặp |
| --- | --- | --- |
| `2xx` | Thành công | `200 OK`, `201 Created` |
| `4xx` | **Lỗi do client** (gửi sai) | `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found` |
| `5xx` | **Lỗi do server** (code hoặc hệ thống hỏng) | `500 Internal Server Error` |

Cách nhớ: `4xx` = "bạn sai rồi, sửa request đi", `5xx` = "tôi sai rồi, đừng gửi lại cũng vô ích".

> [!NOTE]
> Chuẩn REST khuyến khích trả `201 Created` khi tạo mới thành công. Để đơn giản, API trong khóa học này trả `200 OK` cho mọi thao tác thành công. Bạn có thể nâng cấp lên `201` như một bài tập.

---

# VI. Quy tắc đặt tên URL

| Nên | Không nên | Lý do |
| --- | --- | --- |
| `GET /items` | `GET /getItems` | URL là **danh từ** (tài nguyên); hành động đã có method lo |
| `/items` | `/item` | Dùng **số nhiều** cho tập tài nguyên |
| `/items/5` | `/items?id=5` (để lấy 1 phần tử) | Định danh tài nguyên nằm ngay **trong đường dẫn** |
| `/items?status=Doing&page=2` | `/items/Doing/page/2` | **Lọc và phân trang** dùng query string |
| `/api/v1/items` | `/items` | Có tiền tố `/api` và **phiên bản** `v1` để sau này nâng cấp mà không làm hỏng client cũ |

Gọi theo thuật ngữ của Gin:

```text
/api/v1/items/:id      ->  :id là "path parameter", lấy bằng c.Param("id")
/api/v1/items?page=1   ->  page là "query string", gắn vào struct bằng c.ShouldBind
```

---

# VII. Bảng API của dự án

| Thao tác | Method + URL | Body gửi lên | Thành công | Thất bại thường gặp |
| --- | --- | --- | --- | --- |
| Tạo item | `POST /api/v1/items` | `{"title": "...", "description": "..."}` | `200` + item vừa tạo | `400` thiếu title |
| Danh sách | `GET /api/v1/items?page=1&limit=3&status=Doing` | không | `200` + mảng item + thông tin phân trang | `400` tham số sai kiểu |
| Chi tiết | `GET /api/v1/items/:id` | không | `200` + 1 item | `400` id không phải số, không tìm thấy |
| Sửa | `PATCH /api/v1/items/:id` | `{"title": "...", "status": "Done"}` | `200` + `true` | `400` |
| Xóa | `DELETE /api/v1/items/:id` | không | `200` + `true` | `400` |

> [!NOTE]
> Dự án dùng **xóa mềm (soft delete)**: "xóa" chỉ đổi cột `status` thành `Deleted`, dữ liệu vẫn còn trong database. Vì vậy API danh sách luôn lọc bỏ `Deleted`.

---

# VIII. Thử ngay

Server của bài 1 đang chạy (`go run main.go`). Gửi thử và quan sát từng phần của response:

```bash
curl -i http://localhost:8080/ping
```

```bash
curl -i http://localhost:8080/khong-co-route
```

Trả lời: dòng status của hai lệnh trên là gì? Vì sao lệnh thứ hai ra `404`?

---

# Câu hỏi kiểm tra

1. REST khác RESTful API ở điểm nào?
2. Gọi `POST /api/v1/items` hai lần liên tiếp thì database thay đổi thế nào? Gọi `DELETE /api/v1/items/5` hai lần thì sao?
3. Client gửi `GET /api/v1/items/abc` (id không phải số). Nên trả status code nhóm `4xx` hay `5xx`? Vì sao?
4. Vì sao URL là `/items` mà không phải `/getItems`?
5. "Stateless" nghĩa là gì?

---

# Nguồn tham khảo

- Roy Fielding, *Architectural Styles and the Design of Network-based Software Architectures* (2000), chương 5 "Representational State Transfer (REST)": https://ics.uci.edu/~fielding/pubs/dissertation/rest_arch_style.htm
- MDN — HTTP request methods: https://developer.mozilla.org/en-US/docs/Web/HTTP/Methods
- MDN — HTTP response status codes: https://developer.mozilla.org/en-US/docs/Web/HTTP/Status
- MDN — An overview of HTTP: https://developer.mozilla.org/en-US/docs/Web/HTTP/Overview
- MDN — Idempotent: https://developer.mozilla.org/en-US/docs/Glossary/Idempotent
- RFC 9110 — HTTP Semantics: https://www.rfc-editor.org/rfc/rfc9110
- JSON: https://www.json.org/json-vi.html

**Bài trước:** [Bài 1. Cài đặt môi trường](../01-setup/01-setupProjectAndMySQL.md)
