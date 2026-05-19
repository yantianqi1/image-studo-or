package handler

import (
	"net/http"
	"path"
	"path/filepath"
)

const frontendCacheControl = "no-cache, max-age=0, must-revalidate"

type StaticHandler struct {
	publicDir string
}

func NewStaticHandler(publicDir string) *StaticHandler {
	return &StaticHandler{publicDir: publicDir}
}

func (h *StaticHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if isFrontendRuntimeAsset(r.URL.Path) {
		w.Header().Set("Cache-Control", frontendCacheControl)
	}
	if r.URL.Path == "/" {
		http.ServeFile(w, r, filepath.Join(h.publicDir, "index.html"))
		return
	}
	http.FileServer(http.Dir(h.publicDir)).ServeHTTP(w, r)
}

func isFrontendRuntimeAsset(urlPath string) bool {
	if urlPath == "/" {
		return true
	}
	switch path.Ext(urlPath) {
	case ".css", ".html", ".js":
		return true
	default:
		return false
	}
}
