package bootstrap

import (
	_ "embed"
	"net/http"

	swaggerFiles "github.com/swaggo/files/v2"
)

//go:embed contacts.swagger.json
var swaggerJSON []byte

//go:embed swagger.html
var swaggerPage []byte

//go:embed imports.swagger.json
var importsJSON []byte

func withSwagger(gateway http.Handler) http.Handler {
	return swaggerHandler(gateway, swaggerJSON)
}

func ImportSwagger(gateway http.Handler) http.Handler {
	return swaggerHandler(gateway, importsJSON)
}

func swaggerHandler(gateway http.Handler, spec []byte) http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(spec)
	})
	assets := http.StripPrefix("/docs/", http.FileServer(http.FS(swaggerFiles.FS)))
	router.HandleFunc("/docs/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/docs/" || r.URL.Path == "/docs/index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(swaggerPage)
			return
		}
		assets.ServeHTTP(w, r)
	})
	router.Handle("/", gateway)
	return router
}
