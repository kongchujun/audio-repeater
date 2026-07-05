package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:web/dist
var distFS embed.FS

var dataDir string

func main() {
	addr := flag.String("addr", ":8090", "listen address")
	flag.StringVar(&dataDir, "data", "./data", "data directory (db + media files)")
	flag.Parse()

	loadDotEnv()

	if err := os.MkdirAll(filepath.Join(dataDir, "media"), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := openDB(filepath.Join(dataDir, "app.db")); err != nil {
		log.Fatal(err)
	}
	ensureAdmin()

	mux := http.NewServeMux()

	// auth
	mux.HandleFunc("POST /api/login", handleLogin)
	mux.HandleFunc("POST /api/logout", handleLogout)
	mux.Handle("GET /api/me", requireUser(handleMe))

	// player (any logged-in user)
	mux.Handle("GET /api/tracks", requireUser(handleListTracks))
	mux.Handle("GET /api/tracks/{id}/audio", requireUser(handleTrackAudio))
	mux.Handle("GET /api/tracks/{id}/subtitles", requireUser(handleTrackSubtitles))
	mux.Handle("POST /api/explain", requireUser(handleExplain))

	// admin
	mux.Handle("POST /api/tracks", requireAdmin(handleUploadTrack))
	mux.Handle("DELETE /api/tracks/{id}", requireAdmin(handleDeleteTrack))
	mux.Handle("GET /api/users", requireAdmin(handleListUsers))
	mux.Handle("POST /api/users", requireAdmin(handleCreateUser))
	mux.Handle("DELETE /api/users/{id}", requireAdmin(handleDeleteUser))

	mux.Handle("/", spaHandler())

	log.Printf("listening on %s (data dir: %s)", *addr, dataDir)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// spaHandler serves the embedded Vue build, falling back to index.html for
// client-side routes.
func spaHandler() http.Handler {
	dist, err := fs.Sub(distFS, "web/dist")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" {
			if f, err := dist.Open(p); err == nil {
				f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(dist, "index.html")
		if err != nil {
			http.Error(w, "frontend not built", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(index)
	})
}
