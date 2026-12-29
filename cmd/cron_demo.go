package cmd

import (
	"log"

	"go-craftman/common"
	"go-craftman/plugin/storage/sdkgorm"

	goservice "github.com/200Lab-Education/go-sdk"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

// Ví dụ cho cronbjob update lại số like count trên toàn bộ table todo_items
// UPDATE todo_items ti INNER JOIN (
//     SELECT item_id, COUNT(item_id) AS `count`
//     FROM `user_like_items`
//     GROUP BY item_id
// ) c ON c.item_id = ti.id
// SET ti.liked_count = c.count;

var cronDemoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Run demo cron job",
	Run: func(cmd *cobra.Command, args []string) {
		service := goservice.New(
			goservice.WithName("social-todo-list"),
			goservice.WithVersion("1.0.0"),
			goservice.WithInitRunnable(sdkgorm.NewGormDB("main.mysql", common.PluginDBMain)),
		)

		if err := service.Init(); err != nil {
			log.Fatalln(err)
		}

		db := service.MustGet(common.PluginDBMain).(*gorm.DB)

		log.Println("I am demo cron with DB connection:", db)
	},
}

/*
Mô tả tại sao có class này vì khi mà đếm số lượng người like item đó

Way 1:
- Tạo ra 1 cột count
- Sau đó dùng code mà đếm trong GORM cột này ko có thật
- Nhưng mà cách này có 1 nhược điểm đó là khi số lượng record lên tới 100 000 triệu dòng thì
- Là phải count hết nhiêu đó dòng luôn

Cách 2 là dùng cache

- Dùng cho bài toán mạng xã hội mà người ta muốn tăng tốc đó là cách dùng
- Thiết kế sẵn cột count đó vào trong database luôn sau đó thì mình cần phải có 1
cronb job là nhiệm vụ review lại


Cronb job này dùng để trả lời câu hỏi vậy thì chúng ta đếm lại vào lúc nào

Thì thằng cronb job này giúp tui đếm lại cái này

Dịnh kì chạy cái này 3 =>4 tiếng, 1 ngày, 2 ngày, 3 ngày

Trong nếu 1 api có nhiều site effect
- có nhiều site effect mà muốn chạy concurrency với nhua
pod-sub local tự build job và job manager

encapsulation structure: running -> retry -> fail


Task => resume trên 1 file system nào đó

Kafka xài qua broker distributed streaming
Local Pob-sub

pod and chanel

queue to chanel


Caching ở hướng DB nó sẽ đánh đổi việc update và write DB sẽ bị chậm lại


*/
