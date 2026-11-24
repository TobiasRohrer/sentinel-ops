package webhook

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type Handler struct {
	Secret string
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
	w.WriteHeader(202)
	return
}
