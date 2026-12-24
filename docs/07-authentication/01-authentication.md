# Authentication - What & Why

![Authentication - What & Why](../images/image.png)

- The process or action of proving or showing something to be true, genuine, or valid (Google Translate)

- Authentication is the process of recognizing a user's identity. It is the mechanism of associating an incoming request with a set of identifying credentials. The credentials provided are compared to those on a file in a database of the authorized user's information on a local operating system or within an authentication server (Wikipedia)

![alt text](../images/image.png)

Bên trong header nó sẽ có cookie

sessionId
dùng cookie lấy thông tin user bằng cái sessionId

---

- Nếu như trên browser mà mình disable cookie thì cái này chạy đc ko ?

=> Ko vì cái disabled cookies thì cút vì sessionId dựa trên cookie mà

Web client thì rất là tiện nhưng mà đối với mobile thì rất là phức tạp

![alt text](image.png)
![alt text](image-1.png)
![alt text](image-2.png)
![alt text](image-3.png)

- Chữ mà xanh, payload ko phải là 1 chuỗi mã hóa
- Là 1 chuỗi ko có key
- Đây chỉ là 1 endcoding mà thôi
- Nên chuỗi này có thể decode 1 cách tự do
  [jwt_web](https://www.jwt.io/)

![alt text](image-4.png)

Để trả lời đc câu hỏi này thì mình dùng table session (phiên làm việc của người dùng)

- tokenId, uid, devide_name,....
- Login: insert (after check limit of number sessions)

Check: tokenId có tồn tại hay không ?
if existed -> Pass
Log out: Remove record with tokenId
Change pass: Remove all with uid.

---

Jwt in practice with Go
[golang](https://golang-jwt.github.io/jwt/)
