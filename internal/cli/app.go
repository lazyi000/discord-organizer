package cli

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"discord-organizer/internal/api"
	"discord-organizer/internal/model"
	"discord-organizer/internal/store"
	"discord-organizer/internal/token"
)

type App struct {
	client       *api.Client
	tagStore     *store.TagStore
	guilds       []model.Guild
	folders      []model.GuildFolder
	selected     map[int]bool
	activeFilter string
	reader       *bufio.Reader
}

func Run() {
	tagStore, _ := store.New()

	app := &App{
		selected: make(map[int]bool),
		reader:   bufio.NewReader(os.Stdin),
		tagStore: tagStore,
	}

	app.welcome()
	if !app.login() {
		return
	}
	if !app.loadData() {
		return
	}
	app.mainLoop()
}

func (app *App) welcome() {
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════╗")
	fmt.Println("  ║   Discord Server Organizer CLI  ║")
	fmt.Println("  ╚══════════════════════════════════╝")
	fmt.Println("  github.com/lazyi000")
	fmt.Println()
}

func (app *App) login() bool {
	fmt.Println("  Procurando token do Discord Desktop...")
	tok, err := token.TryExtractToken()
	if err == nil && tok != "" {
		client := api.NewClient(tok)
		user, err := client.GetMe()
		if err == nil {
			app.client = client
			fmt.Printf("  Token encontrado automaticamente! Logado como: %s\n\n", user.Username)
			return true
		}
	}

	fmt.Println("  Nao foi possivel extrair o token automaticamente.")
	fmt.Println()
	fmt.Print("  Cole seu token: ")
	input, _ := app.reader.ReadString('\n')
	tok = strings.TrimSpace(input)

	if tok == "" {
		fmt.Println("  Token vazio. Encerrando.")
		return false
	}

	client := api.NewClient(tok)
	user, err := client.GetMe()
	if err != nil {
		fmt.Printf("  Token invalido: %v\n", err)
		return false
	}

	app.client = client
	fmt.Printf("  Conectado como: %s\n\n", user.Username)
	return true
}

func (app *App) loadData() bool {
	fmt.Print("  Carregando servidores... ")
	guilds, err := app.client.GetGuilds()
	if err != nil {
		fmt.Printf("erro: %v\n", err)
		return false
	}
	app.guilds = guilds

	sort.Slice(app.guilds, func(i, j int) bool {
		return strings.ToLower(app.guilds[i].Name) < strings.ToLower(app.guilds[j].Name)
	})

	if app.tagStore != nil {
		for i := range app.guilds {
			app.guilds[i].Tags = app.tagStore.GetTags(app.guilds[i].ID)
		}
	}

	fmt.Printf("%d servidores encontrados.\n", len(guilds))

	folders, err := app.client.GetFolders()
	if err == nil {
		app.folders = folders
	}

	fmt.Println()
	return true
}

func (app *App) mainLoop() {
	for {
		app.printGuilds()
		app.printMenu()

		fmt.Print("  > ")
		input, _ := app.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch strings.ToUpper(input) {
		case "Q":
			fmt.Println("  Ate mais!")
			return
		case "A":
			app.selectAll()
		case "D":
			app.deselectAll()
		case "L":
			app.leaveSelected()
		case "F":
			app.addToFolder()
		case "P":
			app.printFolders()
		case "R":
			app.loadData()
		case "S":
			app.selectGuilds()
		case "T":
			app.tagSelected()
		case "U":
			app.untagSelected()
		case "G":
			app.filterByTag()
		case "X":
			app.activeFilter = ""
			app.loadData()
			app.deselectAll()
		case "Z":
			app.autoTag()
		default:
			if num, err := strconv.Atoi(input); err == nil {
				app.toggleGuild(num)
			} else {
				fmt.Println("  Comando invalido.")
			}
		}
	}
}

func (app *App) printGuilds() {
	selectedCount := 0
	for _, v := range app.selected {
		if v {
			selectedCount++
		}
	}

	filterInfo := ""
	if app.activeFilter != "" {
		filterInfo = fmt.Sprintf(" [filtro: %s]", app.activeFilter)
	}

	fmt.Printf("  ── Servidores (%d selecionados de %d)%s ──\n", selectedCount, len(app.guilds), filterInfo)
	if len(app.guilds) == 0 {
		fmt.Println("  Nenhum servidor encontrado.")
		return
	}

	for i, g := range app.guilds {
		mark := " "
		if app.selected[i] {
			mark = "x"
		}
		num := fmt.Sprintf("%3d", i+1)
		tagStr := ""
		if len(g.Tags) > 0 {
			tagStr = fmt.Sprintf("  [%s]", strings.Join(g.Tags, ", "))
		}
		fmt.Printf("  [%s] %s. %s%s\n", mark, num, truncate(g.Name, 50), tagStr)
	}
	fmt.Println()
}

