package main

import (
	"bytes"
	"strings"
	"testing"
)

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

func TestPrintUsage(t *testing.T) {
	var buf bytes.Buffer
	printUsage(&buf)

	out := buf.String()
	for _, want := range []string{"findy - search public profile URLs", "findy [username]", "-h, --help", "findy eshayat"} {
		if !strings.Contains(out, want) {
			t.Fatalf("usage output missing %q\n%s", want, out)
		}
	}
}
