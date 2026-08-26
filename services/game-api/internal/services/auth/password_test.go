package auth

import "testing"

func TestHashAndCheck(t *testing.T) {
	hash, err := HashPassword("hunter2")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if hash == "hunter2" {
		t.Fatal("hash should not equal plaintext")
	}
	if !CheckPassword(hash, "hunter2") {
		t.Error("correct password should verify")
	}
	if CheckPassword(hash, "wrongpassword") {
		t.Error("wrong password should not verify")
	}
}

func TestHashUniqueness(t *testing.T) {
	h1, _ := HashPassword("same")
	h2, _ := HashPassword("same")
	if h1 == h2 {
		t.Error("same password should produce different hashes (random salt)")
	}
}

func TestEmptyPassword(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "") {
		t.Error("empty password should verify against its own hash")
	}
	if CheckPassword(hash, "notempty") {
		t.Error("non-empty password should not verify against empty hash")
	}
}
