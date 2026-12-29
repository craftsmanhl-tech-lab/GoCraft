# 14. Pub/Sub: tách việc cập nhật `liked_count` khỏi API like

## Vấn đề

Ở bài trước, `LikeItem` vừa ghi `user_like_items`, vừa tự cập nhật `liked_count`. Mỗi khi muốn làm thêm việc sau khi like (gửi thông báo, ghi thống kê...), ta lại phải sửa `biz`.

Với pub/sub, `biz` chỉ thông báo "có người vừa like". Ai quan tâm thì tự đăng ký nhận.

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
| `common/const.go` | `PluginPubSub`, `TopicUserLikedItem` |
| `cmd/root.go` | Đăng ký plugin và khởi động subscriber |
| `module/userlikeitem/biz/user_like_item.go` | Publisher |
| `subscriber/increase_like_count_when_user_like_item.go` | Subscriber |

### Luồng khi like

```mermaid
flowchart TD
    A[POST like] --> B[INSERT like]
    B --> C[Publish]
    C --> D[Trả response]
    C -.-> E[messageQueue]
    E --> F[run]
    F --> G[channel subscriber]
    G --> H[liked_count + 1]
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

Chỉ publish sau khi lưu like thành công. `Publish` lỗi thì like vẫn được tính là thành công.

### Subscriber

```go
c, _ := ps.Subscribe(ctx, common.TopicUserLikedItem)

go func() {
	defer common.Recovery()

	for msg := range c {
		data := msg.Data().(HasItemId)

		if err := storage.NewSQLStore(db).IncreaseLikeCount(ctx, data.GetItemId()); err != nil {
			log.Println(err)
		}
	}
}()
```

`HasItemId` chỉ yêu cầu `GetItemId() int`, nên subscriber không cần import `model.Like`.

Trong `cmd/root.go`:

```go
subscriber.IncreaseLikeCountAfterUserLikeItem(service, context.Background())
```

## Chạy thử

Cần có cột `liked_count` (script `db/add_liked_count_to_todo_items.sql`, chạy một lần). Khởi động server rồi gọi `POST /api/v1/items/:id/like`. Log sẽ có các dòng:

```text
New message published: ...
Message dequeue: ...
IncreaseLikeCountAfterUserLikeItem ...
```

Hai dòng đầu có thể đổi thứ tự vì chúng chạy ở hai goroutine khác nhau.

## Giới hạn hiện tại

- Message chỉ nằm trong bộ nhớ. Server tắt là mất, và `liked_count` bị lệch.
- Chỉ hoạt động trong một tiến trình. Chạy nhiều instance thì cần broker bên ngoài.
- Không có retry. Cập nhật lỗi chỉ được ghi log.
- Topic chưa có subscriber thì message bị bỏ.
- Thứ tự nhận message không được đảm bảo, vì mỗi lần gửi là một goroutine.
- Nếu `msg.Data()` sai kiểu, subscriber panic. `common.Recovery()` bắt được nhưng vòng lặp dừng hẳn.
- Hàm unsubscribe đọc và sửa `mapChannel` ngoài lock, có thể gây crash khi nhiều goroutine cùng đăng ký hoặc hủy.
- Unlike chưa dùng pub/sub, vẫn gọi `DecreaseLikeCount` qua `asyncjob`.
