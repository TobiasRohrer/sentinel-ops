package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

func VerifyGitHubSignature(secret, signatureHeader string, body []byte) bool {
	if secret == "" || signatureHeader == "" {
		return false
	}

	hexSig, ok := strings.CutPrefix(signatureHeader, "sha256=")
	if !ok {
		return false
	}

	decHeader, err := hex.DecodeString(hexSig)

	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	digest := mac.Sum(nil)

	return subtle.ConstantTimeCompare(decHeader, digest) == 1
}
