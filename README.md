# fashion-agent

O closet: um guarda-roupa digital com site e um agente no app do Claude.
No site dá para ver tudo e cadastrar, editar e remover peças; looks e uso são só com o agente. Cada pessoa tem o seu closet.

## Rodar no Mac

O site é em React e precisa ser montado antes do Go, que leva os arquivos dentro do programa:

    cd web && npm ci --ignore-scripts && npm run build

Depois, na raiz:

    CLOSET_INSECURE_NO_AUTH=1 go run ./cmd/closet
    go test -race ./...

O site fica em `http://127.0.0.1:8080` e o endpoint do agente em `http://127.0.0.1:8081/mcp`.
Sem login, os dois só aceitam endereço local.

Para mexer no site vendo as mudanças na hora, deixe o Go rodando e use `npm run dev` em `web`.
Os testes do site são `npm run check` e `npm test`.

## Organização

Arquitetura hexagonal: `inbound` chama `usecase`, que usa `domain`; `outbound` implementa as
interfaces de `usecase/ports.go`. `domain` e `usecase` não conhecem o que está fora.

| Pasta | O que tem |
|---|---|
| `cmd/closet` | lê a configuração e liga as partes |
| `internal/domain` | as regras: peça, categorias, mudanças e busca |
| `internal/usecase` | o que se pode fazer com o closet, e as interfaces do banco e das fotos |
| `internal/inbound/access` | confere o login do Cloudflare Access |
| `internal/inbound/clean` | limpa os textos que chegam do site e do agente |
| `internal/inbound/mcp` | ações do agente e caixa de foto |
| `internal/inbound/api` | JSON que o site lê e grava, fotos e a entrega do site montado |
| `internal/outbound/sqlite` | banco de dados |
| `internal/outbound/photos` | arquivos de foto |
| `web` | o site, em React |

Dentro de `web/src`:

| Pasta | O que tem |
|---|---|
| `routes.tsx` | qual página abre em cada endereço |
| `api` | `client` busca e grava no Go; `store` guarda o que já foi lido |
| `domain` | as regras sem tela: filtros, looks, preço e o que mudou no formulário, com testes |
| `hooks` | o que as telas usam em comum: closet aberto, busca, tema e voltar |
| `components` | menu, avisos e o que os temas dividem |
| `pages` | uma por endereço, e o formulário de peças |
| `themes` | o desenho: `light-dark` e `rose`, cada um com as suas telas e o seu CSS |

## Configuração

| Variável | Padrão | Uso |
|---|---|---|
| `CLOSET_ACCESS_TEAM_DOMAIN` | – | `https://<equipe>.cloudflareaccess.com` |
| `CLOSET_ACCESS_AUD` | – | AUD da aplicação do agente no Cloudflare Access |
| `CLOSET_SITE_ACCESS_AUD` | – | AUD da aplicação do site no Cloudflare Access |
| `CLOSET_MCP_ADDR` | `127.0.0.1:8081` (`:8081` no Docker) | endereço do MCP |
| `CLOSET_SITE_ADDR` | `127.0.0.1:8080` | endereço do site; só abre com o login do Cloudflare Access |
| `CLOSET_DATA_DIR` | `data` (`/data` no Docker) | onde ficam o banco e as fotos |
| `CLOSET_UPLOAD_LINKS` | desligado | `1` deixa o Claude enviar as fotos anexadas à conversa |
| `CLOSET_PUBLIC_URL` | `http://127.0.0.1:8081` | base dos links de upload |

Com `CLOSET_UPLOAD_LINKS=1`, o Claude cria um link temporário (30 fotos, 10 minutos) e envia os
anexos pelo terminal dele. O link só recebe fotos e funciona sem login, então o Access precisa de uma
exceção só para `/upload/`. Cada pessoa também libera o endereço no Claude, em Settings > Capabilities >
Allowed websites. Sem isso, resta a caixa de `add_photo`.

## Closets e usuários

O e-mail verificado pelo login decide qual closet abre, no site e no agente. Nenhuma ação do agente
aceita escolher outro, e quem não tem closet é recusado. No site, cada closet tem um endereço
(`/nome/`); um que a pessoa não pode ver responde como se não existisse.
Os closets da mesma família se veem no site, e só no site: o agente nunca sai do próprio.
Cada pessoa só muda o seu: no de outra, os botões não aparecem e as rotas de gravação respondem que não existe.
Sem login (modo local), os dois usam o primeiro closet.

    closet list
    closet create ENDEREÇO NOME
    closet rename ENDEREÇO NOVO-ENDEREÇO NOME
    closet tshirt ENDEREÇO GRAUS
    closet family ENDEREÇO FAMÍLIA     # "" tira da família
    closet assign E-MAIL ENDEREÇO

No servidor: `docker compose exec closet /closet list`. Pode rodar com o site no ar.

## Ações do agente

- Peças: `list_pieces`, `add_piece`, `edit_piece`, `remove_piece`
- Looks: `list_looks`, `save_look`, `edit_look`, `remove_look` (sem histórico: a ação devolve o antes e o depois)
- Uso: `record_wear`, `remove_wear` (o que a pessoa vestiu em cada dia)
- Categorias: `list_categories`, `create_category`, `remove_category` (só se nenhuma peça ou look usar)
- Histórico: `history`, `undo`
- Fotos: `add_photo` (abre a caixa, até 30 fotos por vez), `save_photo` (só a caixa usa),
  `view_photo`, `pending_photos` (enviadas e nunca usadas em uma peça)
  e, se ativado, `create_upload_link` (recebe os anexos da conversa)
- `ping`

A caixa embute o cliente oficial `@modelcontextprotocol/ext-apps` 1.7.5 (MIT), em
`internal/inbound/mcp/ui/vendor`.

## Dados

As tabelas são `closets`, `users` (e-mail e closet de cada um), `pieces` (peças), `types`, `brands`, `colors`, `weathers` e `occasions`
(categorias), `piece_colors`, `piece_weathers` e `piece_occasions` (ligações), `piece_details`
(ficha da loja), `photos` e `changes` (histórico das peças), e `looks`, `look_pieces` e `look_occasions`, e `wears` (peça e dia em que foi usada, com o look se houve um).
A temperatura de um look não fica guardada: sai do `warmth` das peças e do `tshirt_temp` do closet.
Cada closet numera as suas peças a partir de 1 (`number`); as categorias servem a todos. Uma peça só aceita categorias que já existem;
um nome novo entra com `create_category`, e as temperaturas são fixas.
Cada tipo pertence a um grupo (tabela `groups`, lista fixa), e cada grupo a uma aba: é daí que o site
monta a tela. Abas e grupos sem peças não aparecem.

Em `CLOSET_DATA_DIR`: `closet.db` (SQLite, com os arquivos `-wal` e `-shm` ao lado) e
`photos/`, com uma pasta por closet. Nada é apagado, fora um uso registrado por engano: remover só esconde a peça ou o look, e toda mudança de peça guarda o antes e o
depois, então pode ser desfeita.
