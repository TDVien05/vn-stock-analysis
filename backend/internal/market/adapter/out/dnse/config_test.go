package dnse

import (
	"testing"
)

func TestConfigDefaultsAndTLSOnly(t *testing.T) {
	c := Config{Env: "sandbox", RatePerSecond: 1}
	if err := c.normalize(); err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "https://sb-openapi.dnse.com.vn" || c.WSURL != "wss://ws-sb-openapi.dnse.com.vn" {
		t.Fatalf("sandbox hosts wrong: %s %s", c.BaseURL, c.WSURL)
	}
	bad := Config{Env: "sandbox", BaseURL: "http://sb-openapi.dnse.com.vn", RatePerSecond: 1}
	if bad.normalize() == nil {
		t.Fatal("http:// base URL must be rejected")
	}
	bad = Config{Env: "sandbox", WSURL: "ws://x", RatePerSecond: 1}
	if bad.normalize() == nil {
		t.Fatal("ws:// URL must be rejected")
	}
	if (&Config{Env: "uat", RatePerSecond: 1}).normalize() == nil {
		t.Fatal("unknown env must be rejected")
	}
}
