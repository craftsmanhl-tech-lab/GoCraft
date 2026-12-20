package ginitem

import (
	"net/http"
	"strconv"

	"go-craftman/common"
	"go-craftman/module/item/biz"
	"go-craftman/module/item/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// // GET
func GetItem(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		// test panic
		// When calling this api: {{DOMAIN}}/api/v1/items/:id
		// go func() {
		// 	// defer func() {
		// 	// 	if r := recover(); r != nil {
		// 	// 		fmt.Println("Recovered err:", r)
		// 	// 	}
		// 	// }()

		// 	defer common.Recovery()
		// 	var a []int
		// 	log.Println(a[0])
		// }()

		// var a []int
		// log.Println(a[0])

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			// c.JSON(http.StatusBadRequest, err)

			// return
			panic(common.ErrInvalidRequest(err))
		}

		// fmt.Println([]int{}[0])

		store := storage.NewSQLStore(db)
		business := biz.NewGetItemBiz(store)

		data, err := business.GetItemById(c.Request.Context(), id)
		if err != nil {
			// c.JSON(http.StatusBadRequest, err)
			// return

			panic(err) // not best practise
		}

		c.JSON(http.StatusOK, common.SimpleSuccessResponse(data))
	}
}

/*
Treat crashed as normal errors
- Xem crash như 1 lỗi bình thường

Wait! Golang have no try/catch
How we "catch" crashes ?

Trong golang ko có try catch
thay vào đó golang lại có panic và recover


panic là 1 cái hàm có thể gọi ở bất kì đâu

Panic is a built-in function that stops the ordinary flow of control and begins panicking.

Thì khi mà gọi panic thì bắt đầu cơ chế panicking

When F calls panic, excution of F stops, but deffered functions in F are execution.
Recover is a built-in function that regains control of panicking.
Recover only useful inside defferred functions.

panic dừng lại cái hàm đang chạy và bắt đầu cơ chế panicking
Ví dụ: khi hàm f nó gọi panic thì excution tức là cái thực thi của hàm f nó sẽ dừng lại nhưng mà tất cả những cái hàm defer
của hàm f á thì nó sẽ đc thực thì


defer nó sẽ đc thực thi ngay trước khi mà cái hàm đ1o thoát ra
Khi mà hàm f đó dừng thì defer trong cái hàm f đó vẫn đc chạy
=> Đây là 1 điều rất đặc biệt trong Golang

panic và recover là 1 cái hàm mà nó sẽ giúp mình lấy lại control từ panicking
tức là phản panicking

1 cái thì phát sinh panicking còn 1 cái thì hủy panicking

Để đưa về trạng thái bình thường và recover nó sẽ hữu dụng khi mà đi với defer và gần như chỉ đi với defer thôi
Tại nếu mà làm cái khác thì nó ko có tác dụng, tại nó ko chạy đc

Cơ chế defer vẫn đc chạy khi hàm thoát ra

https://go.dev/play/p/GUNuOvupYAI

main ---> f1 ---> f2 ---> f3
con trỏ quay về
*/
