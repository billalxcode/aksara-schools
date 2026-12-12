package platform_test

import (
	"testing"

	"go.laravel.com/config"

	"app/modules/platform"
)

func TestCanonicalHost(t *testing.T) {
	cases := map[string]string{
		" Demo.Example.COM ": "demo.example.com",
		"demo.example.com.":  "demo.example.com",
		"":                   "",
	}

	for host, want := range cases {
		if got := platform.CanonicalHost(host); got != want {
			t.Errorf("CanonicalHost(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestBaseHost(t *testing.T) {
	cfg := &config.Config{App: config.App{URL: "https://sekolah.example.com:8443/app"}}

	if got := platform.BaseHost(cfg); got != "sekolah.example.com" {
		t.Fatalf("BaseHost() = %q, want %q", got, "sekolah.example.com")
	}
}

func TestIsPlatformHost(t *testing.T) {
	base := "example.com"

	cases := []struct {
		host string
		env  config.Environment
		want bool
	}{
		{"example.com", config.Production, true},
		{"www.example.com", config.Production, true},
		{"api.example.com", config.Production, true},
		{"admin.example.com", config.Production, true},
		{"demo.example.com", config.Production, false},
		{"localhost", config.Local, true},
		{"127.0.0.1", config.Local, true},
		{"localhost", config.Production, false},
		{"", config.Production, true},
	}

	for _, tc := range cases {
		if got := platform.IsPlatformHost(tc.host, base, tc.env); got != tc.want {
			t.Errorf("IsPlatformHost(%q, %q, %q) = %v, want %v", tc.host, base, tc.env, got, tc.want)
		}
	}
}

func TestIsSubdomainOf(t *testing.T) {
	base := "example.com"

	for host, want := range map[string]bool{
		"demo.example.com":      true,
		"a.demo.example.com":    true,
		"example.com":           false,
		"demo.example.com.evil": false,
		"demo.example.org":      false,
		"":                      false,
	} {
		if got := platform.IsSubdomainOf(host, base); got != want {
			t.Errorf("IsSubdomainOf(%q, %q) = %v, want %v", host, base, got, want)
		}
	}
}

func TestIsReservedSubdomain(t *testing.T) {
	reserved := []string{"www", "api", "admin", "app", "mail", "status"}

	for _, label := range reserved {
		if !platform.IsReservedSubdomain(label) {
			t.Errorf("IsReservedSubdomain(%q) = false, want true", label)
		}
	}

	for _, label := range []string{"demo", "sman-1", ""} {
		if platform.IsReservedSubdomain(label) {
			t.Errorf("IsReservedSubdomain(%q) = true, want false", label)
		}
	}
}
