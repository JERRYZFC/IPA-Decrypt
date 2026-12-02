// Package storesession validates authenticated Store cookies imported from the
// AppleAuth bridge. It deliberately has no dependency on Store emulation
// profiles so it remains testable in a clean source checkout.
package storesession

import (
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
)

func Import(values map[string]string) (*cookiejar.Jar, error) {
	if len(values) == 0 || len(values) > 256 {
		return nil, errors.New("invalid Store cookie set")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	endpoint, err := url.Parse("https://apple.com/")
	if err != nil {
		return nil, err
	}
	cookies := make([]*http.Cookie, 0, len(values))
	for name, value := range values {
		if name == "" || strings.ContainsAny(name, "=; ,") || value == "" || strings.ContainsAny(value, ";\r\n") {
			return nil, errors.New("invalid Store cookie")
		}
		cookies = append(cookies, &http.Cookie{Name: name, Value: value, Domain: ".apple.com", Path: "/", Secure: true})
	}
	jar.SetCookies(endpoint, cookies)
	return jar, nil
}
