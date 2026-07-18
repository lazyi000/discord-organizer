package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type TagStore struct {
	mu       sync.RWMutex
	filePath string
	Tags     map[string][]string `json:"tags"` // guild_id -> []tag
}

func New() (*TagStore, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = filepath.Join(os.Getenv("USERPROFILE"), ".config")
	}
	dir := filepath.Join(configDir, "discord-organizer")
	os.MkdirAll(dir, 0700)

	filePath := filepath.Join(dir, "tags.json")

	ts := &TagStore{
		filePath: filePath,
		Tags:     make(map[string][]string),
	}

	data, err := os.ReadFile(filePath)
	if err == nil {
		json.Unmarshal(data, &ts.Tags)
	}

	return ts, nil
}

func (ts *TagStore) save() error {
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ts.filePath, data, 0600)
}

func (ts *TagStore) SetTags(guildID string, tags []string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	clean := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, t := range tags {
		tag := normalizeTag(t)
		if tag != "" && !seen[tag] {
			seen[tag] = true
			clean = append(clean, tag)
		}
	}

	if len(clean) == 0 {
		delete(ts.Tags, guildID)
	} else {
		ts.Tags[guildID] = clean
	}

	return ts.save()
}

func (ts *TagStore) AddTag(guildID, tag string) error {
	ts.mu.RLock()
	existing := ts.Tags[guildID]
	ts.mu.RUnlock()

	normalized := normalizeTag(tag)
	if normalized == "" {
		return nil
	}

	for _, e := range existing {
		if e == normalized {
			return nil
		}
	}

	existing = append(existing, normalized)
	return ts.SetTags(guildID, existing)
}

func (ts *TagStore) RemoveTag(guildID, tag string) error {
	ts.mu.RLock()
	existing := ts.Tags[guildID]
	ts.mu.RUnlock()

	normalized := normalizeTag(tag)
	filtered := make([]string, 0, len(existing))
	for _, e := range existing {
		if e != normalized {
			filtered = append(filtered, e)
		}
	}
	return ts.SetTags(guildID, filtered)
}

func (ts *TagStore) GetTags(guildID string) []string {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	tags := ts.Tags[guildID]
	if tags == nil {
		return []string{}
	}
	return tags
}

func (ts *TagStore) GetAllTags() map[string][]string {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	result := make(map[string][]string, len(ts.Tags))
	for k, v := range ts.Tags {
		result[k] = v
	}
	return result
}

func (ts *TagStore) AllUniqueTags() []string {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	set := make(map[string]bool)
	for _, tags := range ts.Tags {
		for _, t := range tags {
			set[t] = true
		}
	}

	result := make([]string, 0, len(set))
	for t := range set {
		result = append(result, t)
	}
	return result
}

func (ts *TagStore) GetGuildsByTag(tag string) []string {
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	normalized := normalizeTag(tag)
	var ids []string
	for gid, tags := range ts.Tags {
		for _, t := range tags {
			if t == normalized {
				ids = append(ids, gid)
				break
			}
		}
	}
	return ids
}

func (ts *TagStore) RemoveGuild(guildID string) error {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	delete(ts.Tags, guildID)
	return ts.save()
}

func normalizeTag(tag string) string {
	result := make([]byte, 0, len(tag))
	for i := 0; i < len(tag); i++ {
		b := tag[i]
		if b == ' ' || b == '-' || b == '_' {
			continue
		}
		if b >= 'A' && b <= 'Z' {
			result = append(result, b+32)
		} else if (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') {
			result = append(result, b)
		}
	}
	return string(result)
}
