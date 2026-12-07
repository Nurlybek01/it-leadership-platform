package httpapi

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"backend/internal/config"
)

func TestFileSignatureBindsStudentIdentity(t *testing.T) {
	api := &API{cfg: config.Config{JWTSecret: []byte("test-secret-long-enough-for-hmac")}}
	exp := time.Now().Add(time.Hour).Unix()
	id := "attachment-id"

	requestURL := "/api/files/" + id + "?" + url.Values{
		"exp": {strconv.FormatInt(exp, 10)},
		"uid": {"student-one"},
		"sig": {api.sign(id, exp, "student-one")},
	}.Encode()
	request := httptest.NewRequest("GET", requestURL, nil)
	if !api.verifySignature(id, request) {
		t.Fatal("student-specific signature should be valid")
	}

	query := request.URL.Query()
	query.Set("uid", "student-two")
	request.URL.RawQuery = query.Encode()
	if api.verifySignature(id, request) {
		t.Fatal("signature should not be valid for a different student")
	}
}

func TestVerifySignatureAcceptsExistingUnattributedURLs(t *testing.T) {
	api := &API{cfg: config.Config{JWTSecret: []byte("test-secret-long-enough-for-hmac")}}
	exp := time.Now().Add(time.Hour).Unix()
	id := "attachment-id"

	tests := []struct {
		name string
		sig  string
	}{
		{name: "current signature", sig: api.sign(id, exp, "")},
		{name: "previous signature format", sig: api.signLegacy(id, exp)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestURL := "/api/files/" + id + "?" + url.Values{
				"exp": {strconv.FormatInt(exp, 10)},
				"sig": {tt.sig},
			}.Encode()
			request := httptest.NewRequest("GET", requestURL, nil)
			if !api.verifySignature(id, request) {
				t.Fatal("unattributed signature should be valid")
			}
		})
	}
}
