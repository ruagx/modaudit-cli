package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAuditClean(t *testing.T) {
	data := []byte("module example.com/app\n\ngo 1.22\n\nrequire (\n\texample.com/lib v1.2.3\n)\n")
	issues := Audit(data)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %#v", issues)
	}
}

func TestAuditMissingVersion(t *testing.T) {
	data := []byte("module example.com/app\n\nrequire (\n\texample.com/lib\n)\n")
	issues := Audit(data)
	if len(issues) != 1 {
		t.Fatalf("expected one issue, got %#v", issues)
	}
	if issues[0].Kind != kindMissingVersion {
		t.Fatalf("unexpected kind: %s", issues[0].Kind)
	}
	if issues[0].Module != "example.com/lib" {
		t.Fatalf("unexpected module: %s", issues[0].Module)
	}
}

func TestAuditReplaceDirective(t *testing.T) {
	data := []byte("module example.com/app\n\nreplace example.com/lib => ../lib\n")
	issues := Audit(data)
	if len(issues) != 1 || issues[0].Kind != kindReplace {
		t.Fatalf("expected replace issue, got %#v", issues)
	}
}

func TestEscapeModulePath(t *testing.T) {
	got := escapeModulePath("github.com/Example/Module")
	want := "github.com/!example/!module"
	if got != want {
		t.Fatalf("escapeModulePath() = %q, want %q", got, want)
	}
}

func TestProxyLatest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/github.com/!example/!module/@latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"Version":"v1.4.0"}`)
	}))
	defer server.Close()
	client := newProxyClient(server.URL, time.Second)
	got, err := client.Latest(context.Background(), "github.com/Example/Module")
	if err != nil {
		t.Fatal(err)
	}
	if got != "v1.4.0" {
		t.Fatalf("Latest() = %q, want v1.4.0", got)
	}
}

func TestRunReportsMissingVersion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "go.mod")
	data := []byte("module example.com/app\n\nrequire example.com/lib\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	var errOut strings.Builder
	code := run([]string{dir}, &out, &errOut)
	if code != 1 {
		t.Fatalf("run() = %d, want 1; stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), kindMissingVersion) {
		t.Fatalf("output missing issue kind: %s", out.String())
	}
}

func TestRunStrictReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "go.mod")
	data := []byte("module example.com/app\n\nreplace example.com/lib => ../lib\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	var errOut strings.Builder
	code := run([]string{"--strict", dir}, &out, &errOut)
	if code != 1 {
		t.Fatalf("run() = %d, want 1", code)
	}
}
