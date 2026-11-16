package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return string(b)
}

func TestLoadText(t *testing.T) {
	p, err := Load(fixture(t, "policy.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Allows("ntp1.corp.example.com") || !p.Allows("NTP2.Corp.Example.COM") {
		t.Error("text policy should allow both corp sources, case-insensitively")
	}
	if p.Allows("time1.google.com") {
		t.Error("text policy must not allow google source")
	}
}

func TestLoadJSON(t *testing.T) {
	p, err := Load(fixture(t, "policy.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Allows("ntp1.corp.example.com") {
		t.Error("JSON policy should allow ntp1")
	}
}

func TestLoadJSONArray(t *testing.T) {
	p, err := Load(`["a.example.com", "b.example.com"]`)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Allows("b.example.com") {
		t.Error("array policy should allow b.example.com")
	}
}

func TestLoadEmptyFails(t *testing.T) {
	if _, err := Load("# only a comment\n"); err == nil {
		t.Error("comment-only policy should fail")
	}
}
