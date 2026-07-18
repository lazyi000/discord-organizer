package handler

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"discord-organizer/internal/store"
	"discord-organizer/web"
)

var tagStore *store.TagStore

func NewRouter() http.Handler {
	var err error
	tagStore, err = store.New()
	if err != nil {
		log.Printf("WARNING: could not init tag store: %v", err)
	}

	mux := http.NewServeMux()

	staticFS, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	mux.HandleFunc("/api/verify", handleVerifyToken)
	mux.HandleFunc("/api/extract-token", handleExtractToken)
	mux.HandleFunc("/api/guilds", handleGuilds)
	mux.HandleFunc("/api/guilds/leave", handleLeaveGuilds)
	mux.HandleFunc("/api/folders", handleFolders)
	mux.HandleFunc("/api/folders/add", handleAddToFolder)
	mux.HandleFunc("/api/tags", handleTags)
	mux.HandleFunc("/api/tags/all", handleAllTags)
	mux.HandleFunc("/api/tags/auto", handleAutoTag)

	mux.HandleFunc("/", handleIndex)

	return withCORS(mux)
}

func extractToken(r *http.Request) string {
	if tok := r.Header.Get("X-Discord-Token"); tok != "" {
		return tok
	}

	if cookie, err := r.Cookie("discord_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	return ""
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	b, _ := json.Marshal(data)
	w.Write(b)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Discord-Token")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		}

		next.ServeHTTP(w, r)
	})
}
