package auth

import "testing"

func TestHashPasswordMatchesLegacyMD5(t *testing.T) {
	const want = "f22ae4f5eacb35c993e910606a413410"
	if got := HashPassword("secret", "abc123"); got != want {
		t.Fatalf("HashPassword() = %q, want %q", got, want)
	}
}

func TestMatchPassword(t *testing.T) {
	hash := HashPassword("secret", "abc123")
	if !MatchPassword("secret", "abc123", hash) {
		t.Fatal("MatchPassword rejected the correct password")
	}
	if MatchPassword("wrong", "abc123", hash) {
		t.Fatal("MatchPassword accepted the wrong password")
	}
}

func TestNewSaltLength(t *testing.T) {
	if got := len(NewSalt()); got != 6 {
		t.Fatalf("NewSalt() length = %d, want 6", got)
	}
}
