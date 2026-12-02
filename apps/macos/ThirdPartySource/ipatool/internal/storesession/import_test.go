package storesession

import (
	"net/url"
	"testing"
)

func TestImport(t *testing.T) {
	jar, err := Import(map[string]string{
		"mz_at_ssl-123": "token",
		"X-Dsid":        "123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(jar.Cookies(mustURL(t, "https://buy.itunes.apple.com/"))) != 2 {
		t.Fatal("Store cookies were not installed for Apple subdomains")
	}
}

func mustURL(t *testing.T, value string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestImportRejectsIncompleteInput(t *testing.T) {
	for _, cookies := range []map[string]string{
		nil,
		{"bad;name": "1"},
		{"X-Dsid": "bad\nvalue"},
	} {
		if _, err := Import(cookies); err == nil {
			t.Fatalf("accepted invalid cookie set: %#v", cookies)
		}
	}
}
