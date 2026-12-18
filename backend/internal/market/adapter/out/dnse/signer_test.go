package dnse

import (
	"strings"
	"testing"
)

func TestSignatureFormat(t *testing.T) {
	got := signature("KEY", "secret", "GET", "/price/ohlc", "Date", "Fri, 15 May 2026 07:11:30 +0000", "abc123")
	for _, want := range []string{
		`Signature keyId="KEY",algorithm="hmac-sha256",headers="(request-target) date",signature="`,
		`",nonce="abc123"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
	sig := got[strings.Index(got, `signature="`)+11:]
	sig = sig[:strings.Index(sig, `"`)]
	if strings.ContainsAny(sig, "+/=") {
		t.Fatalf("signature not percent-encoded: %s", sig)
	}
	// Deterministic: same inputs, same output; different nonce changes it.
	if got != signature("KEY", "secret", "GET", "/price/ohlc", "Date", "Fri, 15 May 2026 07:11:30 +0000", "abc123") {
		t.Fatal("not deterministic")
	}
	if got == signature("KEY", "secret", "GET", "/price/ohlc", "Date", "Fri, 15 May 2026 07:11:30 +0000", "other") {
		t.Fatal("nonce must affect signature")
	}
}
