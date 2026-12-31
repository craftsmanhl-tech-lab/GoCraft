# 15. Blockchain: BscScan, đăng nhập bằng ví và rút tiền

> [!NOTE]
> Code trong bài được chép từ ảnh chụp video khóa học (project `trading-service`). Project `go-craftman` **chưa có** code này.

## BscScan: trình khám phá blockchain

[BscScan](https://bscscan.com/txs) cho xem dữ liệu công khai của BNB Smart Chain: block, giao dịch, địa chỉ ví.

![Trang chủ BscScan](./image.png)

| Khái niệm | Ý nghĩa |
| --- | --- |
| Block | Một nhóm giao dịch được ghi cùng lúc. Trong ảnh, khoảng 3 giây có một block |
| Txn (transaction) | Một giao dịch, có người gửi (From) và người nhận (To) |
| Validator | Nút xác nhận và đóng block |
| Gas | Phí trả để chạy giao dịch, tính bằng Gwei |
| TPS | Số giao dịch mỗi giây |

## Đăng nhập bằng ví (MetaMask)

Không cần mật khẩu. Người dùng chứng minh mình giữ private key bằng cách **ký** một chuỗi ngẫu nhiên gọi là `nonce`.

![Luồng đăng nhập bằng ví](./image-2.png)

```mermaid
sequenceDiagram
    participant F as Front end
    participant B as Back end
    F->>B: xin nonce (publicAddress)
    B-->>F: nonce ngẫu nhiên
    F->>F: MetaMask ký nonce
    F->>B: signature
    B->>B: kiểm tra chữ ký, đổi nonce
    B-->>F: JWT
```

Phải đổi `nonce` sau mỗi lần đăng nhập. Nếu không, kẻ lấy được chữ ký cũ có thể dùng lại nó (replay attack).

### Kiểm tra chữ ký

Từ chữ ký và nội dung đã ký, server khôi phục public key, suy ra địa chỉ ví rồi so với địa chỉ người dùng khai.

![verify_signature.go](./image-3.png)

```go
func verifySig(from, sigHex string, msg []byte) bool {
	fromAddr := ethcommon.HexToAddress(from)

	sig := hexutil.MustDecode(sigHex)
	// https://github.com/ethereum/go-ethereum/blob/55599ee95d4151a2502465e0afc7c47bd1acba77/internal/ethapi/api.go#L442
	if sig[64] != 27 && sig[64] != 28 {
		return false
	}
	sig[64] -= 27

	pubKey, err := crypto.SigToPub(signHash(msg), sig)
	if err != nil {
		return false
	}

	recoveredAddr := crypto.PubkeyToAddress(*pubKey)

	return fromAddr == recoveredAddr
}
```

Ảnh không chụp hàm `signHash`. Theo chuẩn `personal_sign` của go-ethereum, hàm này thường là:

```go
func signHash(data []byte) []byte {
	msg := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(data), data)
	return crypto.Keccak256([]byte(msg))
}
```

> [!WARNING]
> `sigHex` do client gửi lên. `hexutil.MustDecode` sẽ panic nếu chuỗi không phải hex, và `sig[64]` sẽ panic nếu chữ ký ngắn hơn 65 byte. Nên dùng `hexutil.Decode` và kiểm tra `len(sig) == 65`.

Sau khi chữ ký hợp lệ, server tạo access token có hạn 30 ngày (`60*60*24*30` giây).

## Rút tiền trên BSC

![withdraw_bsc.go](./image-1.png)

Phần đầu của `WithdrawAsset`:

```go
lockKey := common.GetUserAssetWalletKey(biz.requester.GetUserId(), assetId, walletId)
// Lock first for safe thread running
biz.locker.Lock(lockKey, time.Second*10)
defer biz.locker.Unlock(lockKey)
```

```mermaid
flowchart TD
    A[Khóa theo ví] --> B[Lấy asset]
    B --> C{Là crypto?}
    C -- đúng --> D{Đủ số dư?}
    D -- đủ --> E[Khóa số tiền]
```

| Bước | Vì sao |
| --- | --- |
| Lock theo user, asset, ví | Hai request rút cùng lúc không thể cùng đọc một số dư rồi rút hai lần |
| Kiểm tra `asset.Type == "crypto"` | Chỉ tài sản crypto mới rút lên blockchain được |
| Kiểm tra số dư | Không cho rút quá số đang có |
| `LockUserAsset` | Giữ riêng số tiền đang rút, loại `withdraw_bsc` |

Lock có hạn 10 giây. Nếu xử lý lâu hơn, request khác có thể lấy được lock, nên database vẫn cần tự chặn số dư âm.

## Câu hỏi kiểm tra

1. Vì sao phải đổi `nonce` sau khi đăng nhập?
2. Server kiểm tra chữ ký mà không cần private key bằng cách nào?
3. Nếu bỏ lock khi rút tiền thì chuyện gì có thể xảy ra?
