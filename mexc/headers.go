package mexc

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"log"
	"strconv"
	"time"
)

type SDKOptions struct {
	AuthToken     string
	UserAgent     *string
	CustomHeaders map[string]string
}

type cryptoSignature struct {
	Time string
	Sign string
}

func mexcCrypto(key string, obj any) cryptoSignature {
	now := time.Now().UnixMilli()
	timeStr := strconv.FormatInt(now, 10)

	h := md5.Sum([]byte(key + timeStr))
	g := hex.EncodeToString(h[:])[7:]

	bodyBytes, _ := json.Marshal(obj)
	signSrc := timeStr + string(bodyBytes) + g

	h2 := md5.Sum([]byte(signSrc))
	sign := hex.EncodeToString(h2[:])

	return cryptoSignature{Time: timeStr, Sign: sign}
}

func GenerateHeaders(options SDKOptions, includeAuth bool, requestBody any) map[string]string {
	headers := cloneMap(DefaultHeaders)

	if options.UserAgent != nil && *options.UserAgent != "" {
		headers["user-agent"] = *options.UserAgent
	}

	if options.CustomHeaders != nil {
		for k, v := range options.CustomHeaders {
			headers[k] = v
		}
	}

	if includeAuth {
		headers["authorization"] = options.AuthToken

		if requestBody != nil {
			signature := mexcCrypto(options.AuthToken, requestBody)
			headers["x-mxc-nonce"] = signature.Time
			headers["x-mxc-sign"] = signature.Sign

			if b, err := json.Marshal(requestBody); err == nil {
				log.Printf("🔐 MEXC signature debug:\n  Timestamp: %s\n  Signature: %s\n  Request body: %s\n",
					signature.Time, signature.Sign, string(b))
			} else {
				log.Printf("🔐 MEXC signature debug:\n  Timestamp: %s\n  Signature: %s\n  Request body: <marshal error: %v>\n",
					signature.Time, signature.Sign, err)
			}
		}
	}

	return headers
}

func GenerateAuthHeaders(options SDKOptions, requestBody any) map[string]string {
	return GenerateHeaders(options, true, requestBody)
}

func cloneMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
