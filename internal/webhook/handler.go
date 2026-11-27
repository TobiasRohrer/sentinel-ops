package webhook

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/TobiasRohrer/sentinel-ops/internal/queue"
	"github.com/google/uuid"
)

type Handler struct {
	Secret string
	Queue  JobQueue
}

type PullRequestPayload struct {
	Action      string      `json:"action"`
	Number      int         `json:"number"`
	Repository  Repository  `json:"repository"`
	PullRequest PullRequest `json:"pull_request"`
}

type Repository struct {
	FullName string `json:"full_name"`
}

type PullRequest struct {
	Head Head `json:"head"`
}

type Head struct {
	SHA string `json:"sha"`
}

type JobQueue interface {
	IsDuplicate(ctx context.Context, deliveryID string) (bool, error)
	EnqueueJob(ctx context.Context, job queue.JobPayload) error
}

func (h *Handler) HandleWebHook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		w.WriteHeader(400)
		return
	}
	sig := r.Header.Get("X-Hub-Signature-256")
	verified := VerifyGitHubSignature(h.Secret, sig, body)
	if !verified {
		w.WriteHeader(401)
		return
	}
	devHead := r.Header.Get("X-GitHub-Delivery")
	eventHead := r.Header.Get("X-GitHub-Event")
	if eventHead == "" || devHead == "" {
		w.WriteHeader(400)
		return
	}
	if eventHead != "pull_request" {
		w.WriteHeader(200)
		return
	}
	var payload PullRequestPayload
	if er := json.Unmarshal(body, &payload); er != nil {
		w.WriteHeader(400)
		return
	}
	log.Println(payload.Action)
	log.Println(payload.Number)
	log.Println(payload.PullRequest)
	log.Println(payload.Repository.FullName)
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	dup, err := h.Queue.IsDuplicate(ctx, devHead)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	if dup {
		log.Println(dup)
		w.WriteHeader(200)
		return
	}
	job := queue.JobPayload{JobID: uuid.NewString(), DeliveryID: devHead, Repo: payload.Repository.FullName, PRNumber: payload.Number, Action: payload.Action, CommitSHA: payload.PullRequest.Head.SHA}
	err = h.Queue.EnqueueJob(ctx, job)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(202)
	return
}
