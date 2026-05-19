package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticHandlerSetsNoCacheForFrontendAssets(t *testing.T) {
	publicDir := t.TempDir()
	jsDir := filepath.Join(publicDir, "js")
	if err := os.Mkdir(jsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jsDir, "app.js"), []byte("export {};"), 0o644); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/js/app.js", nil)
	response := httptest.NewRecorder()
	NewStaticHandler(publicDir).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	want := "no-cache, max-age=0, must-revalidate"
	if got := response.Header().Get("Cache-Control"); got != want {
		t.Fatalf("Cache-Control = %q, want %q", got, want)
	}
}

func TestIndexUsesVersionedRuntimeAssets(t *testing.T) {
	indexHTML, err := os.ReadFile(filepath.Join("..", "..", "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}

	checks := [][]byte{
		[]byte(`href="/styles.css?v=`),
		[]byte(`src="/js/app.js?v=`),
	}
	for _, check := range checks {
		if !bytes.Contains(indexHTML, check) {
			t.Fatalf("index.html missing versioned asset reference %q", string(check))
		}
	}
}
