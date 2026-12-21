package config

import "testing"

func TestGoogleValidate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		g        Google
		wantErr  bool
		wantRedr string
	}{
		{"off", Google{}, false, ""},
		{"only id", Google{GoogleClientID: "i"}, true, ""},
		{"only secret", Google{GoogleClientSecret: "s"}, true, ""},
		{"default redirect", Google{GoogleClientID: "i", GoogleClientSecret: "s"}, false, "http://localhost:3000/api/v1/auth/google/callback"},
		{"explicit redirect", Google{GoogleClientID: "i", GoogleClientSecret: "s", GoogleRedirectURL: "https://x.vn/cb"}, false, "https://x.vn/cb"},
		{"bad redirect", Google{GoogleClientID: "i", GoogleClientSecret: "s", GoogleRedirectURL: "javascript:1"}, true, ""},
	} {
		err := tc.g.validate("http://localhost:3000/")
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v", tc.name, err)
		}
		if err == nil && tc.wantRedr != "" && tc.g.GoogleRedirectURL != tc.wantRedr {
			t.Errorf("%s: redirect = %q", tc.name, tc.g.GoogleRedirectURL)
		}
	}
}
