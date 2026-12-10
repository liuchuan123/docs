package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"example.com/openapi-signing-example/openapisign"
)

func main() {
	body := []byte(`{
  "shipping": {
    "name": "Zhang San",
    "address": {
      "line1": "No.123 Street",
      "city": "Guangzhou",
      "state": "Guangdong",
      "country": "CN",
      "postal_code": "510000",
      "line2": "Room 401"
    }
  }
}`)

	const (
		method    = "POST"
		uri       = "/api/merchant/payment/create"
		timestamp = int64(1724461200000)
		nonce     = "a3f7b2c1d4e5"
	)

	query := map[string]string{}

	canonicalBody, err := openapisign.CanonicalBody(body)
	if err != nil {
		panic(err)
	}

	bodyHash, err := openapisign.BodyHash(body)
	if err != nil {
		panic(err)
	}

	canonical, err := openapisign.BuildCanonical(
		method,
		uri,
		query,
		body,
		timestamp,
		nonce,
	)
	if err != nil {
		panic(err)
	}

	privateKeyPEM := readPrivateKey()

	signature, err := openapisign.Sign(canonical, privateKeyPEM)
	if err != nil {
		panic(err)
	}

	fmt.Println("BODY:")
	fmt.Println(string(body))

	fmt.Println("\nBODY_CANONICAL_STRING:")
	fmt.Println(canonicalBody)

	fmt.Println("\nBODY_SHA256:")
	fmt.Println(bodyHash)

	fmt.Println("\nCANONICAL_STRING:")
	fmt.Println(canonical)

	fmt.Println("\nCANONICAL_STRING_QUOTED:")
	fmt.Printf("%q\n", canonical)

	fmt.Println("\nSIGNATURE_BASE64:")
	fmt.Println(signature)
}

func readPrivateKey() []byte {
	fmt.Fprintln(os.Stderr, "请输入私钥：")
	fmt.Fprintln(os.Stderr, "- 完整 PEM：粘贴到 END PRIVATE KEY 行后自动继续")
	fmt.Fprintln(os.Stderr, "- 单行 Base64（如 MIIEvwIB...）：粘贴后按一次回车")

	scanner := bufio.NewScanner(os.Stdin)
	lines := make([]string, 0)
	finished := false
	pemMode := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if len(lines) == 0 {
			pemMode = strings.HasPrefix(line, "-----BEGIN ")
		}
		lines = append(lines, line)
		if !pemMode {
			finished = true
			break
		}
		if pemMode && (line == "-----END PRIVATE KEY-----" || line == "-----END RSA PRIVATE KEY-----") {
			finished = true
			break
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	if len(lines) == 0 {
		panic("私钥不能为空")
	}
	if pemMode {
		if !finished {
			panic("没有读取到 PEM 私钥结束行")
		}
		return []byte(strings.Join(lines, "\n") + "\n")
	}

	rawBase64 := strings.Join(lines, "")
	if _, err := base64.StdEncoding.DecodeString(rawBase64); err != nil {
		panic("私钥内容不是合法 Base64: " + err.Error())
	}
	return []byte("-----BEGIN PRIVATE KEY-----\n" + rawBase64 + "\n-----END PRIVATE KEY-----\n")
}