func (app *App) printMenu() {
	fmt.Println("  ── Acoes ──")
	fmt.Println("  [S]  Selecionar servidores (ex: S 1,3,5-8)")
	fmt.Println("  [A]  Selecionar TODOS")
	fmt.Println("  [D]  Desmarcar todos")
	fmt.Println("  [L]  Sair dos servidores selecionados")
	fmt.Println("  [F]  Adicionar selecionados a uma pasta")
	fmt.Println("  [P]  Listar pastas")
	fmt.Println("  [T]  Adicionar TAG aos selecionados")
	fmt.Println("  [U]  Remover TAG dos selecionados")
	fmt.Println("  [G]  Filtrar por TAG")
	fmt.Println("  [X]  Limpar filtro de TAG")
	fmt.Println("  [Z]  Auto-detectar tags (IA baseada em nome)")
	fmt.Println("  [R]  Recarregar lista")
	fmt.Println("  [Q]  Sair")
	fmt.Println()
}

func (app *App) selectAll() {
	for i := range app.guilds {
		app.selected[i] = true
	}
	fmt.Printf("  %d servidores selecionados.\n\n", len(app.guilds))
}

func (app *App) deselectAll() {
	app.selected = make(map[int]bool)
	fmt.Print("  Tudo desmarcado.\n\n")
}

func (app *App) selectGuilds() {
	fmt.Print("  Digite os numeros (ex: 1,3,5-8): ")
	input, _ := app.reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		return
	}

	numbers := parseRange(input)
	for _, n := range numbers {
		idx := n - 1
		if idx >= 0 && idx < len(app.guilds) {
			app.selected[idx] = !app.selected[idx]
		}
	}
	fmt.Println()
}

func (app *App) toggleGuild(num int) {
	idx := num - 1
	if idx >= 0 && idx < len(app.guilds) {
		app.selected[idx] = !app.selected[idx]
	}
}

func (app *App) leaveSelected() {
	ids := app.getSelectedIDs()
	if len(ids) == 0 {
		fmt.Print("  Nenhum servidor selecionado.\n\n")
		return
	}

	fmt.Printf("  Voce selecionou %d servidores para sair.\n", len(ids))
	fmt.Print("  Confirmar? (escreva SIM para confirmar): ")
	input, _ := app.reader.ReadString('\n')
	if strings.TrimSpace(strings.ToUpper(input)) != "SIM" {
		fmt.Print("  Cancelado.\n\n")
		return
	}

	fmt.Printf("  Saindo de %d servidores...\n", len(ids))
	result := app.client.LeaveGuilds(ids)

	fmt.Printf("  Pronto! %d/%d servidores removidos.\n", result.Done, result.Total)
	if result.Error != "" {
		fmt.Printf("  Erro: %s\n", result.Error)
	}
	fmt.Println()

	app.loadData()
	app.deselectAll()
}

func (app *App) addToFolder() {
	ids := app.getSelectedIDs()
	if len(ids) == 0 {
		fmt.Print("  Nenhum servidor selecionado.\n\n")
		return
	}

	if len(app.folders) > 0 {
		fmt.Println("  Pastas existentes:")
		for i, f := range app.folders {
			fid := ""
			if f.ID != nil {
				fid = *f.ID
			}
			fmt.Printf("  [%d] %s (%d servidores) id:%s\n", i+1, f.Name, len(f.GuildIDs), fid)
		}
		fmt.Println("  [N] Criar nova pasta")
		fmt.Print("  Escolha uma opcao: ")
		input, _ := app.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToUpper(input) == "N" {
			app.createNewFolder(ids)
		} else if num, err := strconv.Atoi(input); err == nil && num >= 1 && num <= len(app.folders) {
			folder := app.folders[num-1]
			fid := ""
			if folder.ID != nil {
				fid = *folder.ID
			}
			fmt.Printf("  Adicionando a '%s'...\n", folder.Name)
			err := app.client.AddGuildsToFolder(fid, ids, "")
			if err != nil {
				fmt.Printf("  Erro: %v\n\n", err)
			} else {
				fmt.Printf("  %d servidores adicionados a '%s'.\n\n", len(ids), folder.Name)
				app.loadData()
				app.deselectAll()
			}
		}
	} else {
		app.createNewFolder(ids)
	}
}

func (app *App) createNewFolder(ids []string) {
	fmt.Print("  Nome da nova pasta: ")
	input, _ := app.reader.ReadString('\n')
	name := strings.TrimSpace(input)
	if name == "" {
		fmt.Print("  Nome vazio. Cancelado.\n\n")
		return
	}

	err := app.client.AddGuildsToFolder("new", ids, name)
	if err != nil {
		fmt.Printf("  Erro: %v\n\n", err)
	} else {
		fmt.Printf("  Pasta '%s' criada com %d servidores.\n\n", name, len(ids))
		app.loadData()
		app.deselectAll()
	}
}

func (app *App) printFolders() {
	folders, err := app.client.GetFolders()
	if err != nil {
		fmt.Printf("  Erro ao carregar pastas: %v\n\n", err)
		return
	}
	app.folders = folders

	if len(folders) == 0 {
		fmt.Print("  Nenhuma pasta encontrada.\n\n")
		return
	}

	fmt.Println("  ── Pastas ──")
	for i, f := range folders {
		fid := ""
		if f.ID != nil {
			fid = *f.ID
		}
		fmt.Printf("  %d. %s [%d servidores] (id: %s)\n", i+1, f.Name, len(f.GuildIDs), fid)
	}
	fmt.Println()
}

