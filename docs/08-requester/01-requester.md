# Bài 8. Requester: ai đang gọi API?

## Mục tiêu bài học

- Hiểu `Requester` là gì và vì sao nó là một interface.
- Theo được đường đi của người dùng từ token đến database.
- Dùng `Requester` để gán chủ sở hữu, lọc dữ liệu và phân quyền.

**Nên đọc trước:** [Bài 7.2. Middleware xác thực](../07-authentication/02-authorizeRequester.md).

---

## I. Requester là gì?

Requester là **người đang thực hiện request**. Định nghĩa nằm trong `common/const.go`:

```go
type Requester interface {
	GetUserId() int
	GetEmail() string
	GetRole() string
}
```

Struct `User` trong `module/user/model/user.go` có đủ 3 method này, nên `*User` là một `Requester`. Go không cần từ khóa `implements`.

Vì sao dùng interface? Module `item` chỉ cần biết id, email và role. Nó không phải import module `user`.

## II. Đường đi của Requester

```mermaid
flowchart TD
    A["Request + token"] --> B["RequiredAuth"]
    B --> C["c.Set user"]
    C --> D["Handler"]
    D --> E["Biz"]
    E --> F["Storage"]
```

### Bước 1: middleware lưu user

`middleware/authorize.go` kiểm tra token, tìm user trong DB, rồi lưu vào Gin context:

```go
c.Set(common.CurrentUser, user)
c.Next()
```

### Bước 2: route phải gắn middleware

Trong `main.go`, cả nhóm `/items` đi qua middleware:

```go
items := v1.Group("/items", middlewareAuth)
```

### Bước 3: handler lấy ra

```go
requester := c.MustGet(common.CurrentUser).(common.Requester)
```

> [!WARNING]
> `c.MustGet` sẽ panic nếu key không tồn tại. Chỉ dùng nó trên route đã gắn `RequiredAuth`.

## III. Ba cách dùng trong project

### 1. Gán chủ sở hữu khi tạo item

`create_new_item_handler.go`:

```go
itemData.UserId = requester.GetUserId()
```

`TodoItemCreation.UserId` có tag `json:"-"`, nên client không thể tự gửi `user_id` để giả làm người khác.

### 2. Chỉ lấy item của mình (`GET /api/v1/items/me`)

Tầng `biz` đưa requester vào `context.Context`:

```go
ctxStore := context.WithValue(ctx, common.CurrentUser, biz.requester)
data, err := biz.store.GetMyListItem(ctxStore, filter, paging)
```

Tầng `storage` lấy ra và lọc (`get_my_list.go`):

```go
requester := ctx.Value(common.CurrentUser).(common.Requester)
db = db.Where("user_id = ?", requester.GetUserId())
```

`c.Set` và `context.WithValue` là **hai nơi lưu khác nhau**. `c.Set` dùng trong Gin, còn `context.WithValue` dùng để truyền xuống `storage`.

### 3. Phân quyền khi sửa item

`update_item_by_id.go`:

```go
isOwner := biz.requester.GetUserId() == data.UserId

if !isOwner && !common.IsAdmin(biz.requester) {
	return common.ErrNoPermission(errors.New("no permission"))
}
```

`IsAdmin` trả về `true` với role `admin` hoặc `mod`.

## IV. Chỗ còn thiếu

API **xóa** item (`delete_item_by_id.go`) chưa nhận `Requester`. Hiện tại user nào đã đăng nhập cũng xóa được item của người khác. Cách sửa: kiểm tra chủ sở hữu giống phần update.

## Câu hỏi kiểm tra

1. Vì sao `Requester` là interface mà không phải struct `User`?
2. Điều gì xảy ra nếu gọi `c.MustGet` trên route không có middleware?
3. Vì sao `UserId` khi tạo item có tag `json:"-"`?
