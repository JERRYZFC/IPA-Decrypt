package main

import "testing"

func TestImportStoreSession(t *testing.T) {
	state := keychain{"account": []byte(`{"email":"test@example.com","passwordToken":"token","directoryServicesIdentifier":"123","storeFront":"143441-1,34"}`)}
	if err := importStoreSession("00:00:00:00:00:01", state, map[string]string{
		"mz_at_ssl-123": "token",
		"X-Dsid":        "123",
	}); err != nil {
		t.Fatal(err)
	}
	if cookieJars["00:00:00:00:00:01"] == nil {
		t.Fatal("Store cookie jar was not installed")
	}
}

func TestImportStoreSessionRejectsIncompleteInput(t *testing.T) {
	for _, test := range []struct {
		name    string
		device  string
		state   keychain
		cookies map[string]string
	}{
		{"device", "", keychain{"account": []byte("{}")}, map[string]string{"X-Dsid": "1"}},
		{"account", "device", keychain{}, map[string]string{"X-Dsid": "1"}},
		{"cookies", "device", keychain{"account": []byte("{}")}, nil},
		{"cookie-name", "device", keychain{"account": []byte("{}")}, map[string]string{"bad;name": "1"}},
		{"cookie-value", "device", keychain{"account": []byte("{}")}, map[string]string{"X-Dsid": "bad\nvalue"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := importStoreSession(test.device, test.state, test.cookies); err == nil {
				t.Fatal("accepted incomplete Store session")
			}
		})
	}
}
