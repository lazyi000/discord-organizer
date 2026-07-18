package model

type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Discriminator string `json:"discriminator"`
	Avatar        string `json:"avatar"`
}

type Guild struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Icon string   `json:"icon"`
	Tags []string `json:"tags,omitempty"`
}

type TagsResponse struct {
	Success  bool     `json:"success"`
	Tags     []string `json:"tags,omitempty"`     // all unique tags
	GuildIDs []string `json:"guild_ids,omitempty"` // when filtering by tag
	Error    string   `json:"error,omitempty"`
}

type TagRequest struct {
	GuildID string   `json:"guild_id"`
	Tags    []string `json:"tags"`
}

type GuildFolder struct {
	ID       *string  `json:"id"`
	GuildIDs []string `json:"guild_ids"`
	Name     string   `json:"name"`
	Color    *int     `json:"color,omitempty"`
}

type UserSettings struct {
	GuildFolders   []GuildFolder `json:"guild_folders"`
	GuildPositions []string      `json:"guild_positions"`
}

type UserSettingsProto struct {
	GuildFolders   []GuildFolder `json:"guild_folders"`
	GuildPositions []string      `json:"guild_positions"`
}

type AuthResponse struct {
	Success  bool   `json:"success"`
	Username string `json:"username,omitempty"`
	Error    string `json:"error,omitempty"`
}

type GuildsResponse struct {
	Success bool    `json:"success"`
	Guilds  []Guild `json:"guilds,omitempty"`
	Error   string  `json:"error,omitempty"`
}

type FoldersResponse struct {
	Success bool          `json:"success"`
	Folders []GuildFolder `json:"folders,omitempty"`
	Error   string        `json:"error,omitempty"`
}

type LeaveRequest struct {
	GuildIDs []string `json:"guild_ids"`
}

type FolderRequest struct {
	FolderID   string   `json:"folder_id"`
	FolderName string   `json:"folder_name"`
	GuildIDs   []string `json:"guild_ids"`
}

type ActionResult struct {
	Success  bool     `json:"success"`
	Error    string   `json:"error,omitempty"`
	Total    int      `json:"total,omitempty"`
	Done     int      `json:"done,omitempty"`
	Failures []string `json:"failures,omitempty"`
}

type TokenResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token,omitempty"`
	Error   string `json:"error,omitempty"`
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
