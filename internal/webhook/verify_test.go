package webhook

import "testing"

func TestVerifyGitHubSignature(t *testing.T) {
	tests := []struct {
		name            string
		secret          string
		body            []byte
		signatureHeader string
		want            bool
	}{
		{"Valid", "It's a Secret to Everybody", []byte("Hello, World!"), "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17", true},
		{"Wrong Body", "It's a Secret to Everybody", []byte("Hello, World?"), "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17", false},
		{"Wrong secret", "wrong", []byte("Hello, World!"), "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17", false},
		{"Missing Prefix", "It's a Secret to Everybody", []byte("Hello, World!"), "757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17", false},
		{"Invalid Hex", "It's a Secret to Everybody", []byte("Hello, World!"), "sha256=not-valid-hex", false},
		{"Empty-Secret", "", []byte("Hello, World!"), "sha256=757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17", false},
		{"Empty-Header", "It's a Secret to Everybody", []byte("Hello, World!"), "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := VerifyGitHubSignature(tc.secret, tc.signatureHeader, tc.body)
			if got != tc.want {
				t.Errorf("Verify(%s, %v, %s) = %t, want %t", tc.secret, tc.body, tc.signatureHeader, got, tc.want)
			}
		})
	}
}
