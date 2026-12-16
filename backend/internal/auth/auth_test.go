package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestSessionTokensAndCSRF(t *testing.T) {
	first, second := NewToken(), NewToken()
	if ParseToken(string(first)) != first || ParseToken(strings.Repeat("!", 43)) != "" {
		t.Fatal("token validation failed")
	}
	if first == second || first.CSRF() == second.CSRF() || first.CSRF() == string(first) ||
		len(first.Hash()) != 32 || bytes.Equal(first.Hash(), second.Hash()) || Token("").Hash() != nil {
		t.Fatal("tokens, hashes and CSRF verifiers must be distinct")
	}
}

func TestPasswordHashVerification(t *testing.T) {
	passwords := NewPasswords()
	password := "Тестовый пароль для AutoEDA"
	first, err := passwords.Hash(t.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := passwords.Hash(t.Context(), password)
	if err != nil || second == first || !strings.HasPrefix(first, argonPrefix) {
		t.Fatalf("unexpected password salt or encoding: %v", err)
	}
	if valid, err := passwords.Verify(t.Context(), first, password); err != nil || !valid {
		t.Fatalf("password verification failed: %v", err)
	}
	for _, hash := range []string{first, ""} {
		if valid, err := passwords.Verify(t.Context(), hash, "wrong"); err != nil || valid {
			t.Fatalf("invalid password matched: %v", err)
		}
	}
}
