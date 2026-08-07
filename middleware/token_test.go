package middleware

import (
	"testing"
)

func TestGenerateCSPRNGToken(t *testing.T) {
	token, err := GenerateCSPRNGToken(32)
	if err != nil {
		t.Fatalf("Token could not generated: %v", err)
	}
	if len(token) == 0 {
		t.Fatal("Token is empty!")
	}
	t.Logf("Generated Token: %s", token)
}
