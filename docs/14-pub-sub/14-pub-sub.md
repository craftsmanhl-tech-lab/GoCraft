# 14. Pub/Sub: tách việc cập nhật `liked_count` khỏi API like

## Vấn đề

Ở bài trước, `LikeItem` vừa ghi `user_like_items`, vừa tự cập nhật `liked_count`. Mỗi khi muốn làm thêm việc sau khi like (gửi thông báo, ghi thống kê...), ta lại phải sửa `biz`.

Với pub/sub, `biz` chỉ thông báo "có người vừa like" hoặc "vừa unlike". Ai quan tâm thì tự đăng ký nhận.

## Khái niệm

![Mô hình pub/sub](./image.png)

| Thành phần | Vai trò |
| --- | --- |
| Publisher | Gửi message vào một topic |
| Topic | Tên kênh để phân loại message |
| Broker | Trung gian nhận message và chuyển cho subscriber, hoạt động như một hàng đợi (event bus) |
| Subscriber | Đăng ký một topic và xử lý message nhận được |

Publisher và subscriber không biết nhau. Cả hai chỉ làm việc với broker.

Broker có hai cách giao message:

- **Push**: broker tự đẩy message cho subscriber. Code trong project dùng cách này.
- **Pull**: subscriber tự hỏi broker để lấy message khi sẵn sàng.

## Code trong project

| File | Nội dung |
| --- | --- |
| `pubsub/pubsub.go` | `Topic`, `Message`, interface `PubSub` |
| `pubsub/local_ps.go` | Broker chạy trong bộ nhớ (`localPubSub`) |
| `common/const.go` | `PluginPubSub`, `TopicUserLikedItem`, `TopicUserUnLikedItem` |
| `cmd/root.go` | Đăng ký plugin và khởi động engine |
| `module/userlikeitem/biz/user_like_item.go`, `user_unlike_item.go` | Publisher |
| `subscriber/engine.go` | Gắn các job vào topic |
| `subscriber/increase_like_count_when_user_like_item.go` | Job tăng `liked_count` |
| `subscriber/decrease_like_count_when_user_like_item.go` | Job giảm `liked_count` |
| `subscriber/push_notification_when_user_like_item.go` | Job thông báo (hiện chỉ ghi log user id) |

### Luồng khi like

```mermaid
flowchart TD
    A[POST like] --> B[INSERT like]
    B --> C[Publish]
    C --> D[Trả response]
    C -.-> E[messageQueue]
    E --> F[run]
    F --> G[engine]
    G --> H[liked_count + 1]
    G --> I[thông báo]
```

### Interface

```go
type PubSub interface {
	Publish(ctx context.Context, channel Topic, data *Message) error
	Subscribe(ctx context.Context, channel Topic) (ch <-chan *Message, close func())
}
```

`biz` và `subscriber` chỉ phụ thuộc interface này. Sau này đổi sang NATS hay Kafka thì viết một implementation mới.

### Broker trong bộ nhớ

`localPubSub` gồm:

- `messageQueue`: channel có buffer 10000, nơi `Publish` gửi message vào.
- `mapChannel`: mỗi topic giữ một danh sách channel của subscriber.
- `locker`: `sync.RWMutex` bảo vệ `mapChannel`.

`run()` đọc từng message trong hàng đợi rồi gửi cho **mọi** channel đã đăng ký topic đó:

```go
mess := <-ps.messageQueue

ps.locker.RLock()

if subs, ok := ps.mapChannel[mess.Channel()]; ok {
	for i := range subs {
		go func(c chan *Message) {
			defer common.Recovery()
			c <- mess
		}(subs[i])
	}
}

ps.locker.RUnlock()
```

### Đăng ký vào go-sdk

`localPubSub` implement `goservice.PrefixRunnable`, nên được đăng ký như một plugin:

```go
goservice.WithInitRunnable(pubsub.NewPubSub(common.PluginPubSub)),
```

`service.Init()` gọi `Run()`, và `Run()` khởi động vòng lặp `run()`. Nơi khác lấy broker ra bằng:

