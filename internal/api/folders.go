package api

import (
	"fmt"
	"net/http"

	"discord-organizer/internal/model"
)

func (c *Client) GetSettings() (*model.UserSettings, error) {
	var settings model.UserSettings
	if err := c.doRequest(http.MethodGet, "/users/@me/settings", nil, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (c *Client) UpdateSettings(settings *model.UserSettings) error {
	return c.doRequest(http.MethodPatch, "/users/@me/settings", settings, nil)
}

func (c *Client) GetFolders() ([]model.GuildFolder, error) {
	settings, err := c.GetSettings()
	if err != nil {
		return nil, err
	}
	if settings.GuildFolders == nil {
		return []model.GuildFolder{}, nil
	}
	return settings.GuildFolders, nil
}

func (c *Client) AddGuildsToFolder(folderID string, guildIDs []string, newFolderName string) error {
	settings, err := c.GetSettings()
	if err != nil {
		return fmt.Errorf("get settings: %w", err)
	}

	if settings.GuildFolders == nil {
		settings.GuildFolders = make([]model.GuildFolder, 0)
	}
	if settings.GuildPositions == nil {
		settings.GuildPositions = make([]string, 0)
	}

	guildSet := make(map[string]bool, len(guildIDs))
	for _, id := range guildIDs {
		guildSet[id] = true
	}

	for i, folder := range settings.GuildFolders {
		if (folderID != "" && (folder.ID != nil && *folder.ID == folderID)) ||
			(folderID == "" && (folder.ID == nil || *folder.ID == "")) {
			filtered := make([]string, 0, len(folder.GuildIDs))
			for _, gid := range folder.GuildIDs {
				if !guildSet[gid] {
					filtered = append(filtered, gid)
				}
			}
			settings.GuildFolders[i].GuildIDs = filtered
		}
	}

	var targetFolder *model.GuildFolder
	if folderID != "" && folderID != "new" {
		for i, folder := range settings.GuildFolders {
			if folder.ID != nil && *folder.ID == folderID {
				targetFolder = &settings.GuildFolders[i]
				break
			}
		}
	}

	if targetFolder == nil {
		var idStr string
		if folderID == "" || folderID == "new" {
			idStr = newFolderName
		} else {
			idStr = folderID
		}
		newID := ""
		settings.GuildFolders = append(settings.GuildFolders, model.GuildFolder{
			ID:       &newID,
			GuildIDs: guildIDs,
			Name:     idStr,
		})
	} else {
		existingSet := make(map[string]bool)
		for _, id := range targetFolder.GuildIDs {
			existingSet[id] = true
		}
		for _, id := range guildIDs {
			if !existingSet[id] {
				targetFolder.GuildIDs = append(targetFolder.GuildIDs, id)
			}
		}
	}

	guildPositionsSet := make(map[string]bool)
	for _, id := range settings.GuildPositions {
		guildPositionsSet[id] = true
	}
	for _, id := range guildIDs {
		if !guildPositionsSet[id] {
			settings.GuildPositions = append(settings.GuildPositions, id)
		}
	}

	return c.UpdateSettings(settings)
}
