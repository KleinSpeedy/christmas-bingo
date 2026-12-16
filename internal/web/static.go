package web

import (
	"bytes"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:build
var frontend embed.FS

// spa handler for index path
func Handler(api http.Handler) (http.Handler, error) {
	files, err := fs.Sub(frontend, "build")
	if err != nil {
		return nil, err
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAPIPath(r.URL.Path) {
			api.ServeHTTP(w, r)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "." || name == "" {
			name = "index.html"
		}

		info, err := fs.Stat(files, name)
		if err != nil || info.IsDir() {
			name = "index.html"
		}

		content, err := fs.ReadFile(files, name)
		if err != nil {
			http.Error(w, "Frontend assets are unavailable", http.StatusInternalServerError)
			return
		}

		contentType := mime.TypeByExtension(path.Ext(name))
		if contentType == "" {
			contentType = http.DetectContentType(content)
		}

		w.Header().Set("Content-Type", contentType)
		http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
	}), nil
}

func isAPIPath(requestPath string) bool {
	return requestPath == "/api" ||
		strings.HasPrefix(requestPath, "/api/") ||
		requestPath == "/docs" ||
		strings.HasPrefix(requestPath, "/docs/") ||
		strings.HasPrefix(requestPath, "/openapi.") ||
		requestPath == "/schemas" ||
		strings.HasPrefix(requestPath, "/schemas/")
}