```go
ps := serviceCtx.MustGet(common.PluginPubSub).(pubsub.PubSub)
```

### Publisher

```go
if err := biz.store.Create(ctx, data); err != nil {
	return model.ErrCannotLikeItem(err)
}

if err := biz.ps.Publish(ctx, common.TopicUserLikedItem, pubsub.NewMessage(data)); err != nil {
	log.Println(err)
}
```

Unlike làm tương tự: xóa like xong thì publish vào `TopicUserUnLikedItem`:

```go
biz.ps.Publish(ctx, common.TopicUserUnLikedItem,
	pubsub.NewMessage(&model.Like{UserId: userId, ItemId: itemId}))
```

Chỉ publish sau khi ghi DB thành công. `Publish` lỗi thì request vẫn được tính là thành công.

### Subscriber là các job

Mỗi việc cần làm là một `subJob` gồm tên và hàm xử lý:

```go
type subJob struct {
	Title string
	Hld   func(ctx context.Context, message *pubsub.Message) error
}
```

Ví dụ job tăng số like:

```go
data := message.Data().(HasItemId)

return storage.NewSQLStore(db).IncreaseLikeCount(ctx, data.GetItemId())
```

`HasItemId` và `HasUserId` chỉ yêu cầu `GetItemId()`, `GetUserId()`, nên subscriber không cần import `model.Like`.

### Engine

`Start()` trong `subscriber/engine.go` là nơi duy nhất khai báo topic nào chạy job nào:

```go
engine.startSubTopic(
	common.TopicUserLikedItem,
	true,
	IncreaseLikeCountAfterUserLikeItem(engine.serviceCtx),
	PushNotificationAfterUserLikeItem(engine.serviceCtx),
)
engine.startSubTopic(
	common.TopicUserUnLikedItem,
	true,
	DecreaseLikeCountAfterUserUnLikeItem(engine.serviceCtx),
)
```

`startSubTopic` đăng ký topic một lần. Với mỗi message, nó bọc từng `subJob` thành một `asyncjob` rồi chạy cả nhóm. Job lỗi được thử lại sau 1, 2 và 4 giây.

Thêm việc mới sau khi like chỉ cần viết một job và thêm vào `Start()`, không sửa `biz`.

Trong `cmd/root.go`:

```go
_ = subscriber.NewEngine(service).Start()
```

## Chạy thử

Cần có cột `liked_count` (script `db/add_liked_count_to_todo_items.sql`, chạy một lần). Khởi động server rồi gọi `POST /api/v1/items/:id/like` hoặc `DELETE /api/v1/items/:id/unlike`. Khi like, log sẽ có các dòng:

```text
New message published: ...
Message dequeue: ...
running job for  Increase like count after user likes item ...
running job for  Push notification after user likes item ...
```

Hai dòng đầu có thể đổi thứ tự vì chúng chạy ở hai goroutine khác nhau.

## Giới hạn hiện tại

- Message chỉ nằm trong bộ nhớ. Server tắt là mất, và `liked_count` bị lệch.
- Chỉ hoạt động trong một tiến trình. Chạy nhiều instance thì cần broker bên ngoài.
- Hết lượt thử lại thì lỗi chỉ được ghi log. Khi đó các job phía sau trong nhóm không chạy.
- Phần chạy song song trong `asyncjob` đang bị comment, nên `true` chưa có tác dụng: các job chạy lần lượt.
- Một job đang chờ thử lại làm message sau của cùng topic phải chờ.
- Topic chưa có subscriber thì message bị bỏ.
- Thứ tự nhận message không được đảm bảo, vì mỗi lần gửi là một goroutine.
- Goroutine của engine không có `common.Recovery()`. Job bị panic (ví dụ `Data()` sai kiểu) làm sập cả server.
- Hàm unsubscribe đọc và sửa `mapChannel` ngoài lock, có thể gây crash khi nhiều goroutine cùng đăng ký hoặc hủy.
