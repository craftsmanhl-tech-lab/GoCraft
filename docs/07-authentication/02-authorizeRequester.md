# Bài 7.2. Middleware xác thực, `Requester` và phân quyền

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Phân biệt được **authentication** (bạn là ai?) và **authorization** (bạn được làm gì?).
- Đọc hiểu từng bước của middleware `RequiredAuth`.
- Lấy được người đang gọi API (`Requester`) trong handler và truyền xuống tầng `biz`.
- Viết được luật "chỉ chủ sở hữu hoặc admin/mod mới được sửa item".
- Tránh được lỗi panic do ép kiểu sai khi lấy dữ liệu từ `context`.

**Nên đọc trước:** [Bài 5. Middleware](../05-middleware/01-panicRecoverMiddleware.md) và [Bài 7.1. Authentication, JWT](./01-authentication.md).

---

# I. Hai câu hỏi khác nhau

| | Authentication (xác thực) | Authorization (phân quyền) |
| --- | --- | --- |
| Câu hỏi | Bạn là ai? | Bạn có được làm việc này không? |
| Cần biết | Token | Người gọi **và** dữ liệu bị tác động |
| Nằm ở đâu | `middleware/authorize.go` | `module/item/biz/update_item_by_id.go` |
| Ví dụ lỗi | Thiếu token, token sai | Sửa item của người khác |

> [!NOTE]
> File tên là `authorize.go` nhưng việc chính của nó là **xác thực**. Phân quyền theo từng item nằm ở tầng `biz`, vì phải đọc item từ DB mới biết ai là chủ.

---

# II. Toàn cảnh: một request `PATCH /items/15`

```mermaid
flowchart TD
    A["Client gửi Bearer token"] --> B["RequiredAuth"]
    B -->|"token sai"| X["Recover trả lỗi JSON"]
    B -->|"hợp lệ"| C["c.Set current_user"]
    C --> D["Handler: MustGet"]
    D --> E["Biz: kiểm tra quyền"]
    E -->|"không có quyền"| Y["Trả lỗi no permission"]
    E -->|"được phép"| F["Storage: UPDATE"]
```

---

# III. Bước 1: Login để lấy token

`POST /api/v1/login` tìm user theo email, so sánh mật khẩu đã băm, rồi tạo JWT. Payload của token chỉ có `user_id` và `role` (`module/user/biz/login.go`):

```go
payload := &common.TokenPayload{
	UId:   user.Id,
	URole: user.Role.String(),
}

accessToken, err := business.tokenProvider.Generate(payload, business.expiry)
```

Các request sau gửi token trong header, đúng dạng `Bearer`, một dấu cách, rồi token:

```text
Authorization: Bearer eyJhbGciOiJ...
```

---

# IV. Bước 2: Middleware `RequiredAuth`

Code trong `middleware/authorize.go` (đã lược comment):

```go
func RequiredAuth(authStore AuthenStore, tokenProvider tokenprovider.Provider) func(c *gin.Context) {
	return func(c *gin.Context) {
		// 1. Lấy token từ header
		token, err := extractTokenFromHeaderString(c.GetHeader("Authorization"))
		if err != nil {
			panic(err)
		}

		// 2. Kiểm tra chữ ký và hạn dùng, lấy payload
		payload, err := tokenProvider.Validate(token)
		if err != nil {
			panic(err)
		}

		// 3. Tìm user trong DB
		user, err := authStore.FindUser(c.Request.Context(), map[string]interface{}{"id": payload.UserId()})
		if err != nil {
			panic(err)
		}

		// 4. Chặn user bị khóa
		if user.Status == 0 {
			panic(common.ErrNoPermission(errors.New("user has been deleted or banned")))
		}

		// 5. Cất user vào gin.Context rồi đi tiếp
		c.Set(common.CurrentUser, user)
		c.Next()
	}
}
```

## 1. Token đã hợp lệ, sao còn phải hỏi DB?

Token là "ảnh chụp" lúc login và ở dự án này sống 30 ngày. Trong thời gian đó user có thể bị khóa hoặc bị đổi `role`. Đọc DB ở mỗi request giúp ta luôn có dữ liệu mới nhất. Cái giá phải trả là thêm một câu query cho mỗi request.

Vì vậy quyền được xét theo `role` **trong DB**, không phải `role` trong token.

## 2. Vì sao `panic` mà server không sập?

Middleware `Recover()` ở Bài 5 bọc bên ngoài. Nó bắt panic, thấy đó là `*common.AppError` thì trả JSON lỗi. Panic cũng cắt ngang luồng, nên `c.Next()` và handler **không chạy**.

Nếu không muốn dùng `panic`, cách tương đương là:

```go
c.AbortWithStatusJSON(appErr.StatusCode, appErr)
return
```

