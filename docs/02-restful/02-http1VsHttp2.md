# Bài 2.2. HTTP/1.1, HTTP/2 và TCP 3-Way Handshake

> **Mục tiêu bài học**
> - Biết HTTP chạy "trên" TCP và hiểu vì sao mỗi lần kết nối TCP đều **tốn thời gian**.
> - Hiểu **TCP 3-Way Handshake** là gì.
> - Phân biệt được **HTTP/1.0, HTTP/1.1 (keep-alive), HTTP/2 (multiplexing)**.
> - Biết Go và Gin của bạn đã tự dùng HTTP/1.1 như thế nào.

> Bài này là **khái niệm**, không có code phải gõ. Có một lệnh `curl` ở cuối để bạn tự quan sát.

---

# I. HTTP nằm ở đâu trong mạng?

Khi trình duyệt (hoặc Postman, Bruno) gọi API tới server, dữ liệu đi qua **nhiều tầng**. Mỗi tầng lo một việc:

![Các tầng mạng: Application (HTTP), Transport (TCP), Network (IP), Data Link](../images/osi-layers-http.png)

| Tầng | Giao thức | Vai trò |
| --- | --- | --- |
| Application | **HTTP** | Định dạng request/response (method, URL, header, body) |
| Transport | **TCP** | Chia dữ liệu thành gói, đảm bảo gói **đến đủ và đúng thứ tự** |
| Network | **IP** | Tìm đường tới đúng địa chỉ máy |
| Data Link | Ethernet, Wi-Fi | Truyền tín hiệu qua cáp hoặc sóng |

Ở bài 2.1 ta chỉ làm việc ở tầng trên cùng (HTTP). Nhưng tốc độ của API còn phụ thuộc vào cách HTTP **dùng** tầng TCP bên dưới. Đó là nội dung của bài này.

---

# II. TCP 3-Way Handshake: "bắt tay" trước khi nói chuyện

Trước khi client gửi được request HTTP đầu tiên, client và server phải **thiết lập kết nối TCP** bằng 3 thông điệp:

![TCP 3-Way Handshake: SYN, SYN/ACK, ACK](../images/tcp-three-way-handshake.png)

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    C->>S: 1. SYN ("mình muốn kết nối")
    S->>C: 2. SYN/ACK ("ok, mình sẵn sàng")
    C->>S: 3. ACK ("mình xác nhận")
    Note over C,S: Kết nối TCP đã mở, bắt đầu gửi HTTP request
```

> [!NOTE]
> Việc đóng kết nối cũng cần thực hiện thêm các bước trao đổi tương tự. Phải "bắt tay" trước mỗi request là điểm tốn kém lớn của HTTP phiên bản đầu. Đây là một trong những lý do thúc đẩy HTTP phát triển lên HTTP/1.1.

**Ví dụ đời thường:** trước khi nói chuyện qua điện thoại, bạn phải gọi, đối phương nhấc máy ("alô"), bạn đáp lại ("alô, mình đây"). Nếu mỗi câu hỏi lại phải gác máy và gọi lại thì rất mất thời gian.

---

# III. HTTP/1.0 và HTTP/1.1

## HTTP/1.0: mỗi request một kết nối

Mặc định, kết nối của HTTP/1.0 **không được giữ lại**: mỗi request mở một kết nối TCP mới (bắt tay 3 bước), nhận response xong thì **đóng**. Một trang web có 30 ảnh thì phải bắt tay 30 lần. (Muốn giữ kết nối, client phải gửi thêm header `Connection: keep-alive`.)

## HTTP/1.1: Keep-Alive, dùng lại kết nối

Ở HTTP/1.1, **giữ kết nối là mặc định**: client gửi nhiều request liên tiếp trên **cùng một kết nối TCP**, chỉ bắt tay **một lần**. Header `Connection: keep-alive` không còn bắt buộc, nhưng nhiều client vẫn gửi như hình dưới (để phòng trường hợp phải lùi về HTTP/1.0).

![HTTP/1.1 keep-alive: nhiều cặp request/response trên một kết nối](../images/http1-keep-alive.png)

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    Note over C,S: Bắt tay TCP một lần
    C->>S: GET /x (Connection: Keep-Alive)
    S->>C: response
    C->>S: GET /y (Connection: Keep-Alive)
    S->>C: response
    C->>S: GET /a (Connection: Keep-Alive)
    S->>C: response
```

