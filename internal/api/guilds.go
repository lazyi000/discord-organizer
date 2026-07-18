package api

import (
	"fmt"
	"net/http"
	"sync"

	"discord-organizer/internal/model"
)

type guildListEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (c *Client) GetGuilds() ([]model.Guild, error) {
	var fetched int
	allGuilds := make([]model.Guild, 0)
	after := ""

	for {
		path := "/users/@me/guilds?limit=200"
		if after != "" {
			path += "&after=" + after
		}

		var entries []guildListEntry
		if err := c.doRequest(http.MethodGet, path, nil, &entries); err != nil {
			return nil, err
		}

		if len(entries) == 0 {
			break
		}

		for _, g := range entries {
			iconURL := ""
			if g.Icon != "" {
				iconURL = fmt.Sprintf("https://cdn.discordapp.com/icons/%s/%s.png?size=48", g.ID, g.Icon)
			}
			allGuilds = append(allGuilds, model.Guild{
				ID:   g.ID,
				Name: g.Name,
				Icon: iconURL,
			})
		}

		fetched += len(entries)
		if fetched >= 1000 || len(entries) < 200 {
			break
		}

		after = entries[len(entries)-1].ID
	}

	return allGuilds, nil
}

type guildAutoTagRaw struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Features []string `json:"features"`
}

func (c *Client) GetGuildsForAutoTag() ([]GuildAutoTagEntry, error) {
	var fetched int
	allGuilds := make([]GuildAutoTagEntry, 0)
	after := ""

	for {
		path := "/users/@me/guilds?limit=200"
		if after != "" {
			path += "&after=" + after
		}

		var entries []guildAutoTagRaw
		if err := c.doRequest(http.MethodGet, path, nil, &entries); err != nil {
			return nil, err
		}

		if len(entries) == 0 {
			break
		}

		for _, g := range entries {
			allGuilds = append(allGuilds, GuildAutoTagEntry{
				ID:       g.ID,
				Name:     g.Name,
				Features: g.Features,
			})
		}

		fetched += len(entries)
		if fetched >= 1000 || len(entries) < 200 {
			break
		}

		after = entries[len(entries)-1].ID
	}

	return allGuilds, nil
}

func (c *Client) LeaveGuilds(guildIDs []string) model.ActionResult {
	result := model.ActionResult{
		Total: len(guildIDs),
	}
	if result.Total == 0 {
		return result
	}

	type leaveResult struct {
		id  string
		err error
	}

	results := make(chan leaveResult, len(guildIDs))
	var wg sync.WaitGroup

	sem := make(chan struct{}, 3)

	for _, guildID := range guildIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			path := fmt.Sprintf("/users/@me/guilds/%s", id)
			err := c.doRequest(http.MethodDelete, path, nil, nil)
			results <- leaveResult{id: id, err: err}
		}(guildID)
	}

	wg.Wait()
	close(results)

	var errors []string
	done := 0
	for r := range results {
		if r.err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", r.id, r.err))
		} else {
			done++
		}
	}

	result.Done = done
	if len(errors) > 0 {
		result.Success = false
		result.Error = fmt.Sprintf("falhou em %d de %d servidores", len(errors), len(guildIDs))
		if len(errors) <= 3 {
			result.Failures = errors
		} else {
			result.Failures = errors[:3]
			result.Failures = append(result.Failures, fmt.Sprintf("...e mais %d erros", len(errors)-3))
		}
	} else {
		result.Success = true
	}

	return result
}
