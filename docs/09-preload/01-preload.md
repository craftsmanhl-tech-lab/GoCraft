# Bài 9. Preload: lấy item kèm chủ sở hữu

## Mục tiêu bài học

- Hiểu `Preload` của GORM làm gì.
- Khai báo quan hệ giữa `todo_items` và `users`.
- Trả về `owner` trong API danh sách item mà không lộ mật khẩu.

**Nên đọc trước:** [Bài 8. Requester](../08-requester/01-requester.md).

---

## I. Vấn đề

Bảng `todo_items` chỉ có `user_id`. Client muốn biết **tên** người tạo item.

Nếu lặp qua từng item rồi query user, 5 item sẽ cần thêm 5 query. Đây là lỗi **N+1 query**. `Preload` chỉ cần **một** query cho tất cả user.

## II. Bốn bước

Database cần có cột `todo_items.user_id` (`db/add_user_id_to_todo_items.sql`) và cột `users.status`.

### Bước 1: tạo struct chỉ chứa thông tin công khai

`common/simple_user.go`:

```go
type SimpleUser struct {
	SQLModel
	LastName  string `json:"last_name" gorm:"column:last_name;"`
	FirstName string `json:"first_name" gorm:"column:first_name;"`
	Status    int    `json:"status" gorm:"column:status;"`
}

func (SimpleUser) TableName() string {
	return "users"
}
```

Struct này không có `Password` và `Salt`, nên chúng không thể lọt ra JSON.

### Bước 2: khai báo quan hệ

`module/item/model/item.go`:

```go
Owner *common.SimpleUser `json:"owner" gorm:"foreignKey:UserId;"`
```

`foreignKey:UserId` là **tên field Go** trong `TodoItem`, dùng để nối với `Id` của `SimpleUser`.

### Bước 3: biz yêu cầu load `Owner`

`module/item/biz/list_item.go`:

```go
data, err := biz.store.ListItem(ctxStore, filter, paging, "Owner")
```

`"Owner"` là tên field trong struct, không phải tên bảng.

### Bước 4: storage gọi Preload

`module/item/storage/list.go`:

```go
for i := range moreKeys {
	db = db.Preload(moreKeys[i])
}
```

Đoạn này đặt **sau** query `Count` và **trước** `Find`.

## III. GORM chạy gì?

GORM lấy item trước, gom các `user_id`, rồi query user một lần:

```sql
SELECT * FROM `todo_items` WHERE status <> 'Deleted' ORDER BY id desc LIMIT 5;
SELECT * FROM `users` WHERE `users`.`id` IN (11, 3);
```

Sau đó GORM tự gắn từng user vào `Owner` của item tương ứng.

## IV. Che ID thật

Handler gọi `Mask()` trước khi trả về:

```go
for i := range result {
	result[i].Mask()
}
```

`TodoItem.Mask()` gọi luôn `Owner.Mask()` nếu `Owner` khác `nil`. Item cũ có `user_id` là `NULL` sẽ có `"owner": null`.

> [!NOTE]
> ID đã mask chỉ là mã hóa base58, giải ngược được. Nó không thay cho việc kiểm tra quyền.

## V. Lỗi đã gặp

```text
Error 1146 (42S02): Table 'todo_db.simple_users' doesn't exist
```

Nguyên nhân: viết `TableNames()` thay vì `TableName()`. GORM không thấy method đúng tên nên tự đoán bảng là `simple_users`.

## VI. Chỗ còn thiếu

- Chỉ `GET /api/v1/items` có Preload và Mask. `GET /items/:id` và `GET /items/me` trả `"owner": null` và `"id": null`.
- `/items/:id` vẫn nhận ID số, trong khi danh sách chỉ trả ID đã mask.

## Câu hỏi kiểm tra

1. N+1 query là gì?
2. Vì sao dùng `SimpleUser` thay vì `User`?
3. Điều gì xảy ra nếu quên method `TableName()`?

## Nguồn tham khảo

- GORM Preload: https://gorm.io/docs/preload.html
