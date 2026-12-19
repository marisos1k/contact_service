package bootstrap

import (
	"cards_service/contact-service/internal/recognition"
	"embed"
	"encoding/json"
	"io"
	"net/http"
)

//go:embed web/*
var files embed.FS

func withBook(api http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		html, _ := files.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	})
	mux.Handle("GET /web/", http.FileServer(http.FS(files)))
	mux.HandleFunc("POST /recognize", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, recognition.MaxSize))
		if err != nil {
			http.Error(w, recognition.ErrPhoto.Error(), 413)
			return
		}
		c, err := recognition.Read(r.Context(), data)
		if err != nil {
			code := 503
			if err == recognition.ErrPhoto {
				code = 422
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"name": c.Name, "phone": c.Phone, "email": c.Email, "company": c.Company, "position": c.Position})
	})
	mux.Handle("/", api)
	return mux
}