func (app *App) getSelectedIDs() []string {
	var ids []string
	for i, g := range app.guilds {
		if app.selected[i] {
			ids = append(ids, g.ID)
		}
	}
	return ids
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func parseRange(input string) []int {
	parts := strings.Split(input, ",")
	var result []int

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			rangeParts := strings.SplitN(part, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err1 == nil && err2 == nil && start <= end {
				for i := start; i <= end; i++ {
					result = append(result, i)
				}
			}
		} else {
			if n, err := strconv.Atoi(part); err == nil {
				result = append(result, n)
			}
		}
	}

	return result
}

func (app *App) tagSelected() {
	ids := app.getSelectedIDs()
	if len(ids) == 0 {
		fmt.Print("  Nenhum servidor selecionado.\n\n")
		return
	}
	if app.tagStore == nil {
		fmt.Print("  Tag store indisponivel.\n\n")
		return
	}

	fmt.Print("  Digite a tag: ")
	input, _ := app.reader.ReadString('\n')
	tag := strings.TrimSpace(strings.ToLower(input))
	if tag == "" {
		fmt.Print("  Tag vazia.\n\n")
		return
	}

	for _, gid := range ids {
		app.tagStore.AddTag(gid, tag)
	}

	for i := range app.guilds {
		if app.selected[i] {
			app.guilds[i].Tags = app.tagStore.GetTags(app.guilds[i].ID)
		}
	}

	fmt.Printf("  Tag '%s' adicionada a %d servidores.\n\n", tag, len(ids))
}

func (app *App) untagSelected() {
	ids := app.getSelectedIDs()
	if len(ids) == 0 {
		fmt.Print("  Nenhum servidor selecionado.\n\n")
		return
	}
	if app.tagStore == nil {
		fmt.Print("  Tag store indisponivel.\n\n")
		return
	}

	fmt.Print("  Digite a tag para remover: ")
	input, _ := app.reader.ReadString('\n')
	tag := strings.TrimSpace(strings.ToLower(input))
	if tag == "" {
		fmt.Print("  Tag vazia.\n\n")
		return
	}

	for _, gid := range ids {
		app.tagStore.RemoveTag(gid, tag)
	}

	for i := range app.guilds {
		if app.selected[i] {
			app.guilds[i].Tags = app.tagStore.GetTags(app.guilds[i].ID)
		}
	}

	fmt.Printf("  Tag '%s' removida de %d servidores.\n\n", tag, len(ids))
}

func (app *App) filterByTag() {
	if app.tagStore == nil {
		fmt.Print("  Tag store indisponivel.\n\n")
		return
	}

	allTags := app.tagStore.AllUniqueTags()
	if len(allTags) == 0 {
		fmt.Print("  Nenhuma tag cadastrada.\n\n")
		return
	}

	fmt.Println("  Tags disponiveis:")
	for i, t := range allTags {
		fmt.Printf("  [%d] %s\n", i+1, t)
	}

	fmt.Print("  Escolha o numero da tag (ou digite o nome): ")
	input, _ := app.reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	var chosenTag string
	if num, err := strconv.Atoi(input); err == nil && num >= 1 && num <= len(allTags) {
		chosenTag = allTags[num-1]
	} else {
		for _, t := range allTags {
			if t == input {
				chosenTag = t
				break
			}
		}
	}

	if chosenTag == "" {
		fmt.Print("  Tag nao encontrada.\n\n")
		return
	}

	matchingIDs := app.tagStore.GetGuildsByTag(chosenTag)
	idSet := make(map[string]bool)
	for _, id := range matchingIDs {
		idSet[id] = true
	}

	filtered := make([]model.Guild, 0)
	for _, g := range app.guilds {
		if idSet[g.ID] {
			filtered = append(filtered, g)
		}
	}

	app.guilds = filtered
	app.activeFilter = chosenTag
	app.deselectAll()
	fmt.Printf("  Filtrado por '%s': %d servidores.\n\n", chosenTag, len(filtered))
}

func (app *App) autoTag() {
	if app.tagStore == nil {
		fmt.Print("  Tag store indisponivel.\n\n")
		return
	}

	fmt.Print("  Analisando servidores e detectando tags automaticamente...\n")
	entries, err := app.client.GetGuildsForAutoTag()
	if err != nil {
		fmt.Printf("  Erro ao buscar servidores: %v\n\n", err)
		return
	}

	detected := api.AutoDetectTags(entries)

	tagged := 0
	for guildID, newTags := range detected {
		current := app.tagStore.GetTags(guildID)
		seen := make(map[string]bool)
		var merged []string
		for _, t := range current {
			if !seen[t] {
				seen[t] = true
				merged = append(merged, t)
			}
		}
		for _, t := range newTags {
			if !seen[t] {
				seen[t] = true
				merged = append(merged, t)
			}
		}
		app.tagStore.SetTags(guildID, merged)
		tagged++
	}

	fmt.Printf("  Tags automaticas adicionadas a %d servidores.\n\n", tagged)
	app.loadData()
}