Phải có cả `Abort...` lẫn `return`: `Abort` chặn các handler phía sau, `return` dừng chính hàm middleware.

## 3. Gắn middleware vào route

Trong `main.go`:

```go
middlewareAuth := middleware.RequiredAuth(authStore, tokenProvider)

v1.POST("/login", ginuser.Login(db, tokenProvider))   // công khai
v1.GET("/profile", middlewareAuth, ginuser.Profile()) // bảo vệ 1 route

items := v1.Group("/items", middlewareAuth)           // bảo vệ cả nhóm
```

`/login` và `/register` không được gắn middleware: người dùng chưa có token thì không thể đòi token.

---

# V. Bước 3: `Requester` là gì?

`Requester` là **người đang thực hiện request**. Nó là một interface trong `common/const.go`:

```go
type Requester interface {
	GetUserId() int
	GetEmail() string
	GetRole() string
}
```

`*model.User` có đủ 3 hàm này nên **tự động** thỏa mãn interface, không cần khai báo `implements`:

```go
func (u *User) GetUserId() int   { return u.Id }
func (u *User) GetEmail() string { return u.Email }
func (u *User) GetRole() string  { return u.Role.String() }
```

**Vì sao không dùng thẳng `model.User`?** Để module `item` không phụ thuộc module `user`. Module `item` chỉ cần biết id và role của người gọi, không cần biết mật khẩu hay salt. Khi viết test cũng dễ tạo một `Requester` giả.

> [!WARNING]
> Receiver là con trỏ (`u *User`), nên chỉ `*User` mới là `Requester`, còn `User` thì không. `FindUser` trả về `*model.User` nên `c.Set` đang cất đúng kiểu.

---

# VI. Bước 4: Lấy `Requester` trong handler

```go
requester := c.MustGet(common.CurrentUser).(common.Requester)
```

Dòng này làm hai việc:

1. `c.MustGet(key)` lấy giá trị mà middleware đã `c.Set`. Kết quả có kiểu `any`. Không có key thì **panic**.
2. `.(common.Requester)` là **type assertion**: khẳng định giá trị bên trong là một `Requester`. Sai kiểu thì **panic**.

`MustGet` hợp lý ở đây: nếu thiếu key nghĩa là lập trình viên quên gắn `middlewareAuth`, đó là lỗi code chứ không phải lỗi của client.

## Dùng khi tạo item

```go
requester := c.MustGet(common.CurrentUser).(common.Requester)
itemData.UserId = requester.GetUserId()
```

Phải gán **sau** `ShouldBind`, và lấy id từ token. Đừng bao giờ tin `user_id` do client gửi lên: họ có thể ghi id của người khác.

---

# VII. Bước 5: Phân quyền ở tầng `biz`

Handler truyền `requester` vào constructor:

```go
business := biz.NewUpdateItemBiz(store, requester)
```

Tầng `biz` đọc item rồi so sánh (`module/item/biz/update_item_by_id.go`):

```go
isOwner := biz.requester.GetUserId() == data.UserId

if !isOwner && !common.IsAdmin(biz.requester) {
	return common.ErrNoPermission(errors.New("no permission"))
}
```

`common.IsAdmin` trả `true` với cả `admin` và `mod`. Kết quả:

| Người gọi | Là chủ item? | Được sửa? |
| --- | --- | --- |
| `user` | Có | ✓ |
| `user` | Không | ✗ |
| `shipper` | Không | ✗ |
| `admin`, `mod` | Không cần | ✓ |

Item cũ có `user_id` là `NULL`, Go đọc thành `0`. Không user nào có id `0`, nên chỉ admin/mod sửa được.

**Vì sao đặt ở `biz` mà không đặt ở handler?** Đây là luật nghiệp vụ. Nếu sau này có thêm gRPC hay cron job gọi cùng `biz`, luật vẫn được áp dụng.

---

# VIII. Hai loại context, đừng nhầm

| | `*gin.Context` (`c`) | `context.Context` (`ctx`) |
| --- | --- | --- |
| Cất | `c.Set(key, v)` | `context.WithValue(ctx, key, v)` |
| Lấy | `c.MustGet(key)` | `ctx.Value(key)` |
| Dùng ở | middleware, handler | `biz`, `storage` |

Giá trị cất bằng `c.Set` **không** tự có trong `c.Request.Context()`. Muốn tầng `storage` đọc được thì phải tự đặt vào, như `module/item/biz/list_item.go`:

```go
ctxStore := context.WithValue(ctx, common.CurrentUser, biz.requester)
data, err := biz.store.ListItem(ctxStore, filter, paging)
```

Rồi `storage` lấy ra:

```go
requester := ctx.Value(common.CurrentUser).(common.Requester)
db = db.Where("user_id = ?", requester.GetUserId())
```

## Lỗi thật đã gặp trong dự án

