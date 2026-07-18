package handler

import (
	"net/http"

	"discord-organizer/internal/api"
	"discord-organizer/internal/model"
)

func handleFolders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, model.FoldersResponse{Success: false, Error: "method not allowed"})
		return
	}

	tok := extractToken(r)
	if tok == "" {
		writeJSON(w, http.StatusUnauthorized, model.FoldersResponse{Success: false, Error: "no token provided"})
		return
	}

	client := api.NewClient(tok)
	folders, err := client.GetFolders()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.FoldersResponse{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, model.FoldersResponse{
		Success: true,
		Folders: folders,
	})
}

func handleAddToFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, model.ActionResult{Success: false, Error: "method not allowed"})
		return
	}

	tok := extractToken(r)
	if tok == "" {
		writeJSON(w, http.StatusUnauthorized, model.ActionResult{Success: false, Error: "no token provided"})
		return
	}

	var req model.FolderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ActionResult{Success: false, Error: "invalid request body"})
		return
	}

	if len(req.GuildIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, model.ActionResult{Success: false, Error: "no guild ids provided"})
		return
	}

	client := api.NewClient(tok)
	err := client.AddGuildsToFolder(req.FolderID, req.GuildIDs, req.FolderName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.ActionResult{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, model.ActionResult{
		Success: true,
		Total:   len(req.GuildIDs),
		Done:    len(req.GuildIDs),
	})
}
