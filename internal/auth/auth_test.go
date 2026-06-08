package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("supersecret")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "supersecret" {
		t.Fatal("hash must not equal plaintext")
	}
	if !CheckPassword(hash, "supersecret") {
		t.Error("CheckPassword should succeed for correct password")
	}
	if CheckPassword(hash, "wrong") {
		t.Error("CheckPassword should fail for wrong password")
	}
}

func TestTokenAndHash(t *testing.T) {
	tok, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if len(tok) != 64 {
		t.Errorf("token hex length = %d, want 64", len(tok))
	}
	h1 := HashToken(tok)
	h2 := HashToken(tok)
	if h1 != h2 {
		t.Error("HashToken must be deterministic")
	}
	if h1 == tok {
		t.Error("hash must differ from token")
	}
}

func TestValidateSlug(t *testing.T) {
	cases := []struct {
		slug string
		want string
	}{
		{"micheal", ""},
		{"micheal-meyer", ""},
		{"ab", "length"},
		{"this-slug-is-far-too-long-to-be-accepted-here", "length"},
		{"Micheal", "characters"},
		{"hello_world", "characters"},
		{"has space", "characters"},
		{"admin", "reserved"},
		{"albums", "reserved"},
		{"api", "reserved"},
	}
	for _, c := range cases {
		if got := ValidateSlug(c.slug); got != c.want {
			t.Errorf("ValidateSlug(%q) = %q, want %q", c.slug, got, c.want)
		}
	}
}
