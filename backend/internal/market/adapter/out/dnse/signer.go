package dnse

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// signature builds the X-Signature header value. Signing string (body excluded):
//
//	(request-target): <method lowercase> <path without query>
//	<dateHeader lowercase>: <RFC 1123 date>
//	nonce: <nonce>
//
// HMAC-SHA256 with the secret, base64, then only + / = are percent-encoded.
// Follows the official SDK (python/dnse/api/common.py); the docs page is ambiguous about the nonce line.
func signature(apiKey, secret, method, path, dateHeader, date, nonce string) string {
	signingString := "(request-target): " + strings.ToLower(method) + " " + path + "\n" +
		strings.ToLower(dateHeader) + ": " + date + "\nnonce: " + nonce
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingString))
	enc := url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	return fmt.Sprintf(`Signature keyId="%s",algorithm="hmac-sha256",headers="(request-target) %s",signature="%s",nonce="%s"`,
		apiKey, strings.ToLower(dateHeader), enc, nonce)
}

func newNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil // 32 hex chars, no hyphens, like uuid4().hex
}

func rfc1123(t time.Time) string { return t.UTC().Format("Mon, 02 Jan 2006 15:04:05 -0700") }
