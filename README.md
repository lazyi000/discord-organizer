# Discord Server Organizer

Ferramenta local (Go + Web) para organizar servidores do Discord em lote:
- Listar todos os servidores com checkboxes
- Sair de múltiplos servidores de uma vez
- Organizar em pastas
- **Auto-detectar tags** por categoria (jogo, loja, anime, musica, etc.)
- Filtrar servidores por tag
- Interface Web + CLI interativo

---

## Modo de uso

### Interface Web

Execute o binario e acesse `http://127.0.0.1:8484`:

```
discord-organizer.exe
```

O navegador abre automaticamente. Cole seu token (ou use "Auto-extrair token").

### CLI

```
discord-organizer.exe --cli
```

Comandos disponiveis no CLI:

| Tecla | Acao |
|-------|------|
| S | Selecionar servidores (ex: `S 1,3,5-8`) |
| A | Selecionar TODOS |
| D | Desmarcar todos |
| L | Sair dos servidores selecionados |
| F | Adicionar a uma pasta |
| P | Listar pastas |
| T | Adicionar tag manual |
| U | Remover tag |
| G | Filtrar por tag |
| X | Limpar filtro de tag |
| Z | Auto-detectar tags |
| R | Recarregar lista |
| Q | Sair |

---

## Compilar

Requisitos: **Go 1.21+**

```bash
git clone https://github.com/lazyi000/discord-organizer.git
cd discord-organizer
go build -o discord-organizer.exe ./cmd/organizer/
```

Sem dependencias externas — usa apenas a biblioteca padrao do Go.

O binario embute os arquivos web (HTML, CSS, JS) via `embed`, nao precisa de arquivos externos para rodar.

---

## Como obter o token

1. Abra o Discord no navegador ou app desktop
2. Pressione `Ctrl+Shift+I` (DevTools)
3. Va ate a aba **Console**
4. Cole e execute:

```js
window.webpackChunkdiscord_app.push([[Math.random()],{},(req)=>{for(const m of Object.values(req.c))if(m?.exports?.default?.getToken)return console.log(m.exports.default.getToken())}]);
```

5. Copie o token exibido

Ou use o botao **Auto-extrair token** na interface web.

---

## Sistema de Tags

O auto-detector analisa o **nome** e **features** de cada servidor para categorizar automaticamente:

- **jogo** — game, minecraft, valorant, fortnite, fps, mmo, rpg...
- **loja** — shop, store, loja, market, vendas...
- **programacao** — dev, bot, api, code, hack...
- **musica** — music, musica, banda, rap, trap, dj...
- **arte** — art, draw, design, pixel, commission...
- **anime** — anime, manga, naruto, one piece, otaku...
- **conversa** — chat, talk, conversa, bate papo...
- **estudo** — study, curso, facul, ingles, enem...
- **comunidade** — servers com feature COMMUNITY/DISCOVERABLE
- **criador** — youtube, twitch, stream, canal...
- **bot** — discord bot, automation...
- **rpg** — roleplay, interpretacao...
- **nsfw** — +18, nsfw...

Voce pode adicionar/remover tags manualmente a qualquer momento.

---

## Estrutura do projeto

```
discord-organizer/
  cmd/organizer/main.go       # Entry point
  internal/
    api/                      # Discord API client
      client.go               # HTTP client, auth, rate limit handling
      guilds.go               # GetGuilds, LeaveGuilds, GetGuildsForAutoTag
      folders.go              # Guild folder management
      autotag.go              # Auto-detect server tags
    model/types.go            # Data types (Guild, Folder, etc.)
    handler/                  # HTTP handlers
      routes.go               # Router, CORS, static files
      auth.go                 # Token verification
      guilds.go               # Guild list/leave endpoints
      actions.go              # Folder endpoints
      tags.go                 # Tag CRUD + auto-detect endpoint
      helpers.go              # JSON utilities
    token/                    # Token extraction from Discord Desktop
      extract.go              # LevelDB reader, env vars
    store/                    # Local JSON storage for tags
      store.go                # TagStore (CRUD, persist)
    cli/app.go                # Interactive CLI
  web/
    embed.go                  # Embeds static + templates
    templates/index.html      # Web UI
    static/
      style.css               # Dark theme styles
      app.js                  # SPA logic (auth, guilds, tags, filters)
```

---

Feito por [lazyi000](https://github.com/lazyi000)