Hình trên cho thấy các cặp `GET x`, `GET y`, `GET a` đi qua **cùng một kết nối** mà không phải bắt tay lại.

## Hạn chế: request phải xếp hàng

Dù dùng lại kết nối, HTTP/1.1 vẫn xử lý request **lần lượt từng cái**: response của request trước chưa xong thì request sau phải chờ. Nếu một response chậm, mọi thứ phía sau bị kẹt. Hiện tượng này gọi là **head-of-line blocking** (kẹt đầu hàng).

HTTP/1.1 có tính năng **pipelining** (gửi liên tiếp nhiều request không cần chờ response), nhưng các trình duyệt hiện đại **không bật mặc định** vì nhiều proxy chạy sai gây lỗi khó đoán, và pipelining vẫn bị head-of-line blocking. Vì vậy client HTTP/1.x thường phải **mở nhiều kết nối** tới cùng một server để gửi các request song song (RFC 9113, mục 1).

---

# IV. HTTP/2: nhiều request trên một kết nối

HTTP/2 giữ nguyên **ý nghĩa** của HTTP (vẫn là `GET`, `POST`, status code, header...), nên API của bạn không phải đổi. Điểm khác nằm ở **cách truyền**:

| Đặc điểm | HTTP/1.1 | HTTP/2 |
| --- | --- | --- |
| Định dạng truyền | **Văn bản** (đọc được bằng mắt) | **Nhị phân** (binary) |
| Nhiều request cùng lúc | Xếp hàng, hoặc mở nhiều kết nối | **Multiplexing**: nhiều request chạy xen kẽ trên **một** kết nối |
| Header | Gửi nguyên văn mỗi lần | **Nén header** (các header giống nhau không gửi lặp lại) |
| Ưu tiên | Không có | Client có thể đặt **độ ưu tiên** cho từng luồng (stream) |
| Server Push | Không có | Server có thể gửi sẵn response khi chưa được hỏi (xem lưu ý bên dưới) |

```mermaid
flowchart LR
    subgraph H1["HTTP/1.1"]
        direction TB
        A1["Request 1"] --> A2["Request 2 (chờ 1 xong)"] --> A3["Request 3 (chờ 2 xong)"]
    end
    subgraph H2["HTTP/2"]
        direction TB
        B1["Stream 1"]
        B2["Stream 2"]
        B3["Stream 3"]
    end
```

**Multiplexing** nghĩa là chia mỗi request/response thành các **khung nhỏ** (frame), trộn lẫn các frame của nhiều request trên cùng một kết nối rồi ráp lại ở đầu bên kia. Nhờ đó một response chậm **không chặn** các response khác ở tầng HTTP.

