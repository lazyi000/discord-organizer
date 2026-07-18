package handler

import (
	"io"
	"net/http"
	"strings"

	"discord-organizer/internal/api"
	"discord-organizer/internal/model"
	"discord-organizer/internal/token"
	"discord-organizer/web"
)

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	f, err := web.TemplateFS.Open("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}
	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "failed to read template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func handleVerifyToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, model.AuthResponse{Success: false, Error: "method not allowed"})
		return
	}

	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Token) == "" {
		writeJSON(w, http.StatusBadRequest, model.AuthResponse{Success: false, Error: "token is required"})
		return
	}

	tok := strings.TrimSpace(req.Token)

	if len(tok) < 50 {
		writeJSON(w, http.StatusBadRequest, model.AuthResponse{Success: false, Error: "invalid token format"})
		return
	}

	client := api.NewClient(tok)
	user, err := client.GetMe()
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, model.AuthResponse{Success: false, Error: err.Error()})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "discord_token",
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, model.AuthResponse{
		Success:  true,
		Username: user.Username,
	})
}

func handleExtractToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, model.TokenResponse{Success: false, Error: "method not allowed"})
		return
	}

	tok, err := token.TryExtractToken()
	if err != nil {
		writeJSON(w, http.StatusNotFound, model.TokenResponse{Success: false, Error: err.Error()})
		return
	}

	client := api.NewClient(tok)
	user, err := client.GetMe()
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, model.TokenResponse{Success: false, Error: "invalid extracted token"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "discord_token",
		Value:    tok,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, model.TokenResponse{
		Success: true,
		Token:   tok,
	})

	_ = user
}
