package config

import "testing"

func TestCheckSecurity(t *testing.T) {
	ok := Config{AppEnv: "production", JWTSecret: "k3j9x0v8q2m5n7b1c4z6a8s0d2f4g6h8j0", TrustedProxies: []string{"10.0.0.0/8", "::1"}}
	cases := []struct {
		name string
		mod  func(*Config)
		fail bool
	}{
		{"real production secrets pass", func(*Config) {}, false},
		{"example JWT secret in production", func(c *Config) { c.JWTSecret = "change-me-change-me-change-me-change-me" }, true},
		{"example admin password in production", func(c *Config) { c.SeedAdminEmail = "a@b.c"; c.SeedAdminPassword = "change-me-admin" }, true},
		{"example admin password without a seed admin", func(c *Config) { c.SeedAdminPassword = "change-me-admin" }, false},
		{"example secrets in development", func(c *Config) { c.AppEnv = "development"; c.JWTSecret = "change-me-change-me-change-me-change-me" }, false},
		{"bad trusted proxy", func(c *Config) { c.TrustedProxies = []string{"10.0.0.0/99"} }, true},
	}
	for _, tc := range cases {
		c := ok
		tc.mod(&c)
		if err := c.checkSecurity(); (err != nil) != tc.fail {
			t.Errorf("%s: err = %v, want failure %v", tc.name, err, tc.fail)
		}
	}
}
