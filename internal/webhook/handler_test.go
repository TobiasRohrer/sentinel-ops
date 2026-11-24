package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleWebHook(t *testing.T) {
	validBody := `{"action":"opened","number":1,"repository":{"full_name":"org/repo"},"pull_request":{"head":{"sha":"abc123"}}}`
	tests := []struct {
		name     string
		event    string
		delivery string
		body     string
		badSig   bool
		want     int
	}{
		{"valid", "pull_request", "TEST", validBody, false, http.StatusAccepted},
		{"invalid json", "pull_request", "TEST", "invalid json", false, http.StatusBadRequest},
		{"unverified sig", "pull_request", "TEST", validBody, true, http.StatusUnauthorized},
		{"empty event/delivery", "", "", validBody, false, http.StatusBadRequest},
		{"non-pull_request event", "event", "TEST", validBody, false, http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := Handler{Secret: "secret"}
			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(tc.body))
			req.Header.Set("X-GitHub-Event", tc.event)
			req.Header.Set("X-GitHub-Delivery", tc.delivery)
			if !tc.badSig {
				req.Header.Set("X-Hub-Signature-256", signPayload(h.Secret, []byte(tc.body)))
			} else {
				req.Header.Set("X-Hub-Signature-256", signPayload(h.Secret, []byte("")))
			}

			rec := httptest.NewRecorder()
			h.HandleWebHook(rec, req)

			if rec.Code != tc.want {
				t.Errorf("got status %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func signPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
