package handler

import (
	"fmt"
	"net/http"

	"discord-organizer/internal/api"
	"discord-organizer/internal/model"
)

func handleTags(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getGuildTags(w, r)
	case http.MethodPost:
		setGuildTags(w, r)
	case http.MethodPut:
		setGuildTags(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, model.TagsResponse{Success: false, Error: "method not allowed"})
	}
}

func handleAllTags(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, model.TagsResponse{Success: false, Error: "method not allowed"})
		return
	}

	if tagStore == nil {
		writeJSON(w, http.StatusOK, model.TagsResponse{Success: true, Tags: []string{}})
		return
	}

	tags := tagStore.AllUniqueTags()
	writeJSON(w, http.StatusOK, model.TagsResponse{
		Success: true,
		Tags:    tags,
	})
}

func getGuildTags(w http.ResponseWriter, r *http.Request) {
	guildID := r.URL.Query().Get("guild_id")

	if tagStore == nil {
		writeJSON(w, http.StatusOK, model.TagsResponse{Success: true, Tags: []string{}})
		return
	}

	if guildID != "" {
		tags := tagStore.GetTags(guildID)
		writeJSON(w, http.StatusOK, model.TagsResponse{Success: true, Tags: tags})
		return
	}

	all := tagStore.AllUniqueTags()
	writeJSON(w, http.StatusOK, model.TagsResponse{Success: true, Tags: all})
}

func setGuildTags(w http.ResponseWriter, r *http.Request) {
	if tagStore == nil {
		writeJSON(w, http.StatusInternalServerError, model.TagsResponse{Success: false, Error: "tag store not available"})
		return
	}

	var req model.TagRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.TagsResponse{Success: false, Error: "invalid request body"})
		return
	}

	if req.GuildID == "" {
		writeJSON(w, http.StatusBadRequest, model.TagsResponse{Success: false, Error: "guild_id is required"})
		return
	}

	if err := tagStore.SetTags(req.GuildID, req.Tags); err != nil {
		writeJSON(w, http.StatusInternalServerError, model.TagsResponse{Success: false, Error: err.Error()})
		return
	}

	tags := tagStore.GetTags(req.GuildID)
	writeJSON(w, http.StatusOK, model.TagsResponse{Success: true, Tags: tags})
}

func handleAutoTag(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, model.TagsResponse{Success: false, Error: "method not allowed"})
		return
	}

	if tagStore == nil {
		writeJSON(w, http.StatusInternalServerError, model.TagsResponse{Success: false, Error: "tag store not available"})
		return
	}

	token := extractToken(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, model.TagsResponse{Success: false, Error: "missing token"})
		return
	}

	client := api.NewClient(token)
	entries, err := client.GetGuildsForAutoTag()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.TagsResponse{Success: false, Error: fmt.Sprintf("failed to fetch guilds: %v", err)})
		return
	}

	detected := api.AutoDetectTags(entries)

	tagged := 0
	for guildID, newTags := range detected {
		current := tagStore.GetTags(guildID)
		merged := mergeTags(current, newTags)
		if err := tagStore.SetTags(guildID, merged); err != nil {
			continue
		}
		tagged++
	}

	allTags := tagStore.AllUniqueTags()
	writeJSON(w, http.StatusOK, model.TagsResponse{
		Success: true,
		Tags:    allTags,
	})
}

func mergeTags(existing, new []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, t := range existing {
		if !seen[t] {
			seen[t] = true
			result = append(result, t)
		}
	}
	for _, t := range new {
		if !seen[t] {
			seen[t] = true
			result = append(result, t)
		}
	}
	return result
}
