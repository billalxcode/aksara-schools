package platform

import (
	"net/url"
	"strings"

	"go.laravel.com/config"
)

// HeaderSchoolID carries the tenant ID for API requests.
const HeaderSchoolID = "X-School-ID"

// platformSubdomains are the host prefixes the platform itself owns.
var platformSubdomains = []string{"www", "api", "admin"}

// reservedSubdomains may not become a school subdomain.
var reservedSubdomains = []string{"www", "api", "admin", "app", "mail", "status"}

// CanonicalHost normalizes a host for comparison: trimmed, lowercase, and
// without a trailing dot. The request's port is already gone.
func CanonicalHost(host string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
}

// BaseHost returns the host of APP_URL, which anchors school subdomains.
func BaseHost(cfg *config.Config) string {
	parsed, err := url.Parse(cfg.App.URL)
	if err != nil || parsed.Hostname() == "" {
		return "localhost"
	}

	return CanonicalHost(parsed.Hostname())
}

// IsPlatformHost reports whether host belongs to the platform instead of a
// school. Requests on a platform host carry no tenant.
func IsPlatformHost(host, baseHost string, env config.Environment) bool {
	if host == "" || host == baseHost {
		return true
	}
	if env == config.Local {
		switch host {
		case "localhost", "127.0.0.1", "::1":
			return true
		}
	}
	for _, prefix := range platformSubdomains {
		if host == prefix+"."+baseHost {
			return true
		}
	}

	return false
}

// IsSubdomainOf reports whether host is a subdomain of baseHost.
func IsSubdomainOf(host, baseHost string) bool {
	if host == "" || baseHost == "" || host == baseHost {
		return false
	}

	return strings.HasSuffix(host, "."+baseHost)
}

// IsReservedSubdomain reports whether label is reserved by the platform.
func IsReservedSubdomain(label string) bool {
	for _, reserved := range reservedSubdomains {
		if strings.EqualFold(label, reserved) {
			return true
		}
	}

	return false
}