Ban đầu `list_item.go` viết như sau:

```go
// SAI: cất vào một int
ctxStore := context.WithValue(ctx, common.CurrentUser, biz.requester.GetUserId())
```

`storage` lại ép kiểu sang `common.Requester`, mà `int` không có hàm `GetUserId()`, nên chương trình panic. Trình biên dịch **không báo lỗi**, vì `WithValue` nhận mọi kiểu.

**Bài học:** cất kiểu gì thì lấy ra đúng kiểu đó. Muốn an toàn, dùng dạng hai giá trị để không panic:

```go
requester, ok := ctx.Value(common.CurrentUser).(common.Requester)
if !ok {
	return nil, common.ErrNoPermission(errors.New("missing requester"))
}
```

---

# IX. Chạy thử

**1. Login** (tài khoản mẫu trong `db/users.sql`, chỉ dùng khi học):

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"email": "user1@example.com", "password": "123456"}'
```

Chép giá trị `data.token` vào biến:

```bash
TOKEN='dán token vào đây'
```

**2. Xem mình là ai:**

```bash
curl http://localhost:8080/api/v1/profile -H "Authorization: Bearer $TOKEN"
```

**3. Sửa một item** (đổi `15` thành id bạn có):

```bash
curl -X PATCH http://localhost:8080/api/v1/items/15 \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"title": "Học phân quyền"}'
```

Các lỗi thường gặp:

| Tình huống | Thông báo | Nơi chặn |
| --- | --- | --- |
| Thiếu header hoặc thiếu chữ `Bearer` | `wrong authen header` | middleware |
| Token sai hoặc hết hạn | `invalid token provided` | middleware |
| User có `status = 0` | `You have no permission` | middleware |
| Sửa item của người khác | `no permission` | `biz` |

> [!WARNING]
> `db/users.sql` hiện chưa tạo cột `status`. Nếu DB của bạn thiếu cột này, `user.Status` luôn bằng `0` và **mọi** token đều bị từ chối. Thêm cột bằng lệnh:
>
> ```sql
> ALTER TABLE `users` ADD COLUMN `status` int NOT NULL DEFAULT 1;
> ```

> [!NOTE]
> Dự án đang trả mã `400` cho tất cả lỗi trên. Theo chuẩn HTTP, chưa xác thực nên là `401` và không đủ quyền nên là `403`.

---

# X. Những chỗ code hiện tại chưa kiểm tra quyền

Mọi route `/items` đều cần token, nhưng chỉ `PATCH` kiểm tra chủ sở hữu:

| API | Cần token | Kiểm tra chủ sở hữu |
| --- | --- | --- |
| `POST /items` | ✓ | Không cần, gán chủ là người gọi |
| `GET /items` | ✓ | ✗ (bộ lọc `user_id` đang bị comment) |
| `GET /items/:id` | ✓ | ✗ |
| `PATCH /items/:id` | ✓ | ✓ |
| `DELETE /items/:id` | ✓ | ✗ (ai đăng nhập cũng xóa được item của người khác) |

## Bài tập: bảo vệ `DELETE`

Làm giống `PATCH`:

1. Thêm field `requester common.Requester` vào `deleteItemBiz` và tham số vào `NewDeleteItemBiz`.
2. Trong `DeleteItemById`, kiểm tra `isOwner` và `IsAdmin` **trước** khi gọi `biz.store.DeleteItem`.
3. Trong handler, lấy `requester` bằng `c.MustGet` rồi truyền vào.
4. Thử bằng 3 tài khoản: chủ item, user khác, admin.

---

# Câu hỏi kiểm tra

1. Authentication và authorization khác nhau thế nào? Mỗi cái nằm ở file nào?
2. Token hợp lệ rồi, vì sao middleware vẫn query bảng `users`?
3. Vì sao `*model.User` dùng được như `common.Requester` dù không khai báo gì?
4. Điều gì xảy ra nếu gọi `c.MustGet(common.CurrentUser)` ở route không gắn `middlewareAuth`?
5. Vì sao không nên lấy `user_id` từ body khi tạo item?
6. Vì sao `context.WithValue(ctx, key, requester.GetUserId())` biên dịch được nhưng gây panic?

---

# Nguồn tham khảo

- Gin — Using middleware: https://gin-gonic.com/en/docs/middleware/using-middleware/
- Go — package `context`: https://pkg.go.dev/context
- Go Tour — Type assertions: https://go.dev/tour/methods/15
- Go Tour — Interfaces are implemented implicitly: https://go.dev/tour/methods/10
- MDN — 401 Unauthorized: https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/401
- MDN — 403 Forbidden: https://developer.mozilla.org/en-US/docs/Web/HTTP/Status/403

**Bài trước:** [Bài 7.1. Authentication](./01-authentication.md) | **Quay về:** [Mục lục](../README.md)
