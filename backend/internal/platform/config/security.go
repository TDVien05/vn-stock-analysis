package config

import (
	"fmt"
	"net"
	"strings"
)

// examplePlaceholder starts every secret in .env.example; a real deploy must replace them.
const examplePlaceholder = "change-me"

// checkSecurity rejects settings that are unsafe to run with: bad trusted-proxy entries always, and
// the placeholder secrets of .env.example in production.
func (c Config) checkSecurity() error {
	for _, p := range c.TrustedProxies {
		if net.ParseIP(p) == nil {
			if _, _, err := net.ParseCIDR(p); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR", p)
			}
		}
	}
	if c.AppEnv != "production" {
		return nil
	}
	if strings.Contains(c.JWTSecret, examplePlaceholder) {
		return fmt.Errorf("JWT_SECRET is still the example value; set a random secret in production")
	}
	if c.SeedAdminEmail != "" && strings.Contains(c.SeedAdminPassword, examplePlaceholder) {
		return fmt.Errorf("SEED_ADMIN_PASSWORD is still the example value; set a real password in production")
	}
	return nil
}
