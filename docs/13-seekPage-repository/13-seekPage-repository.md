# Bài 13: Các kỹ thuật phân trang (Pagination)

Ví dụ dùng stack của project: **Go + Gin + GORM + MySQL**, bảng `todo_items`.

> Các đoạn API request/response và code Go bên dưới là ví dụ minh họa thiết kế. Project hiện chỉ có phân trang `page` + `limit`.

## Phân trang là gì

Không trả toàn bộ dữ liệu một lần mà cắt thành từng trang nhỏ.

![Chia danh sách trái cây thành các trang, trang 2 được truy vấn](image.png)

Hình trên: danh sách sắp theo `Price`, mỗi trang 4 dòng. Trang 2 gồm dòng 5 đến 8.

![Sơ đồ so sánh Offset và Seek pagination](offset-vs-seek.png)

Bản chỉnh sửa được: [offset-vs-seek.excalidraw](offset-vs-seek.excalidraw), mở bằng [excalidraw.com](https://excalidraw.com).

**Quy tắc chung cho mọi kỹ thuật:** `ORDER BY` phải cho ra thứ tự duy nhất. Nếu cột sắp xếp có giá trị trùng (ví dụ `created_at`, `price`), thêm cột phụ duy nhất như `id`. Thiếu nó, dòng có thể lặp hoặc mất giữa hai trang.

---

## 1. Offset/Limit (phân trang theo số trang)

### Cách hoạt động

Client gửi `page` và `limit`. Server tính `offset = (page - 1) * limit`. Database đọc `offset + limit` dòng rồi **bỏ đi** `offset` dòng đầu.

### Ví dụ

```sql
-- page=3, limit=10
SELECT * FROM todo_items
WHERE status <> 'Deleted'
ORDER BY id DESC
LIMIT 10 OFFSET 20;

SELECT COUNT(*) FROM todo_items WHERE status <> 'Deleted';
```

```http
GET /api/v1/items?page=3&limit=10
```

```json
{
  "data": [{ "id": "<uid>", "title": "Learn Golang", "status": "Doing" }],
  "paging": { "page": 3, "limit": 10, "total": 95 }
}
```

Đây là cách `module/item/storage/list.go` đang làm:

```go
db.Order("id desc").
    Offset((paging.Page - 1) * paging.Limit).
    Limit(paging.Limit).
    Find(&result)
```

### Ưu điểm

- Dễ viết, dễ hiểu.
- Nhảy được đến trang bất kỳ.
- Hiển thị được tổng số trang.
- Đổi cột sắp xếp dễ dàng.

### Nhược điểm

- **Dữ liệu lớn:** trang càng sâu càng chậm. `OFFSET 1000000` phải đọc hơn 1 triệu dòng rồi vứt đi.
- `COUNT(*)` trên InnoDB cũng tốn kém khi bảng lớn.
- **Khi thêm dữ liệu:** dòng mới ở đầu đẩy mọi thứ xuống, trang sau **lặp lại** dòng cũ.
- **Khi xóa dữ liệu:** các dòng dồn lên, trang sau **bỏ sót** dòng.

```text
limit=3, sắp xếp id DESC

Đọc trang 1:          [9 8 7] 6 5 4
Thêm id=10:        10  9 8 [7 6 5] 4      -> 7 bị lặp
Hoặc xóa id=8:         9 7 6 [5 4 3]      -> 6 bị bỏ sót
```

### Khi nào dùng

Trang quản trị, bảng dữ liệu nhỏ đến vừa, giao diện cần nút số trang.

---

## 2. Keyset pagination (Seek method)

### Cách hoạt động

Không đếm số dòng cần bỏ. Client gửi giá trị khóa của **dòng cuối cùng** đã nhận. Database dùng index để nhảy thẳng đến vị trí đó.

### Ví dụ

Sắp theo `id` (khóa chính, đã có index):

```sql
SELECT * FROM todo_items
WHERE status <> 'Deleted' AND id < 21   -- 21 = id cuối của trang trước
ORDER BY id DESC
LIMIT 10;
```

Sắp theo `created_at`, dùng `id` để phá thế trùng:

```sql
CREATE INDEX todo_items_created_id_idx ON todo_items (created_at, id);

SELECT * FROM todo_items
WHERE status <> 'Deleted'
  AND (created_at < '2023-01-05 09:00:00'
       OR (created_at = '2023-01-05 09:00:00' AND id < 21))
ORDER BY created_at DESC, id DESC
LIMIT 10;
```

> Với MySQL nên viết dạng `OR` như trên. Dạng `(created_at, id) < (?, ?)` đúng kết quả nhưng optimizer thường không dùng index hiệu quả. Kiểm tra bằng `EXPLAIN`.

```http
GET /api/v1/items?limit=10&after_id=<uid>
```

```json
{
  "data": [{ "id": "<uid>", "title": "Learn Gin", "status": "Doing" }],
  "paging": { "limit": 10, "next_after_id": "<uid>", "has_more": true }
}
```

Trong repository (`afterID` là id thật, đã giải mã từ `<uid>` bằng `common.FromBase58`):

```go
if afterID > 0 {
    db = db.Where("id < ?", afterID)
}

// lấy dư 1 dòng để biết còn trang sau không, khỏi COUNT
if err := db.Order("id desc").Limit(limit + 1).Find(&result).Error; err != nil {
    return nil, common.ErrDB(err)
}

hasMore := len(result) > limit
if hasMore {
    result = result[:limit]
}
```

### Code seek trong project

`GET /api/v1/items` dùng seek khi có `cursor`, dùng offset khi không có.

`common/paging.go`: thêm 2 field cho cursor.

```go
type Paging struct {
	Page       int    `json:"page" form:"page"`
	Limit      int    `json:"limit" form:"limit"`
	Total      int64  `json:"total" form:"-"`
	FakeCursor string `json:"cursor" form:"cursor"` // client gửi lên
	NextCursor string `json:"next_cursor"`          // server trả về
}
```

`module/item/storage/list.go`, phần sau khi đã lọc và `Count`:

```go
// 1. Chọn điểm bắt đầu
if v := paging.FakeCursor; v != "" {
	uid, err := common.FromBase58(v) // giải mã id giả thành id thật
	if err != nil {
		return nil, common.ErrDB(err)
	}
	db = db.Where("id < ?", uid.GetLocalID()) // seek
} else {
	db = db.Offset((paging.Page - 1) * paging.Limit) // offset theo page
}

// 2. Query chung. Không gọi Offset ở đây, nếu không cursor vẫn bị bỏ dòng
if err := db.Select("*").Order("id desc").
	Limit(paging.Limit).
	Find(&result).Error; err != nil {
	return nil, common.ErrDB(err)
}

// 3. Mốc cho trang sau là id của dòng cuối
if len(result) > 0 {
	result[len(result)-1].Mask()
	paging.NextCursor = result[len(result)-1].FakeId.String()
}
```

Quy tắc của style này:

- Cột trong `WHERE` phải khớp cột trong `ORDER BY`: `id < ?` đi với `id desc`.
- Client chỉ thấy id đã mã hóa. Lấy `next_cursor` của response làm `cursor` của request sau.
- Dừng khi `next_cursor` rỗng.

Chạy thử với 6 item, `limit=3` (gọi hàm `ListItem` vào DB local):

| Request | `cursor` | id trả về | `next_cursor` |
|---|---|---|---|
| 1 | rỗng | 15, 14, 5 | id 5 |
| 2 | id 5 | 4, 3, 2 | id 2 |
| 3 | id 2 | không có | rỗng |

Kết quả test API của request 3, gửi `cursor` của id cuối cùng:

![Test API: hết dữ liệu, data rỗng và next_cursor rỗng](image%20copy%202.png)

- `data` rỗng và `next_cursor` rỗng: đã đến trang cuối, client dừng.
- `total` vẫn là 6 vì đếm toàn bộ item, không phụ thuộc cursor.
- `limit` là 1 vì request không gửi `limit`.

Lỗi hay gặp khi gọi API:

- Gõ `cusor` thay vì `cursor`: server bỏ qua, response có `"cursor": ""`.
- Không gửi `limit`: `Process()` đặt `limit` bằng 1.

### Ưu điểm

- **Dữ liệu lớn:** có index phù hợp thì trang 1 và trang 10.000 nhanh gần như nhau.
- **Thêm/xóa dữ liệu:** không lặp, không sót các dòng chưa đọc, vì mốc là giá trị chứ không phải vị trí.
- Không cần `COUNT(*)`.

### Nhược điểm

- Không nhảy được đến trang bất kỳ.
- Không có tổng số trang.
- Mỗi kiểu sắp xếp cần index và điều kiện `WHERE` riêng.
- Cột sắp xếp bị **cập nhật** thì dòng có thể xuất hiện lại hoặc bị bỏ qua.
- Cột sắp xếp cho phép `NULL` phải xử lý riêng.

![Biểu đồ thời gian: OFFSET tăng mạnh theo số trang, Seek gần như phẳng](image%20copy.png)

Số liệu trong hình lấy từ nguồn tham khảo, không đo trên project này. Nó minh họa xu hướng: `OFFSET` tăng theo độ sâu, Seek tăng rất ít.

### Khi nào dùng

Bảng lớn, infinite scroll, feed, export hoặc duyệt toàn bộ dữ liệu theo lô.

---

## 3. Cursor-based pagination

### Cách hoạt động

Giống keyset ở tầng database. Khác ở tầng API: server đóng gói giá trị khóa thành một chuỗi **mờ (opaque)**. Client chỉ lưu và gửi lại, không cần hiểu bên trong.

> Từ "cursor" ở đây không phải `CURSOR` trong stored procedure của database.

### Ví dụ

```sql
-- cursor giải mã ra {"c":"2023-01-05T09:00:00Z","i":21}
SELECT * FROM todo_items
WHERE status <> 'Deleted'
  AND (created_at < '2023-01-05 09:00:00'
       OR (created_at = '2023-01-05 09:00:00' AND id < 21))
ORDER BY created_at DESC, id DESC
LIMIT 10;
```

```http
GET /api/v1/items?limit=10&cursor=eyJjIjoiMjAyMy0wMS0wNVQwOTowMDowMFoiLCJpIjoyMX0
```

```json
{
  "data": [{ "id": "<uid>", "title": "Learn GORM" }],
  "paging": { "limit": 10, "next_cursor": "<chuỗi cursor mới>" }
}
```

Mã hóa và giải mã bằng Go:

```go
type Cursor struct {
    CreatedAt time.Time `json:"c"`
    ID        int       `json:"i"`
}

func EncodeCursor(c Cursor) (string, error) {
    b, err := json.Marshal(c)
    return base64.RawURLEncoding.EncodeToString(b), err
}

func DecodeCursor(s string) (c Cursor, err error) {
    b, err := base64.RawURLEncoding.DecodeString(s)
    if err != nil {
        return c, err
    }
    err = json.Unmarshal(b, &c)
    return c, err
}
```

> **Cảnh báo bảo mật:** base64 **không phải** mã hóa bí mật. Ai cũng đọc và sửa được. Cursor trên để lộ id thật, trong khi project đang che id bằng `FakeId`. Nếu cần che, hãy mã hóa hoặc ký cursor (mục 4). Điều kiện phân quyền (`user_id`) luôn lấy từ token đăng nhập, không lấy từ cursor.

### Ưu và nhược điểm

- Hiệu năng và hành vi khi thêm/xóa: giống keyset.
- Đổi được cột sắp xếp bên trong mà không đổi tham số API (cursor cũ cần được từ chối hoặc hỗ trợ).
- Không nhảy trang, khó debug bằng mắt, phải validate cursor.

### Khi nào dùng

Public API, ứng dụng mobile, GraphQL (kiểu Relay connections).

---

## 4. Token-based pagination

### Cách hoạt động

Response trả `next_page_token`. Client gửi lại token đó. Token là khái niệm rộng hơn cursor, có hai kiểu:

- **Stateless:** token chứa vị trí và bộ lọc, được ký HMAC để chống sửa.
- **Stateful:** token là id ngẫu nhiên, server lưu trạng thái (vị trí, hoặc danh sách kết quả đã chụp) trong Redis có thời hạn.

Nhiều tài liệu dùng "cursor" và "token" như một. Khác biệt chính: token không bắt buộc dựa trên khóa sắp xếp. Bên trong có thể là keyset, offset, hoặc snapshot.

### Ví dụ

```sql
-- token chứa {"last_id":21,"status":"Doing"}
SELECT * FROM todo_items
WHERE status = 'Doing' AND id < 21
ORDER BY id DESC
LIMIT 10;
```

```http
GET /api/v1/items?page_size=10&page_token=<payload>.<signature>
```

```json
{
  "data": [{ "id": "<uid>", "title": "Learn Redis" }],
  "next_page_token": "<payload>.<signature>"
}
```

Ký và kiểm tra token:

```go
func sign(payload, secret []byte) []byte {
    m := hmac.New(sha256.New, secret)
    m.Write(payload)
    return m.Sum(nil)
}

// khi nhận token: so sánh bằng hmac.Equal, không dùng ==
ok := hmac.Equal(receivedSig, sign(payload, secret))
```

HMAC chống **sửa**, không chống **đọc**. Muốn giấu nội dung thì mã hóa (AES-GCM).

### Ưu điểm

- Server toàn quyền đổi cách phân trang.
- Gắn được bộ lọc và thời hạn vào token.
- Kiểu snapshot cho kết quả ổn định khi dữ liệu đang thay đổi.

### Nhược điểm

- Phức tạp hơn: quản lý secret, thời hạn, token hỏng.
- Stateful tốn bộ nhớ và cần store dùng chung giữa các instance.
- Hiệu năng và hành vi khi thêm/xóa **phụ thuộc cách làm bên trong**. Snapshot id: dòng mới không xuất hiện, dòng đã xóa làm trang bị thiếu.

### Khi nào dùng

API cho bên thứ ba, kết quả tìm kiếm tốn kém cần snapshot, nguồn dữ liệu không phải SQL.

---

## 5. Time-based pagination

### Cách hoạt động

Mốc phân trang là thời gian: `since`, `until`, `before`, `after`. Thực chất là keyset trên cột thời gian, hoặc lọc theo khoảng thời gian.

### Ví dụ

```sql
SELECT * FROM todo_items
WHERE created_at >= '2023-01-01' AND created_at < '2023-02-01'
ORDER BY created_at DESC, id DESC
LIMIT 50;
```

```http
GET /api/v1/items?since=2023-01-01T00:00:00Z&until=2023-02-01T00:00:00Z&limit=50
```

```json
{
  "data": [{ "id": "<uid>", "created_at": "2023-01-05T09:00:00Z" }],
  "paging": { "next_until": "2023-01-05T09:00:00Z", "next_before_id": "<uid>" }
}
```

### Ưu điểm

- Tự nhiên với log, sự kiện, lịch sử.
- Nhanh trên bảng lớn nếu có index `(created_at, id)`.
- Hợp với đồng bộ tăng dần và partition theo thời gian.

### Nhược điểm

- **Timestamp trùng:** `datetime` của bảng này chỉ chính xác đến giây. Chỉ dùng `created_at < ?` sẽ **mất** các dòng cùng giây. Phải kèm `id`.
- **Thêm trễ:** transaction commit muộn hoặc dữ liệu backfill có thời gian cũ sẽ bị bỏ sót.
- **Xóa:** không làm lệch trang. Client đồng bộ không biết dòng đã bị xóa, trừ khi dùng soft delete (`status = 'Deleted'`) và trả cả dòng đó theo `updated_at`.
- Lệch múi giờ dễ gây sai. Nên lưu và truyền UTC.

### Khi nào dùng

Log, lịch sử giao dịch, chat, API đồng bộ "lấy thay đổi từ lần trước".

---

## 6. Client-side và Server-side pagination

Hai mục này trả lời câu hỏi **cắt trang ở đâu**, không phải cắt bằng cách nào.

```mermaid
flowchart LR
    subgraph C[Client-side]
        A1[DB] -->|toàn bộ| A2[API] -->|toàn bộ| A3[Trình duyệt tự cắt trang]
    end
    subgraph S[Server-side]
        B1[DB cắt trang] -->|1 trang| B2[API] -->|1 trang| B3[Trình duyệt hiển thị]
    end
```

### Client-side

Client tải hết một lần rồi tự cắt.

```sql
SELECT * FROM todo_items WHERE status <> 'Deleted' ORDER BY id DESC;
```

```http
GET /api/v1/items/all
```

```json
{ "data": [{ "id": "<uid>" }, { "id": "<uid>" }] }
```

```js
const pageItems = allItems.slice((page - 1) * limit, page * limit);
```

- **Ưu:** chuyển trang tức thì, sort và filter tại chỗ, backend đơn giản.
- **Nhược:** lần tải đầu nặng, tốn RAM client. **Không dùng được với dữ liệu lớn.**
- **Thêm/xóa:** client giữ bản cũ đến khi tải lại.
- **Dùng khi:** danh sách nhỏ và ít đổi (vài trăm dòng), như danh mục, quốc gia.

### Server-side

Database chỉ trả đúng một trang, bằng một trong các kỹ thuật 1 đến 5.

```sql
SELECT * FROM todo_items
WHERE status <> 'Deleted'
ORDER BY id DESC
LIMIT 10 OFFSET 0;
```

```http
GET /api/v1/items?page=1&limit=10
```

```json
{ "data": [{ "id": "<uid>" }], "paging": { "page": 1, "limit": 10, "total": 95 } }
```

- **Ưu:** response nhỏ, mở rộng được, áp dụng phân quyền ở server.
- **Nhược:** mỗi lần chuyển trang là một request.
- **Thêm/xóa:** thấy dữ liệu mới, hành vi theo kỹ thuật đã chọn.
- **Dùng khi:** hầu hết backend thực tế.

> Server phải giới hạn `limit` tối đa. Project đang chặn ở 100 trong `common/paging.go`.

---

## Bảng so sánh

| Kỹ thuật | Nhảy trang | Trang sâu | Khi thêm/xóa | Độ phức tạp | Phù hợp |
|---|---|---|---|---|---|
| Offset/limit | Có | Chậm dần | Lặp hoặc sót | Thấp | Admin, dữ liệu nhỏ |
| Keyset (seek) | Không | Nhanh (cần index) | Ổn định | Trung bình | Bảng lớn, feed |
| Cursor | Không | Nhanh | Ổn định | Trung bình | Public API, mobile |
| Token | Không | Tùy cách làm | Tùy cách làm | Cao | API bên thứ ba, snapshot |
| Time-based | Theo thời gian | Nhanh (cần index) | Sót dòng thêm trễ | Trung bình | Log, đồng bộ |
| Client-side | Có | Không áp dụng | Dữ liệu cũ | Rất thấp | Danh sách nhỏ |
| Server-side | Tùy kỹ thuật | Tùy kỹ thuật | Tùy kỹ thuật | Tùy kỹ thuật | Mặc định |

## Khuyến nghị

```mermaid
flowchart TD
    A{Danh sách nhỏ, ít đổi?} -->|Có| B[Client-side]
    A -->|Không| C{Cần nhảy đến trang bất kỳ?}
    C -->|Có| D[Offset/limit]
    C -->|Không| E{Mốc là thời gian?}
    E -->|Có| F[Time-based kèm id]
    E -->|Không| G{API cho bên ngoài?}
    G -->|Có| H[Cursor hoặc token có ký]
    G -->|Không| I[Keyset]
```

Cho project này:

1. **`GET /api/v1/items`:** giữ offset/limit khi bảng còn nhỏ. Khi trang sâu bắt đầu chậm, chuyển sang keyset theo `id`. Không cần thêm index cho thứ tự này, khóa chính đã đủ. Nếu lọc `status` chọn ra rất ít dòng, kiểm tra lại bằng `EXPLAIN`.
2. **Danh sách người đã like:** hợp với cursor theo `(created_at, user_id)` và index `(item_id, created_at, user_id)`. Code hiện tại chỉ `Order("created_at desc")`, nên thêm `user_id desc` để thứ tự ổn định, kể cả khi vẫn dùng offset.
3. Đo trước khi đổi: chạy `EXPLAIN ANALYZE` với dữ liệu gần thực tế.

---

## Ví dụ từ các công ty lớn

![Cây quyết định chọn kiểu phân trang theo big tech](big-tech.png)

Bản chỉnh sửa được: [big-tech.excalidraw](big-tech.excalidraw).

| Mục trong bài | Ai dùng | Trường hợp dùng | Vì sao hợp |
|---|---|---|---|
| 1. Offset | GitHub REST | Danh sách issue của một repo, có page và link trang cuối | Người dùng cần nhảy đến trang bất kỳ |
| 2. Keyset | Stripe | Duyệt customer, charge bằng starting_after | Bản ghi mới liên tục thêm vào, mốc id không bị lệch |
| 2. Keyset | AWS DynamoDB | Query bảng lớn, đọc tiếp từ LastEvaluatedKey | Mỗi lần trả tối đa 1 MB, đi tiếp theo khóa |
| 3. Cursor | Slack | Danh sách channel, user, tin nhắn | Danh sách lớn và thay đổi, client không cần hiểu cursor |
| 3. Cursor | GitHub GraphQL | Lấy issue, PR theo first và after | Client chọn số dòng, server giữ quyền định dạng mốc |
| 4. Token | Google Drive | Liệt kê file bằng pageToken | API cho bên thứ ba, đổi bên trong không vỡ client |
| 5. Time / ID | X API v2 | Lấy bài mới hơn since_id, hoặc từ start_time | Đồng bộ tăng dần, chỉ lấy phần chưa có |

Cột "Vì sao hợp" là phân tích của bài này, không phải công bố của các công ty.

Đây là API công khai. Tài liệu của họ cho biết **giao diện** phân trang, không cho biết SQL chạy bên trong. Cột "Kỹ thuật" là cách xếp loại theo định nghĩa trong bài này.

| Kỹ thuật | Ai dùng | Tham số |
|---|---|---|
| Offset (số trang) | GitHub REST | `page`, `per_page` (thường tối đa 100), header `Link` |
| Keyset | Stripe | `starting_after` = id cuối, `has_more` |
| Keyset | AWS DynamoDB | `LastEvaluatedKey` → `ExclusiveStartKey` |
| Cursor | Slack | `cursor` → `next_cursor` |
| Cursor | GitHub GraphQL | `first`, `after` = `endCursor` |
| Token | Google (chuẩn AIP-158) | `page_token` → `next_page_token` |
| Token | X API v2 | `pagination_token` ← `next_token` |
| Time/ID-based | X API v2 | `start_time`, `since_id`, `until_id` |

Bài này chưa tra ví dụ client-side pagination nào từ các công ty lớn.

> Các id và token dưới đây là giả. Các request đều cần xác thực, trừ GitHub REST với repo công khai.

### Offset: GitHub REST

```http
GET https://api.github.com/repos/golang/go/issues?per_page=10&page=3
```

### Keyset: Stripe

```http
GET https://api.stripe.com/v1/customers?limit=10&starting_after=cus_ABC123
```

```json
{ "object": "list", "data": [{ "id": "cus_XYZ789" }], "has_more": true }
```

Mẫu này dễ áp dụng nhất cho project: `after_id` kèm `has_more`, giống mục 2.

### Cursor: Slack

```http
GET https://slack.com/api/conversations.list?limit=10&cursor=dGVhbTpDMDYxRkE1UEI=
```

```json
{ "ok": true, "channels": [], "response_metadata": { "next_cursor": "..." } }
```

### Cursor: GitHub GraphQL

```graphql
query {
  repository(owner: "golang", name: "go") {
    issues(first: 10, after: null) {
      nodes { title }
      pageInfo { endCursor hasNextPage }
    }
  }
}
```

### Token: Google Drive

```http
GET https://www.googleapis.com/drive/v3/files?pageSize=10&pageToken=TOKEN
```

### Time-based: X

```http
GET https://api.x.com/2/users/USER_ID/tweets?max_results=10&start_time=2026-01-01T00:00:00Z
```

### Nguồn

- [Stripe: Pagination](https://docs.stripe.com/api/pagination)
- [GitHub REST: Using pagination](https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api)
- [GitHub GraphQL: Using pagination](https://docs.github.com/en/graphql/guides/using-pagination-in-the-graphql-api)
- [Slack: Pagination](https://docs.slack.dev/apis/web-api/pagination)
- [Slack Engineering: Evolving API pagination](https://slack.engineering/evolving-api-pagination-at-slack/)
- [Google AIP-158](https://google.aip.dev/158)
- [X: Timelines](https://docs.x.com/x-api/posts/timelines/integrate)
- [AWS DynamoDB: Paginating query results](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.Pagination.html)
- [Shopify Engineering: Relative cursors](https://shopify.engineering/pagination-relative-cursors)

---

## Tầng Repository

`biz` không gọi `storage` trực tiếp nữa mà gọi `repository`. Repository ghép dữ liệu từ nhiều storage: ở đây là item và số like.

![Kiến trúc: handler, biz, repository và 2 storage](repository-architecture.png)

Bản chỉnh sửa được: [repository-architecture.excalidraw](repository-architecture.excalidraw).

| Tầng | File (trong `module/`) | Việc làm |
|---|---|---|
| Transport | `item/transport/ginitem/list_item_handler.go` | tạo storage, repository, biz |
| Biz | `item/biz/list_item.go` | luật nghiệp vụ, chỉ biết `ListItemRepository` |
| Repository | `item/repository/list_item.go` | lấy item rồi gắn số like |
| Storage | `item/storage/list.go` | query `todo_items`, seek hoặc offset |
| Storage | `userlikeitem/storage/list_user..go` | `GetItemLikes` đếm like |

Repository khai báo interface cho từng storage nó cần:

```go
type ListItemStorage interface {
	ListItem(ctx context.Context, filter *model.Filter,
		paging *common.Paging, moreKeys ...string) ([]model.TodoItem, error)
}

type ItemLikeStorage interface {
	GetItemLikes(ctx context.Context, ids []int) (map[int]int, error)
}
```

Phần ghép dữ liệu, sau khi đã có `data`:

```go
ids := make([]int, len(data))
for i := range ids {
	ids[i] = data[i].Id
}

likeUserMap, err := repo.likeStore.GetItemLikes(ctx, ids)
if err != nil {
	return data, nil // đếm like lỗi thì vẫn trả danh sách
}

for i := range data {
	data[i].LikeCount = likeUserMap[data[i].Id]
}
```

`LikeCount` khai báo trong `item/model/item.go` với `gorm:"-"` nên không phải cột trong bảng:

```go
LikeCount int `json:"liked_count" gorm:"-"`
```

`GetItemLikes` chỉ chạy một query cho cả trang, ví dụ:

![SQL đếm like theo item_id](image%20copy%203.png)

Phải có `as \`count\`` để khớp `gorm:"column:count"`. Thiếu nó thì `liked_count` luôn là 0.

Chạy thử với DB local, `limit=3`: item 15 có `liked_count` 2, item 14 và 5 có 0.

## Lưu số like vào cột `liked_count`

Đếm `user_like_items` mỗi lần lấy danh sách sẽ chậm dần khi bảng like lớn. Cách khác là lưu sẵn số like trong `todo_items.liked_count` và cập nhật mỗi khi like hoặc unlike.

### Thêm cột

Chạy script [add_liked_count_to_todo_items.sql](../../db/add_liked_count_to_todo_items.sql) một lần. Script thêm cột và tính số like cho dữ liệu cũ.

### Like và unlike

```mermaid
flowchart TD
    A[POST like] --> B[INSERT user_like_items]
    B --> C[Trả response]
    B -.goroutine.-> D[liked_count + 1]
```

Unlike làm tương tự: xóa dòng like rồi `liked_count - 1`.

`userlikeitem/biz/user_like_item.go`:

```go
if err := biz.store.Create(ctx, data); err != nil {
	return model.ErrCannotLikeItem(err)
}

go func() {
	defer common.Recovery()

	if err := biz.itemStore.IncreaseLikeCount(ctx, data.ItemId); err != nil {
		log.Println(err)
	}
}()
```

`item/storage/update.go` cộng ngay trong SQL, nên hai request cùng lúc không ghi đè nhau:

```go
db.Table(model.TodoItem{}.TableName()).Where("id = ?", id).
	Update("liked_count", gorm.Expr("liked_count + ?", 1))
```

`biz` chỉ biết interface `IncreaseItemStorage` (hoặc `DecreaseItemStorage`). Handler truyền storage của module `item` vào.

### Điểm cần lưu ý

- Like thành công dù cập nhật đếm bị lỗi. Lỗi chỉ được ghi log, nên `liked_count` có thể lệch.
- Server tắt trước khi goroutine chạy xong thì mất lần cập nhật đó.
- `ctx` của request bị hủy sau khi trả response. Hiện storage không dùng `ctx`; nếu thêm `WithContext(ctx)` thì phải truyền `context.WithoutCancel(ctx)`.
- API danh sách vẫn đếm từ `user_like_items`, chưa đọc cột `liked_count`.

### Đếm lại định kỳ

Khi số đếm bị lệch, một cron job có thể tính lại toàn bộ:

```sql
UPDATE todo_items ti
LEFT JOIN (
    SELECT item_id, COUNT(*) AS `count`
    FROM user_like_items
    GROUP BY item_id
) c ON c.item_id = ti.id
SET ti.liked_count = COALESCE(c.`count`, 0),
    ti.updated_at = ti.updated_at;
```

`LEFT JOIN` để item không còn like nào được đưa về 0. Lệnh `go run . demo` (`cmd/cron_demo.go`) mới chỉ kết nối DB, chưa chạy câu lệnh này.

## Phụ lục: Prompt tạo hình minh họa

Dựa trên hai hình tham khảo trong thư mục này. Copy nguyên khối vào công cụ tạo ảnh.

```text
A clean technical infographic web page preview, 16:9, white background,
flat vector style, shown inside a minimal browser window frame.

Title at the top: "Offset vs Seek Pagination".

Left panel: a two-column table "FruitName | Price" with 13 rows sorted by
price (Lemon 4, Banana 8, Mango 9, Cherry 11, Apricot 12, Raspberry 13,
Kiwi 14, Mandarin 19, Apple 20, Pineapple 22, Orange 24, Strawberry 26,
Coconut 34). Brackets group the rows into "1. Page" to "4. Page", four rows
per page. Rows 5-8 are highlighted in soft red.

Middle: a bold dashed arrow from "2. Page" to a small SQL result grid
containing Apricot 12, Raspberry 13, Kiwi 14, Mandarin 19.

Right panel: a line chart "Response time (ms)". X axis: page depth.
A red line with square markers labeled "OFFSET" rises steeply.
A green line with triangle markers labeled "Seek" stays almost flat.

Sharp readable labels, generous spacing, no 3D, no photos, no watermark.
```

Công cụ tạo ảnh hay viết sai chữ và số trong bảng. Cần kiểm tra lại trước khi dùng.
