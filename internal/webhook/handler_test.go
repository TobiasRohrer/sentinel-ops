package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TobiasRohrer/sentinel-ops/internal/queue"
)

type fakeQueue struct {
	isDup      bool
	dupErr     error
	enqueueErr error
	enqueued   []queue.JobPayload
}

func (f *fakeQueue) IsDuplicate(ctx context.Context, deliveryID string) (bool, error) {
	return f.isDup, f.dupErr
}

func (f *fakeQueue) EnqueueJob(ctx context.Context, job queue.JobPayload) error {
	if f.enqueueErr != nil {
		return f.enqueueErr
	}
	f.enqueued = append(f.enqueued, job)
	return nil
}

func TestHandleWebHook(t *testing.T) {
	validBody := `{"action":"opened","number":1,"repository":{"full_name":"org/repo"},"pull_request":{"head":{"sha":"abc123"}}}`

	tests := []struct {
		name         string
		event        string
		delivery     string
		body         string
		badSig       bool
		isDup        bool
		dupErr       error
		enqueueErr   error
		wantStatus   int
		wantEnqueued int
	}{
		{
			name:         "valid pull_request",
			event:        "pull_request",
			delivery:     "delivery-1",
			body:         validBody,
			wantStatus:   http.StatusAccepted,
			wantEnqueued: 1,
		},
		{
			name:         "duplicate delivery",
			event:        "pull_request",
			delivery:     "delivery-1",
			body:         validBody,
			isDup:        true,
			wantStatus:   http.StatusOK,
			wantEnqueued: 0,
		},
		{
			name:         "redis duplicate check error",
			event:        "pull_request",
			delivery:     "delivery-2",
			body:         validBody,
			dupErr:       errors.New("redis down"),
			wantStatus:   http.StatusInternalServerError,
			wantEnqueued: 0,
		},
		{
			name:         "redis enqueue error",
			event:        "pull_request",
			delivery:     "delivery-3",
			body:         validBody,
			enqueueErr:   errors.New("xadd failed"),
			wantStatus:   http.StatusInternalServerError,
			wantEnqueued: 0,
		},
		{
			name:       "invalid json",
			event:      "pull_request",
			delivery:   "delivery-4",
			body:       "invalid json",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unverified signature",
			event:      "pull_request",
			delivery:   "delivery-5",
			body:       validBody,
			badSig:     true,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing event header",
			event:      "",
			delivery:   "delivery-6",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing delivery header",
			event:      "pull_request",
			delivery:   "",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "non-pull_request event",
			event:      "push",
			delivery:   "delivery-7",
			body:       validBody,
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fq := &fakeQueue{
				isDup:      tc.isDup,
				dupErr:     tc.dupErr,
				enqueueErr: tc.enqueueErr,
			}
			h := &Handler{Secret: "secret", Queue: fq}

			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(tc.body))
			req.Header.Set("X-GitHub-Event", tc.event)
			req.Header.Set("X-GitHub-Delivery", tc.delivery)
			if tc.badSig {
				req.Header.Set("X-Hub-Signature-256", "sha256=wrong")
			} else {
				req.Header.Set("X-Hub-Signature-256", signPayload(h.Secret, []byte(tc.body)))
			}

			rec := httptest.NewRecorder()
			h.HandleWebHook(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tc.wantStatus)
			}
			if len(fq.enqueued) != tc.wantEnqueued {
				t.Errorf("got %d enqueued jobs, want %d", len(fq.enqueued), tc.wantEnqueued)
			}
		})
	}
}

func signPayload(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
