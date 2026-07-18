package handler

import (
	"net/http"

	"discord-organizer/internal/api"
	"discord-organizer/internal/model"
)

func handleGuilds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, model.GuildsResponse{Success: false, Error: "method not allowed"})
		return
	}

	tok := extractToken(r)
	if tok == "" {
		writeJSON(w, http.StatusUnauthorized, model.GuildsResponse{Success: false, Error: "no token provided"})
		return
	}

	client := api.NewClient(tok)
	guilds, err := client.GetGuilds()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.GuildsResponse{Success: false, Error: err.Error()})
		return
	}

	tagFilter := r.URL.Query().Get("tag")
	if tagFilter != "" && tagStore != nil {
		matchingIDs := tagStore.GetGuildsByTag(tagFilter)
		idSet := make(map[string]bool, len(matchingIDs))
		for _, id := range matchingIDs {
			idSet[id] = true
		}
		filtered := guilds[:0]
		for _, g := range guilds {
			if idSet[g.ID] {
				filtered = append(filtered, g)
			}
		}
		guilds = filtered
	}

	if tagStore != nil {
		for i := range guilds {
			guilds[i].Tags = tagStore.GetTags(guilds[i].ID)
		}
	}

	writeJSON(w, http.StatusOK, model.GuildsResponse{
		Success: true,
		Guilds:  guilds,
	})
}

func handleLeaveGuilds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, model.ActionResult{Success: false, Error: "method not allowed"})
		return
	}

	tok := extractToken(r)
	if tok == "" {
		writeJSON(w, http.StatusUnauthorized, model.ActionResult{Success: false, Error: "no token provided"})
		return
	}

	var req model.LeaveRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ActionResult{Success: false, Error: "invalid request body"})
		return
	}

	if len(req.GuildIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, model.ActionResult{Success: false, Error: "no guild ids provided"})
		return
	}

	client := api.NewClient(tok)
	result := client.LeaveGuilds(req.GuildIDs)

	for _, id := range req.GuildIDs {
		if tagStore != nil {
			tagStore.RemoveGuild(id)
		}
	}

	if result.Success {
		writeJSON(w, http.StatusOK, result)
	} else {
		writeJSON(w, http.StatusPartialContent, result)
	}
}
