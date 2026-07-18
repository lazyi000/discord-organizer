package api

import "strings"

type GuildAutoTagEntry struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Features []string `json:"features"`
}

func AutoDetectTags(entries []GuildAutoTagEntry) map[string][]string {
	result := make(map[string][]string)

	for _, g := range entries {
		tags := detectTags(g.Name, g.Features)
		if len(tags) > 0 {
			result[g.ID] = tags
		}
	}

	return result
}

func detectTags(name string, features []string) []string {
	nameLower := strings.ToLower(name)
	var tags []string
	seen := make(map[string]bool)

	add := func(t string) {
		if !seen[t] {
			seen[t] = true
			tags = append(tags, t)
		}
	}

	featSet := make(map[string]bool)
	for _, f := range features {
		featSet[f] = true
	}

	if featSet["COMMERCE"] || featSet["CREATOR_STORE_PAGE"] || featSet["MONETIZATION_ENABLED"] {
		add("loja")
	}
	if featSet["DEVELOPER_SUPPORT_SERVER"] {
		add("programacao")
	}
	if featSet["ROLE_SUBSCRIPTIONS_ENABLED"] || featSet["CREATOR_MONETIZABLE_PROVISIONAL"] {
		add("loja")
	}
	if featSet["COMMUNITY"] || featSet["DISCOVERABLE"] || featSet["FEATURABLE"] || featSet["NEWS"] || featSet["HUB"] || featSet["LINKED_TO_HUB"] {
		add("comunidade")
	}

	jogoKW := []string{
		"game", "gaming", "jogo", "jogos", "play", "rpg", "minecraft", "roblox",
		"valorant", "csgo", "cs2", "fortnite", "league of legends", "lol",
		"dota", "overwatch", "apex", "pubg", "free fire", "genshin", "honkai",
		"gta", "pokemon", "elden ring", "terraria", "stardew", "among us",
		"warzone", "fps", "mmo", "mmorpg", "battle royale", "call of duty",
		"rainbow six", "counter strike", "dead by daylight", "phasmophobia",
		"rust", "ark", "dayz", "escape from tarkov", "destiny", "warframe",
		"fifa", "nba", "nfl", "wow", "world of warcraft", "final fantasy",
		"skyrim", "fallout", "cyberpunk", "baldur", "diablo", "path of exile",
	}
	for _, kw := range jogoKW {
		if strings.Contains(nameLower, kw) {
			add("jogo")
			break
		}
	}

	lojaKW := []string{
		"shop", "store", "loja", "lojinha", "market", "vendas", "compras",
		"produtos", "divulga", "divulgacao", "servicos", "sell", "buy",
		"mercadinho", "barato", "promocao", "marketplace", "trading",
	}
	for _, kw := range lojaKW {
		if strings.Contains(nameLower, kw) {
			add("loja")
			break
		}
	}

	programacaoKW := []string{
		"dev", "program", "code", "bot", "api", "tech", "software",
		"programacao", "desenvolvimento", "script", "developer", "coding",
		"hack", "web", "flutter", "react", "node", "python", "javascript",
		"typescript", "rust", "golang", "java", "c#", "c++",
	}
	for _, kw := range programacaoKW {
		if strings.Contains(nameLower, kw) {
			add("programacao")
			break
		}
	}

	musicaKW := []string{
		"music", "musica", "sound", "beat", "song", "cantor", "banda",
		"playlist", "audio", "guitar", "violao", "piano", "rap", "trap",
		"funk", "rock", "pop", "hip hop", "phonk", "lo-fi", "lofi",
		"spotify", "musical", "cantora", "dj", "produtor",
	}
	for _, kw := range musicaKW {
		if strings.Contains(nameLower, kw) {
			add("musica")
			break
		}
	}

	arteKW := []string{
		"art", "arte", "draw", "design", "illust", "desenho", "pixel",
		"graphic", "edicao", "editor", "foto", "fotografia", "pintura",
		"commission", "comissoes", "portfolio", "artist", "artista",
	}
	for _, kw := range arteKW {
		if strings.Contains(nameLower, kw) {
			add("arte")
			break
		}
	}

	animeKW := []string{
		"anime", "manga", "otaku", "weeb", "waifu", "naruto", "one piece",
		"dragon ball", "jujutsu", "demon slayer", "attack on titan",
		"bleach", "hunter x hunter", "fullmetal", "evangelion",
		"kimetsu", "my hero", "tokyo ghoul", "sword art", "re:zero",
		"konosuba", "overlord", "mushoku", "chainsaw man",
	}
	for _, kw := range animeKW {
		if strings.Contains(nameLower, kw) {
			add("anime")
			break
		}
	}

	conversaKW := []string{
		"chat", "talk", "conversa", "bate papo", "hangout", "chill",
		"voice", "resenha", "call", "social", "bate-papo", "conversar",
		"amigos", "amizade", "zoeira", "memes", "off-topic", "offtopic",
		"geral", "lounge", "lobby",
	}
	for _, kw := range conversaKW {
		if strings.Contains(nameLower, kw) {
			add("conversa")
			break
		}
	}

	estudoKW := []string{
		"study", "learn", "curso", "aula", "school", "facul",
		"universidade", "estudo", "educacao", "ingles", "matematica",
		"enem", "vestibular", "concurso", "aprender", "academico",
		"tutoria", "mentoria",
	}
	for _, kw := range estudoKW {
		if strings.Contains(nameLower, kw) {
			add("estudo")
			break
		}
	}

	nsfwKW := []string{
		"nsfw", "+18", "18+", "adult", "xxx", "erotic",
	}
	for _, kw := range nsfwKW {
		if strings.Contains(nameLower, kw) {
			add("nsfw")
			break
		}
	}

	criadorKW := []string{
		"youtube", "twitch", "stream", "creator", "criador", "live",
		"canal", "conteudo", "sub", "inscrito", "seguidores",
	}
	for _, kw := range criadorKW {
		if strings.Contains(nameLower, kw) {
			add("criador")
			break
		}
	}

	botOnlyKW := []string{
		"discord bot", "bot list", "bots", "automation",
	}
	for _, kw := range botOnlyKW {
		if strings.Contains(nameLower, kw) {
			add("bot")
			break
		}
	}

	rpgKW := []string{"roleplay", "role play", "rp ", " rp", "interpretacao"}
	for _, kw := range rpgKW {
		if strings.Contains(nameLower, kw) {
			add("rpg")
			break
		}
	}

	if len(tags) == 0 && featSet["COMMUNITY"] {
		add("comunidade")
	}

	return tags
}
