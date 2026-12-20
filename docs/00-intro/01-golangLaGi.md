# Bài 0. Go (Golang) là gì? Vì sao nên học Go?

## Mục tiêu bài học

Cuối bài này bạn sẽ:

- Biết Go do ai tạo ra, ra đời khi nào và để giải quyết vấn đề gì.
- Hiểu **static typed**, **compiled language** nghĩa là gì và vì sao Go chạy nhanh, nhẹ.
- Phân biệt được **concurrency** (đồng thời) và **parallelism** (song song).
- Chạy được chương trình **goroutine** đầu tiên.

> [!NOTE]
> Bài này chỉ có khái niệm và một vài đoạn code ngắn. Bạn chưa cần cài gì cả: có thể chạy code ngay trên trình duyệt tại [Go Playground](https://go.dev/play/).

---

# I. Go là gì?

**Go** (còn gọi là **Golang**) là ngôn ngữ lập trình **mã nguồn mở** do **Google** phát triển. Ngôn ngữ nổi tiếng nhờ:

- Cú pháp **gọn**, ít từ khóa (chỉ **25 keyword**).
- **Biên dịch rất nhanh**, chỉ vài giây.
- Hỗ trợ **xử lý đồng thời** (goroutine, channel) cực dễ.
- Hay được dùng để viết dịch vụ backend, công cụ dòng lệnh và hạ tầng cloud như **Docker**, **Kubernetes**.

Người lập trình Go thường được gọi là **Gopher**.

## Ai tạo ra Go?

Ba kỹ sư của Google:

| Người | Ghi chú |
| --- | --- |
| Robert Griesemer | |
| Rob Pike | Chia sẻ nhiều về mục tiêu ra đời của Go |
| Ken Thompson | |

## Mốc thời gian

```mermaid
timeline
    2007 : Griesemer, Pike, Thompson bắt đầu phác thảo thiết kế tại Google
    2009 : Go được công bố mã nguồn mở (10/11/2009)
    2012 : Go 1.0 ra mắt (03/2012), cam kết tương thích ngược
```

Các mốc sau đó (theo bài của 200Lab, xem phần nguồn):

- **2015** (Go 1.5): compiler của Go được viết lại bằng chính Go, không còn dùng C.
- **2018** (Go 1.11): có sẵn **Go modules** (quản lý thư viện) trong ngôn ngữ, bắt đầu hỗ trợ WebAssembly. Trước đó dùng `GOPATH`.

## Linh vật Gopher

- Linh vật của Go là **Gopher**: chú chuột túi đất màu xanh lam nhạt, mắt to tròn, hai chiếc răng cửa nhô ra.
- Gopher do **Renee French** thiết kế (bà là họa sĩ, vợ của Rob Pike), xuất hiện cùng thời điểm Go ra mắt (2009).
- Hình Gopher được cấp phép **Creative Commons Attribution 3.0**, nên cộng đồng được tự do vẽ lại, biến tấu.
- Logo chính thức của Go là chữ "GO" cách điệu; Gopher là linh vật đi kèm.

---

# II. Vì sao Google tạo ra Go?

Theo chia sẻ của Rob Pike, kỹ sư Google lúc đó làm hạ tầng và hệ thống (như Linux) bằng **C, C++** vì hai lý do: **nhanh** và **nói chuyện gần như trực tiếp với hệ điều hành**. Nhưng C, C++ có ba nỗi đau:

1. **Quá phức tạp**: code khó đọc, khó bảo trì, rất nhiều dòng.
2. **Build chậm**.
3. **Lập trình đồng thời (concurrency) rất khó** trong khi hệ thống phân tán (distributed system) cần concurrency nhiều.

Vì vậy họ tạo ra một ngôn ngữ: **nhanh như C/C++**, nhưng **đơn giản, dễ đọc, build trong vài giây** và **làm concurrency dễ**.

## Compiled language: không cần "runtime" trung gian

```mermaid
flowchart LR
    subgraph Script["Ngôn ngữ có môi trường chạy"]
        N["Code Node.js"] --> NR["Node runtime"] --> OS1["Hệ điều hành"]
        J["Code Java"] --> JVM["Máy ảo JVM"] --> OS2["Hệ điều hành"]
    end
    subgraph Go["Go"]
        G["Code Go"] -->|"go build"| EXE["File thực thi (executable)"] --> OS3["Hệ điều hành"]
    end
```

- Node có runtime **Node**, Python có **trình thông dịch Python**, Java có **máy ảo JVM**: code của bạn phải đi qua một lớp trung gian.
- Go **biên dịch (compile)** ra một **file thực thi** duy nhất, chạy thẳng trên hệ điều hành.

Hệ quả thực tế:

- File build ra thường chỉ vài chục MB, nên **image Docker của Go rất nhẹ**, đỡ băng thông khi deploy.
- Chạy tốn **rất ít RAM**. Đó là lý do Go hay dùng cho **microservice**.
- Docker được viết bằng Go. "Sân chơi" lớn của Go là **DevOps** và **hạ tầng cloud**.

## Static typed: biến đã khai báo kiểu thì kiểu không đổi

JavaScript cho phép gán bất cứ giá trị nào vào một biến:

```js
let a = 1;
a = "một chuỗi"; // JS cho phép
```

Go thì **không**. Biến đã mang kiểu số thì **suốt vòng đời** chỉ là số:

```go
package main

import "fmt"

func main() {
	a := 1 // a có kiểu int, do Go suy ra từ giá trị 1
	fmt.Println(a)

	// a = "một chuỗi" // lỗi biên dịch: cannot use "một chuỗi" (untyped string constant) as int value in assignment
}
```

Bỏ dấu `//` ở dòng gán chuỗi rồi chạy thử trên Go Playground: chương trình **không build được**. Lỗi được báo **trước khi chạy**, đó là lợi ích lớn của static typed: ít lỗi bất ngờ lúc chạy thật.

## 25 từ khóa của Go

Go chỉ có 25 từ khóa (những từ bạn không được dùng để đặt tên biến, hàm):

![25 từ khóa của Go](../images/go-keywords.png)

Ít từ khóa nghĩa là ngôn ngữ nhỏ, học nhanh. Ở các bài sau bạn sẽ gặp lần lượt `func`, `struct`, `interface`, `defer`, `go`, `return`...

---

# III. Concurrency và Parallelism

Hai khái niệm này dễ nhầm nhất, nên hãy xem hình.

![Parallel, Concurrent, Concurrent and Parallel](../images/concurrent-vs-parallel-cores.png)

| Khái niệm | Nghĩa | Hình dung |
| --- | --- | --- |
| **Concurrency** (đồng thời) | Nhiều việc **được quản lý cùng lúc**: chạy một chút việc này, **chuyển (switch)** sang việc khác, rồi quay lại | Một đầu bếp làm nhiều món, luân phiên từng bước |
| **Parallelism** (song song) | Nhiều việc **thực sự chạy cùng một thời điểm** trên **nhiều core** | Hai đầu bếp, mỗi người một món |

![Concurrency chạy xen kẽ và Parallelism chạy đồng thời](../images/concurrency-parallelism-timeline.png)

Ý chính:

- **Concurrency**: có thể chỉ có 1 core, các task bị tạm dừng rồi chạy tiếp, nên **nhìn bên ngoài thấy như cùng lúc**.
- **Parallelism**: mỗi task chạy trên một core riêng, không phải chuyển đổi qua lại.
- Parallelism chỉ là **một cách** để có concurrency, không phải ngược lại.

## Go xử lý thế nào?

![Go: Concurrency vs Parallelism](../images/go-concurrency-parallelism-summary.png)

Trong Go, đơn vị công việc nhẹ gọi là **goroutine**. **Go runtime** tự **chuyển đổi (switch)** giữa các goroutine, bạn không phải làm gì. Nhờ vậy ta có cảm giác "song song".

> [!NOTE]
> Ghi chú để hiểu đúng: nếu máy có **nhiều core**, Go runtime **có thể thật sự chạy nhiều goroutine song song** trên các core (mặc định dùng hết số core). Còn khi chỉ có 1 core (hoặc ép `runtime.GOMAXPROCS(1)`), goroutine chạy **luân phiên** (concurrency thuần túy). Hai trường hợp đều đúng, tùy cấu hình.

Ba cách bạn có thể tác động đến việc switch (như trong hình):

| Cách | Hàm | Tác dụng |
| --- | --- | --- |
| Nhường quyền | `runtime.Gosched()` | Nhường CPU để Go chạy goroutine khác |
| Tạm dừng | `time.Sleep(...)` | Tạm dừng, tạo cơ hội để switch |
| Giới hạn số core | `runtime.GOMAXPROCS(1)` | Ép Go chạy trên 1 core |

---

# IV. Goroutine đầu tiên

Một hàm bất kỳ chạy **đồng thời** khi ta đặt từ khóa `go` ngay trước lời gọi hàm. Từ khóa `go` có sẵn, không cần `import` gì.

```go
go ten_ham()
```

Tạo thư mục `goroutine-demo`, chạy `go mod init goroutine-demo`, rồi tạo `main.go`:

```go
package main

import (
	"fmt"
	"sync"
)

func say(name string, wg *sync.WaitGroup) {
	defer wg.Done() // báo "tôi xong rồi" khi hàm kết thúc
	for i := 1; i <= 3; i++ {
		fmt.Println(name, "chạy lần", i)
	}
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2) // sẽ chờ 2 goroutine

	go say("Goroutine A", &wg)
	go say("Goroutine B", &wg)

	wg.Wait() // main đứng chờ cho đến khi cả hai báo xong
	fmt.Println("main: xong")
}
```

Chạy:

```bash
go run .
```

Kết quả mẫu (thứ tự dòng có thể **khác** mỗi lần chạy, và đó là bình thường vì runtime tự quyết định ai chạy trước):

```text
Goroutine B chạy lần 1
Goroutine B chạy lần 2
Goroutine B chạy lần 3
Goroutine A chạy lần 1
Goroutine A chạy lần 2
Goroutine A chạy lần 3
main: xong
```

Giải thích:

| Đoạn code | Ý nghĩa |
| --- | --- |
| `go say(...)` | Chạy hàm `say` trong một goroutine riêng, `main` **không chờ** mà đi tiếp |
| `sync.WaitGroup` | Bộ đếm để `main` biết khi nào các goroutine đã xong |
| `wg.Wait()` | Nếu thiếu dòng này, `main` kết thúc sớm và các goroutine bị **dừng giữa chừng** |

> [!WARNING]
> Khi hàm `main` kết thúc, **cả chương trình dừng**, kể cả các goroutine chưa chạy xong. Vì vậy luôn cần cách để `main` chờ (như `WaitGroup`).

---

## Channel: goroutine nói chuyện với nhau

Goroutine chạy độc lập, vậy làm sao truyền dữ liệu giữa chúng? Go dùng **channel** (ống dẫn). Ví dụ sau lấy từ [Go Playground](https://go.dev/play/p/d4okgzGcmUI) của giảng viên:

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int) // tạo channel chở số nguyên

	go func() {
		ch <- 1 // goroutine gửi số 1 vào channel
	}()

	time.Sleep(time.Second * 3) // chờ 3 giây
	fmt.Println(<-ch)           // main nhận từ channel và in ra
	fmt.Println("Done")
}
```

Kết quả (sau khoảng 3 giây):

```text
1
Done
```

| Cú pháp | Ý nghĩa |
| --- | --- |
| `make(chan int)` | Tạo channel chở giá trị kiểu `int` |
| `ch <- 1` | **Gửi** giá trị `1` vào channel |
| `<-ch` | **Nhận** một giá trị từ channel |

> [!NOTE]
> Với channel không có bộ đệm (như trên), bên gửi **dừng lại chờ** cho tới khi có bên nhận, và bên nhận cũng chờ tới khi có người gửi. Vì vậy dòng `time.Sleep` ở đây **không cần thiết để chương trình đúng**, nó chỉ làm ta thấy rõ goroutine đang chờ. Hãy thử xóa dòng đó: kết quả vẫn là `1` rồi `Done`, nhưng chạy ngay lập tức.

---

# Câu hỏi kiểm tra

1. Ba kỹ sư tạo ra Go là ai? Go được công bố mã nguồn mở năm nào, bản 1.0 ra năm nào?
2. Vì sao file build ra từ Go nhẹ và hợp với microservice?
3. `a := 1` rồi `a = "xin chào"` có chạy được trong Go không? Vì sao?
4. Concurrency khác parallelism ở điểm nào? Cho một ví dụ đời thường.
5. Nếu thiếu `wg.Wait()` trong ví dụ trên thì chuyện gì xảy ra?

---

# Nguồn tham khảo

- 200Lab — Golang là gì? Backend Developer có nên học Golang?: https://200lab.io/blog/golang-la-gi
- 200Lab — Goroutines là gì? Lập trình concurrency dễ như Golang: https://200lab.io/blog/goroutines-la-gi
- Go Playground: https://go.dev/play/
- A Tour of Go: https://go.dev/tour/
- Rob Pike — *Concurrency is not Parallelism*: https://go.dev/blog/waza-talk
- Gopher (Renee French) — Go Blog: https://go.dev/blog/gopher
