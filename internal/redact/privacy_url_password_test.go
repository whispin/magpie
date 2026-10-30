package redact

import (
	"strings"
	"testing"
)

// Repeating a credential in another URL field must not bypass the user's
// Passwords action, including Block. All credentials here are synthetic.
func TestPrivacyURLPasswordRepetitionNeverBypassesBlock(t *testing.T) {
	const password = "PrivacyPass9Q"
	for _, in := range []string{
		"postgres://PrivacyPass9Q:PrivacyPass9Q@database.example.invalid/app",
		"postgres://app:PrivacyPass9Q@PrivacyPass9Q.example.invalid/app",
		"postgres://app:PrivacyPass9Q@database.example.invalid/PrivacyPass9Q",
		"postgres://app:PrivacyPass9Q@database.example.invalid/app?db=PrivacyPass9Q",
		"postgres://app:PrivacyPass9Q@database.example.invalid/app?PrivacyPass9Q=yes",
		"postgres://app:PrivacyPass9Q@database.example.invalid/app#PrivacyPass9Q",
	} {
		t.Run(in, func(t *testing.T) {
			Forget()
			t.Cleanup(Forget)
			blocked := false
			out, n := Mask(in, Options{Secrets: true, Actions: map[string]string{"PASSWORD": Block}, Seen: func(hit Hit) {
				blocked = blocked || hit.Kind == "PASSWORD" && hit.Action == Block
			}})
			if n == 0 || !blocked || strings.Contains(out, password) {
				t.Fatalf("URL password bypassed block: masked=%d blocked=%v output=%q", n, blocked, out)
			}
		})
	}
}

func TestPrivacyURLPasswordRepetitionMaskedInJSON(t *testing.T) {
	Forget()
	t.Cleanup(Forget)
	for _, body := range []string{
		`{"messages":[{"role":"user","content":"postgres://app:PrivacyPass9Q@database.example.invalid/PrivacyPass9Q"}]}`,
		`{"input":[{"type":"function_call","name":"exec_command","arguments":"{\"cmd\":\"psql postgres://app:PrivacyPass9Q@database.example.invalid/app?db=PrivacyPass9Q\"}","call_id":"call_1"}]}`,
	} {
		out, n := MaskJSON([]byte(body), Options{Secrets: true})
		if n == 0 || strings.Contains(string(out), "PrivacyPass9Q") {
			t.Errorf("URL password escaped outgoing JSON: masked=%d output=%s", n, out)
		}
	}
}
