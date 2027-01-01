# 16. Dockerize service: đóng gói, chạy và kết nối container

## Toàn cảnh

Chỉ cần nhìn hình này là làm lại được. File gốc để sửa: [docker-flow.excalidraw](./docker-flow.excalidraw).

![Luồng đưa Go service vào Docker](./docker-flow.png)

## Vì sao dùng container?

![Máy ảo so với container](image.png)

Máy ảo mang theo cả Guest OS. Container dùng chung nhân của hệ điều hành chủ, nên nhẹ và khởi động nhanh. Container được cô lập (isolation) với bên ngoài.

## Các thành phần của Docker

![Client, Docker host và Registry](image-1.png)

| Thành phần | Vai trò | Hình dung |
| --- | --- | --- |
| Client | Gõ lệnh `docker build`, `pull`, `run` | Tay cầm điều khiển |
| Docker host | Chạy daemon, giữ image và container | Tủ đĩa |
| Registry | Nơi lưu image, ví dụ Docker Hub | Kho đĩa để lấy về cài vào tủ |
| Image | Bản đóng gói chỉ đọc, có nhiều version (tag) | Đĩa game |
| Container | Một image đang chạy | Game đang chơi |

Tham khảo:

- [Docker cheat sheet (devops.vn)](https://devops.vn/uploads/pdfs/cheatsheets/docker-cheat-sheet_devops.vn.pdf)
- [Docker CLI cheat sheet](https://www.docker.com/resources/cli-cheat-sheet/)
- [Container Security (sách)](https://www.google.com.vn/books/edition/Container_Security/J4fiDwAAQBAJ?hl=en&gbpv=1&printsec=frontcover)
- [Image alpine](https://hub.docker.com/_/alpine)

![Docker cheat sheet](image-2.png)

## Từ code đến server

![Build image rồi mang sang máy khác](image-3.png)

Copy file chạy sang máy khác có thể hỏng vì thiếu thư viện. Image mang theo môi trường chạy, và Registry là trung gian: máy mình `push` lên, VPS `pull` về. Bước sau có thể tìm hiểu GitOps và công cụ Infrastructure.

## Bước 1: build binary

```bash
CGO_ENABLED=0 GOOS=linux go build -o app
```

- `GOOS=linux`: binary chạy trong môi trường Linux.
- `CGO_ENABLED=0`: không phụ thuộc glibc. Alpine không có glibc, thiếu cờ này dễ gặp `./app: not found`.

## Bước 2: build image

```dockerfile
FROM alpine

WORKDIR /app/
ADD ./app /app/

ENTRYPOINT ["./app"]
```

```bash
docker build -t social-todo-service:1.0 .
docker image ls
```

![Danh sách image](image-4.png)

Sửa code thì phải làm lại cả bước 1 và bước 2.

## Bước 3: chạy thử và đọc lỗi

Container có network riêng. Không publish port bằng `-p` thì máy mình không gọi vào `localhost` được.

```bash
docker run -d --name social-todo -p 8080:8080 --env-file .env social-todo-service:1.0
docker ps -a
```

![Container thoát với Exited (1)](image-5.png)

```bash
docker logs social-todo
```

![Log lỗi kết nối DB](image-6.png)

### Vì sao lỗi?

`.env` đang trỏ DB vào `127.0.0.1:3309`. Trong container, `127.0.0.1` là **chính container đó**, không phải máy mình. App và MySQL nằm ở hai mạng khác nhau.

```bash
docker inspect my-sql
```

![Thông tin network của my-sql](image-7.png)

![Alias và IP của my-sql](image-8.png)

## Bước 4: tạo network chung

```bash
docker network create social-net
docker network ls
```

![Danh sách network](image-12.png)

## Bước 5: nối MySQL vào network

```bash
docker network connect social-net my-sql
docker inspect my-sql
```

![my-sql có thêm network social-net](image-13.png)

> [!NOTE]
> Lệnh `network connect` không được ghi vào file compose. Nếu compose tạo lại container `my-sql`, hãy nối lại.

## Bước 6: sửa `.env` và chạy container

Trong cùng network, gọi nhau bằng **tên container** và dùng **port gốc** (`3306`), không dùng port forward (`3309`).

```ini
MYSQL_GORM_DB_TYPE=mysql
MYSQL_GORM_DB_URI=root:<password>@tcp(my-sql:3306)/todo_db?charset=utf8mb4&parseTime=True&loc=Local
JWT_SECRET=<secret>
SIMPLE_VALUE=test
```

![Cổng 3306 của my-sql trong docker ps](image-9.png)

> [!WARNING]
> Không bọc giá trị trong dấu nháy. `--env-file` giữ nguyên dấu nháy, app đọc `Local'` và báo `unknown time zone Local'`.

Tên container đã tồn tại thì phải xóa trước (`-f`: force, cưỡng chế):

```bash
docker rm -f social-todo
```

![Sau khi xóa container](image-10.png)

![Vẫn lỗi time zone do dấu nháy](image-11.png)

> [!NOTE]
> Container không mount volume thì `docker rm` làm mất dữ liệu ghi bên trong nó.

Chạy hai service từ cùng một image, khác nhau ở biến `-e` (ghi đè `.env`):

```bash
docker run -d --name social-todo-item -p 8000:8000 --env-file .env \
  -e GINPORT=8000 --network social-net social-todo-service:1.0

docker run -d --name social-todo -p 8080:8080 --env-file .env \
  -e GINPORT=8080 -e ITEM_SERVICE_URL=http://social-todo-item:8000 \
  --network social-net social-todo-service:1.0
```

`social-todo` gọi `social-todo-item` qua `ITEM_SERVICE_URL` để lấy số like của item.

Kiểm tra:

```bash
docker ps
docker logs social-todo-item
docker logs social-todo
```

![Log của social-todo](image-14.png)

![Log của social-todo-item](image-15.png)

## Đẩy image lên Docker Hub

```bash
docker login
docker tag social-todo-service:1.0 <user>/social-todo:1.0
docker push <user>/social-todo:1.0
```

## Bảng lỗi

| Lỗi | Nguyên nhân | Cách sửa |
| --- | --- | --- |
| DB ở `127.0.0.1` không kết nối được | `127.0.0.1` là chính container | Dùng `tcp(my-sql:3306)` và chung network |
| `unknown time zone Local'` | Dấu nháy trong `.env` | Bỏ nháy, tạo lại container |
| `The container name "/social-todo" is already in use` | Container cũ còn đó | `docker rm -f social-todo` |
| `Unable to find image 'social-todo:latest'` | `docker run` nhận tên image, không nhận tên container | `docker start social-todo` |
| Sửa `.env` mà không thay đổi gì | `docker start` giữ env cũ | `docker rm -f` rồi `docker run` lại |
