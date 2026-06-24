package main

import "testing"

func TestBuildProfileURL(t *testing.T) {
	got := buildProfileURL("https://t.me/{username}", "@eshayat/")
	want := "https://t.me/eshayat"
	if got != want {
		t.Fatalf("buildProfileURL() = %q, want %q", got, want)
	}
}

func TestLooksLikeProfile(t *testing.T) {
	if looksLikeProfile(404, "https://example.com/user", []byte("page not found")) {
		t.Fatal("expected 404 to be rejected")
	}

	if looksLikeProfile(200, "https://example.com/login", []byte("<html>ok</html>")) {
		t.Fatal("expected login redirect to be rejected")
	}

	if !looksLikeProfile(200, "https://example.com/user", []byte("<html>hello</html>")) {
		t.Fatal("expected generic 200 page to be accepted")
	}
}