> [!WARNING]
> **Server Push** có trong chuẩn HTTP/2 nhưng **ít được dùng**: từ Chrome 106, trình duyệt Chromium tắt tính năng này mặc định vì hiệu quả không rõ ràng. Đừng xem nó là lợi thế chính của HTTP/2. Nguồn: [Chrome for Developers — Removing push](https://developer.chrome.com/blog/removing-push).

> [!NOTE]
> HTTP/2 xuất phát từ giao thức **SPDY** của Google và được chuẩn hóa năm 2015 (RFC 7540). Từ năm 2022, RFC 9113 thay thế RFC 7540. HTTP/2 vẫn chạy trên TCP, nên nếu mất gói tin ở tầng TCP thì mọi stream vẫn bị chậm theo. **HTTP/3** giải quyết bằng cách thay TCP bằng **QUIC** (RFC 9114).

---

## Một dòng về HTTP/3

HTTP/3 giữ nguyên ý nghĩa HTTP nhưng chạy trên **QUIC** thay cho TCP (QUIC do Google phát triển từ năm 2012). Nhờ đó, nếu một gói tin bị mất thì chỉ **luồng chứa gói đó** bị ảnh hưởng, các luồng khác vẫn chạy bình thường. Chuẩn HTTP/3 là RFC 9114.

```mermaid
flowchart LR
    A["HTTP/1.1<br/>text, TCP<br/>kết nối dùng lại"] --> B["HTTP/2<br/>binary, TCP<br/>multiplexing"] --> C["HTTP/3<br/>binary, QUIC<br/>hết kẹt đầu hàng ở tầng truyền"]
```

---

# V. Go và Gin dùng phiên bản nào?

- Server tạo bằng `gin.Run(":8080")` (thư viện `net/http` của Go) mặc định nói **HTTP/1.1** qua cổng thường, và **tự giữ kết nối keep-alive** cho bạn.
- Theo tài liệu `net/http`, server của Go **tự bật HTTP/2 khi dùng HTTPS**. Khi học trên máy local với `http://localhost:8080` (không có TLS), bạn đang dùng HTTP/1.1.

---

# VI. Tự quan sát bằng curl

Với server của bài 1 đang chạy, gửi request và xem phiên bản giao thức ở dòng đầu response:

```bash
curl -i http://localhost:8080/ping
```

Dòng đầu có dạng:

```text
HTTP/1.1 200 OK
```

Muốn xem chi tiết kết nối (có tái sử dụng kết nối hay không), thêm `-v` và gọi hai URL trong một lệnh:

```bash
curl -v http://localhost:8080/ping http://localhost:8080/ping
```

Ở request thứ hai, curl in dòng `Reusing existing http: connection with host localhost`, nghĩa là nó **dùng lại kết nối đã mở** thay vì bắt tay lại (dòng chữ có thể khác đôi chút tùy phiên bản curl).

---

# VII. Câu hỏi kiểm tra

1. TCP 3-Way Handshake gồm 3 thông điệp nào, theo thứ tự?
2. Vì sao HTTP/1.1 nhanh hơn HTTP/1.0 khi tải nhiều tài nguyên?
3. Head-of-line blocking là gì? HTTP/2 khắc phục nó bằng cách nào?
4. API Gin của bạn chạy ở `http://localhost:8080` dùng HTTP/1.1 hay HTTP/2? Vì sao?

---

# VIII. Nguồn tham khảo và cách đã kiểm chứng

| Nội dung trong bài | Nguồn đã đối chiếu |
| --- | --- |
| TCP 3-Way Handshake, hình OSI | Hình lấy từ trang Notion Gopher của giảng viên (trích từ bài 200Lab về HTTP) |
| HTTP/1.0 không giữ kết nối mặc định, HTTP/1.1 giữ mặc định, pipelining không bật mặc định | [MDN — Connection management in HTTP/1.x](https://developer.mozilla.org/en-US/docs/Web/HTTP/Connection_management_in_HTTP_1.x) và [MDN — Evolution of HTTP](https://developer.mozilla.org/en-US/docs/Web/HTTP/Evolution_of_HTTP) |
| Client HTTP/1.x mở nhiều kết nối, head-of-line blocking, RFC 9113 thay RFC 7540 | [RFC 9113 — HTTP/2](https://www.rfc-editor.org/rfc/rfc9113) |
| HTTP/2: binary, multiplexing, nén header, ưu tiên, nguồn gốc SPDY | [Viblo — Giao thức HTTP/2 là gì? So sánh HTTP/1 và HTTP/2](https://viblo.asia/p/giao-thuc-http2-la-gi-so-sanh-http1-va-http2-924lJjdmlPM) và MDN — Evolution of HTTP |
| Server Push bị Chrome tắt mặc định | [Chrome for Developers — Removing push](https://developer.chrome.com/blog/removing-push) |
| HTTP/3, QUIC | [200Lab — HTTP/3 là gì?](https://200lab.io/blog/http3-la-gi), [RFC 9114](https://www.rfc-editor.org/rfc/rfc9114) và MDN — Evolution of HTTP |
| Server Go tự bật HTTP/2 qua HTTPS | [Package net/http](https://pkg.go.dev/net/http#hdr-HTTP_2) |
| Khái niệm REST, HTTP method | [200Lab — REST API là gì?](https://200lab.io/blog/rest-api-la-gi) |

> [!NOTE]
> Bài *"Giao thức HTTP/2 là gì? So sánh HTTP/1 và HTTP/2"* trên 200Lab hiện **báo lỗi 404** (kiểm tra ngày 20/12/2026), dù các bài khác của 200Lab vẫn đặt link tới nó. Vì vậy bài này dùng bản Viblo cùng tên, MDN và RFC thay thế. Nếu 200Lab sửa link, bạn có thể thêm lại.

**Bài trước:** [Bài 2.1. Khái niệm RESTful API](./01-restfulApiConcepts.md)
