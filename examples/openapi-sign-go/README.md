# 商户 OpenAPI Go 签名示例

本示例使用 Go 标准库实现所有白标品牌共用的商户 OpenAPI 签名规则，不依赖具体品牌名称或域名。

## 目录

```text
openapi-sign-go/
├── go.mod
├── README.md
└── openapisign/
    ├── signer.go
    └── signer_test.go
```

## 使用方法

将本目录复制到 Go 工程，或者直接在本目录运行测试：

```bash
cd /Users/liuchuan/IdeaProjects/zhanghui/docs/examples/openapi-sign-go
go test ./...
```

离线打印固定测试向量和签名：

```bash
go run ./sign-checker.go
```

程序支持完整 PEM 和不带头尾的单行 Base64 私钥。完整 PEM 读到结束行后自动继续；`MIIEvwIB...` 这类单行 Base64 粘贴后按一次回车即可。不需要输入 `END`，也不需要按 `Control+D`。

业务代码示例：

```go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"example.com/openapi-signing-example/openapisign"
)

func main() {
	baseURL := os.Getenv("OPENAPI_BASE_URL")
	merchantID := os.Getenv("OPENAPI_MERCHANT_ID")
	if baseURL == "" || merchantID == "" {
		panic("请设置 OPENAPI_BASE_URL 和 OPENAPI_MERCHANT_ID")
	}

	uri := "/api/merchant/payment/create"
	query := map[string]string{} // 有 URL Query 时在这里放完全相同的参数

	requestData := map[string]any{
		"merchant_order_no": "ORD-001",
		"amount":             100,
		"currency_code":      "USD",
		"shipping": map[string]any{
			"name": "Zhang San",
			"address": map[string]any{
				"line1":       "No.123 Street",
				"line2":       "Room 401",
				"city":        "Guangzhou",
				"state":       "Guangdong",
				"country":     "CN",
				"postal_code": "510000",
			},
		},
	}

	// Body 只生成一次：签名和 HTTP 请求必须复用同一份数据。
	body, err := json.Marshal(requestData)
	if err != nil {
		panic(err)
	}
	timestamp := time.Now().UnixMilli()
	nonce := "这里换成每次请求唯一的随机字符串"

	canonical, err := openapisign.BuildCanonical(
		http.MethodPost, uri, query, body, timestamp, nonce,
	)
	if err != nil {
		panic(err)
	}
	privateKey, err := os.ReadFile("private_key.pem")
	if err != nil {
		panic(err)
	}
	signature, err := openapisign.Sign(canonical, privateKey)
	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		baseURL+uri,
		bytes.NewReader(body),
	)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Merchant-Id", merchantID)
	req.Header.Set("X-Timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Signature", signature)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
}
```

## 使用限制

1. `{"tags":["A","B"]}` 这类标量数组不会进入签名。需要签名的业务参数请使用对象数组。
2. 不要手工拼带多余尾零或科学计数法的数字 JSON。请用 `json.Marshal` 只生成一次 Body，并将同一份 `[]byte` 用于签名和发送。
3. 字符串中的 `&`、`=` 不会被再次编码；不要自行修改签名值。
4. 不同嵌套对象中的同名叶子 key 会重复出现且不带父级路径。请避免设计存在歧义的自定义 Body。
