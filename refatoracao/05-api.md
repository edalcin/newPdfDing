# 05 — Contrato de API

Contrato REST completo do backend. Todas as rotas ficam sob `/api`, com uma única exceção declarada (`GET /healthz`, fora do prefixo por convenção de healthcheck de infraestrutura). Toda rota exige sessão válida (cookie), exceto as marcadas **Público** na coluna Auth de cada tabela abaixo. Arquitetura geral em [Arquitetura](01-arquitetura.md), schema completo em [Modelo de dados](02-modelo-de-dados.md).

## Convenções gerais

- **Formato**: todas as respostas são JSON, com três exceções: rotas que servem binário (`.../file`, `.../preview`, `.../download`, `.../shared/{id}/file`), `GET /healthz` (texto puro `ok`) e `GET /s/{share_id}` (HTML da SPA).
- **Erros**: toda resposta de erro usa o envelope `{"error": "mensagem"}` com o status HTTP adequado (as rotas binárias e `/healthz` retornam apenas o status, sem corpo JSON). Ver [Legenda de status HTTP](#legenda-de-status-http).
- **Sucesso**: criação → `201` com o recurso criado; atualização → `200` com o recurso atualizado; remoção → `204` sem corpo; listagens paginadas → `200` `{"items":[...], "next_cursor": "<cursor>|null"}`.
- **Autenticação**: cookie de sessão (`HttpOnly; Secure; SameSite=Lax`). Mecanismo completo, expiração e rate limit de login em [Segurança](08-seguranca.md).
- **CSRF**: todo método não idempotente (`POST`/`PUT`/`PATCH`/`DELETE`) exige o header `X-CSRF-Token` além do cookie, exceto as rotas públicas de compartilhamento (somente leitura). Mecanismo completo em [Segurança](08-seguranca.md).
- **Paginação por cursor**: usada em `GET /api/pdfs` e `GET /api/annotations`. O `cursor` é uma string opaca; formato exato e regra de comparação documentados em [Frontend](06-frontend.md). As demais listagens (`tags`, `shares`) não são paginadas — devolvem array completo.
- **Upload**: corpo limitado por `MAX_UPLOAD_MB` (ver [Docker/CI/Deploy](07-docker-ci-deploy.md)); tipo validado pelos magic bytes `%PDF-` lidos do próprio stream (ver [Segurança](08-seguranca.md)).
- **Representação de PDF**: toda resposta que devolve um PDF traz as colunas de `pdfs` (ver [Modelo de dados](02-modelo-de-dados.md)) mais `tags: [{"id","name"}]`, `notes_html` (o Markdown bruto de `notes` renderizado por `goldmark` e sanitizado por `bluemonday.UGCPolicy()` antes de sair no JSON — ver [Segurança](08-seguranca.md)), `embedding_status: "none"|"current"|"stale"` (ver [Embedding sob demanda](#embedding-sob-demanda)) e `has_text: bool` (se existe linha em `pdf_text` para o documento — só populado em `GET /api/pdfs/{id}`, não na listagem `GET /api/pdfs`; usado pelo viewer para decidir se faz o backfill de texto, ver [PDFs](#pdfs), nota sobre `POST .../text`). `storage_key` e `preview_key` são detalhes internos e não são expostos — a URL de arquivo/preview é sempre relativa à rota (`/api/pdfs/{id}/file`, `/api/pdfs/{id}/preview`), nunca a chave crua de storage.
- **"Admin"** nas rotas abaixo é um rótulo funcional (tela de administração), não uma permissão distinta — o produto tem um único usuário (ver [Visão geral](00-visao-geral.md)).

## Legenda de status HTTP

| Código | Significado |
|---|---|
| `400` | Validação de payload ou parâmetros falhou |
| `401` | Sem sessão válida (cookie ausente, inválido ou expirado) |
| `404` | Recurso inexistente |
| `409` | Conflito (duplicata, nome em uso, embedding já em curso) |
| `413` | Corpo da requisição acima de `MAX_UPLOAD_MB` |
| `415` | Tipo de conteúdo inválido (ex.: arquivo sem assinatura `%PDF-`) |
| `429` | Limite de tentativas excedido (rate limit) |
| `500` | Erro interno do servidor |

Código adicional, específico das rotas que gravam arquivo em disco (fora da lista genérica acima — ver [Storage](03-storage.md)):

| Código | Significado |
|---|---|
| `507` | Disco cheio durante a gravação (`Put`); nenhuma linha é inserida no banco |

## Auth

| Método | Caminho | Auth | Payload | Resposta |
|---|---|---|---|---|
| `POST` | `/api/auth/login` | Público¹ | `{"password": "string"}` | `200` + `Set-Cookie` com o token de sessão |
| `POST` | `/api/auth/logout` | Sessão | — | `200`; cookie expirado e linha removida de `sessions` |
| `GET` | `/api/auth/session` | Público¹ | — | `200` `{"authenticated": true\|false}` |

Erros: `POST /login` → `400` (payload malformado), `401` (senha incorreta), `429` (6ª tentativa dentro da janela de bloqueio — ver [Segurança](08-seguranca.md)), `500`. `POST /logout` → `401`, `500`. `GET /session` → `500`.

¹ `login` e `session` precisam funcionar sem sessão prévia — são, respectivamente, o mecanismo que **cria** a sessão e a checagem que a SPA usa antes de saber se uma existe. `logout` já exige o cookie, pois precisa saber qual sessão invalidar.

## PDFs

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/pdfs` | Query: `q, tag, starred, archived, embedding, sort, cursor, limit` | `200` `{"items":[<PDF>...], "next_cursor"}` |
| `POST` | `/api/pdfs` | Multipart: `file` (obrigatório), `preview`, `text` (opcionais), `name`, `description`, `tags` | `201` PDF criado |
| `POST` | `/api/pdfs/bulk` | Multipart com múltiplos `file` (um conjunto de metadados por arquivo) | `201` `{"results":[{"status":"created","pdf_id"}\|{"status":"duplicate","pdf_id","name"}, ...]}` |
| `GET` | `/api/pdfs/{id}` | — | `200` PDF completo |
| `PATCH` | `/api/pdfs/{id}` | JSON parcial: `name, description, notes, tags, starred, archived, current_page` | `200` PDF atualizado |
| `DELETE` | `/api/pdfs/{id}` | — | `204` |
| `GET` | `/api/pdfs/{id}/file` | Header `Range` opcional | `200`/`206`, `application/pdf`, `Accept-Ranges: bytes` |
| `GET` | `/api/pdfs/{id}/preview` | — | `200` `image/png` |
| `POST` | `/api/pdfs/{id}/text` | `{"text": "string"}` | `200` `{"text":"ok"}` |
| `PUT` | `/api/pdfs/{id}/file` | Corpo: PDF editado | `200` `{"revision": <n>}` |
| `GET` | `/api/pdfs/{id}/download` | — | `200`, `Content-Disposition: attachment; filename="<name>.pdf"` |
| `POST` | `/api/pdfs/bulk-actions` | `{"action": "delete"\|"archive"\|"unarchive"\|"star"\|"unstar", "ids": ["..."]}` | `200` `{"updated": <n>}` |

Todas exigem **Sessão**.

`embedding=none|current|stale` mantém só os PDFs naquele estado de embedding (ver [Busca híbrida](04-busca-hibrida.md), "Estado de embedding"). É o único filtro sem coluna correspondente: o estado é derivado de um hash de conteúdo a cada leitura, então a listagem varre a sequência ordenada em lotes e devolve como cursor o cursor da última linha mantida — a paginação por cursor continua valendo. Combinado com `q`, é aplicado sobre a página única já fundida por RRF.

Erros por rota:
- `GET /api/pdfs` → `400` (parâmetro inválido, ex. `sort`/`cursor` malformado, ou `embedding` fora de `none\|current\|stale`), `401`, `500`.
- `POST /api/pdfs` → `400`, `401`, `409` (SHA-256 duplicado — ver [Comportamento de duplicidade](#comportamento-de-duplicidade)), `413`, `415`, `500`, `507`.
- `POST /api/pdfs/bulk` → `400`, `401`, `413`, `415`, `500`, `507` (duplicatas por item **não** geram `409` de requisição — ficam no array `results`, ver abaixo).
- `GET /api/pdfs/{id}` → `401`, `404`, `500`.
- `PATCH /api/pdfs/{id}` → `400`, `401`, `404`, `500`.
- `DELETE /api/pdfs/{id}` → `401`, `404`, `500`.
- `GET .../file`, `.../preview`, `.../download` → `401`, `404` (PDF inexistente no banco, **ou** arquivo ausente em disco — log de aviso citando `pdf_id` e chave, ver [Storage](03-storage.md)), `500`.
- `POST .../text` → `400` (`text` vazio ou payload malformado), `401`, `404`, `413`, `500`.
- `PUT .../file` → `400`, `401`, `404`, `413`, `415`, `500`, `507`.
- `POST /api/pdfs/bulk-actions` → `400` (`action` inválida), `401`, `500`.

Notas:
- `sort` aceita `newest|oldest|name_asc|name_desc|most_viewed|least_viewed|recently_viewed` — mesma lista fechada de `pdf.sorting`, default `newest` (ver [Modelo de dados](02-modelo-de-dados.md)).
- `tags` no upload é uma string com tags separadas por espaço, normalizada como em `Tag.parse_tag_string` (ver [Modelo de dados](02-modelo-de-dados.md)).
- `DELETE /api/pdfs/{id}` remove em cascata `pdf_tags`, `pdf_annotations`, `shares` e `pdf_embeddings` (todos `ON DELETE CASCADE`) e apaga PDF/preview do storage (ver [Storage](03-storage.md)).
- Editar `name`, `description` ou o texto extraído pode tornar `embedding_status` igual a `stale` (ver [Embedding sob demanda](#embedding-sob-demanda)).
- `PATCH` alterando `current_page` é o mecanismo usado pelo viewer para salvar a página atual, com debounce no cliente (ver [Frontend](06-frontend.md)).
- `POST .../text` backfila `pdf_text` para documentos que chegaram sem texto extraído (histórico: import do banco legado — comando `-import-legacy`, executado uma vez e depois removido do binário nesta sessão — ou watch-dir, que continua ativa). O viewer chama essa rota automaticamente ao abrir um PDF cujo `has_text` é `false`, extraindo o texto no navegador com o mesmo pdf.js do upload (ver [Frontend](06-frontend.md)). Também pode tornar `embedding_status` igual a `stale` se o documento já tivesse um embedding com hash calculado sobre o corpo vazio.

## Embedding sob demanda

| Método | Caminho | Payload | Resposta de sucesso |
|---|---|---|---|
| `POST` | `/api/pdfs/{id}/embed` | — (sem corpo) | `202` `{"state":"queued"}` |
| `GET` | `/api/embed/jobs` | — | `200` `{"jobs": {"<pdf_id>": {"state","error"}}}` — mapa só com os documentos que têm job rastreado |

Todas exigem **Sessão**.

`POST .../embed` **apenas enfileira** o documento `{id}` (`202`) — a extração de texto e a chamada à API Gemini rodam depois, num worker único em background que drena a fila em série (`internal/server/embedqueue.go`, `StartEmbedWorker`), garantindo que nunca haja duas chamadas Gemini simultâneas. Não existe endpoint de embedding em lote nem "embedar todos": embedar é sempre um documento por acionamento explícito do usuário; a fila só serializa acionamentos concorrentes, não os cria sozinha — não existe worker de varredura do acervo nem `time.Ticker` que enfileire nada por conta própria (ver [Frontend](06-frontend.md), "Botão de embedding — máquina de estados").

Estados do job, expostos em `GET /api/embed/jobs` como `{"state", "error"}` por `pdf_id`:

| Estado | Significado |
|---|---|
| `queued` | Na fila, aguardando o worker. |
| `extracting` | Worker extraindo o texto do documento. |
| `embedding` | Worker chamando a API Gemini. |
| `done` | Embedding gravado com sucesso — a linha some do mapa 60s depois. |
| `failed` | Falhou (texto não extraível, chamada Gemini falhou, erro interno); a mensagem vem em `error` e a linha permanece no mapa até ser reenfileirada. |

Erros de `POST .../embed`, validados de forma síncrona antes de enfileirar — falhas depois disso viram job `failed`, nunca um código HTTP:

| Código | Motivo |
|---|---|
| `401` | Sem sessão |
| `404` | Documento inexistente |
| `409` | Já existe um job não terminal (`queued`/`extracting`/`embedding`) para este documento |
| `412` | `GEMINI_API_KEY` ausente — corpo `{"error":"busca semântica desabilitada"}` |
| `503` | Fila cheia (buffer de 256 jobs pendentes) |
| `500` | Erro interno |

Erros de `GET /api/embed/jobs`: `401`, `500`.

`GET /api/pdfs` e `GET /api/pdfs/{id}` devolvem o campo derivado `embedding_status` (`none`, `current` ou `stale`) que habilita/desabilita o botão na interface — ver [PDFs](#pdfs) e [Busca híbrida](04-busca-hibrida.md).

## Modelos de IA

Rotas usadas pela área "Configurações → IA" e pelos recursos de IA da página do PDF: descrição, tags, citação e chat ([Frontend](06-frontend.md)); mecânica do `GeminiClient` (autenticação por header, `ListModels`, `GenerateText`) em [Busca Híbrida](04-busca-hibrida.md#autenticação-por-header).

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/ai/models` | — | `200` `{"text":[{"name","display_name"}...]}` — lista nunca `null`, sempre `[]` quando vazia |
| `POST` | `/api/pdfs/{id}/describe` | — | `200` `{"description":"<texto>"}` — não persiste; o frontend salva pelo `PATCH /api/pdfs/{id}` já existente |
| `POST` | `/api/pdfs/{id}/suggest-tags` | — | `200` `{"tags":["..."]}` — sempre um array, nunca `null`; contém **apenas** nomes de tags já existentes no acervo (filtro determinístico no servidor, não confiança no prompt) |
| `POST` | `/api/pdfs/{id}/chat` | `{"question":"...","history":[{"question":"...","answer":"..."}]}` | `200` `{"answer":"<markdown>","answer_html":"<html sanitizado>","truncated":bool}` — Chat do documento; o servidor não guarda a conversa, o navegador reenvia o histórico a cada pergunta. O texto extraído inteiro vai ao modelo até 400 000 caracteres (`truncated` indica corte) |

| `POST` | `/api/pdfs/{id}/citation` | — | `200` `{"citation_apa":"...","citation_abnt":"...","missing":["ano"],"source":"crossref"\|"document","notice":"..."}` — não persiste; o frontend salva pelo `PATCH /api/pdfs/{id}` |

Todas exigem **Sessão**.

Erros por rota:
- `GET /api/ai/models` → `401`; `412` `GEMINI_API_KEY` ausente; `502` a listagem falhou na API Gemini (mensagem sanitizada, nunca o corpo bruto do upstream).
- `POST /api/pdfs/{id}/describe`, `POST /api/pdfs/{id}/suggest-tags` e `POST /api/pdfs/{id}/citation` → `401`; `404` PDF inexistente; `412` `GEMINI_API_KEY` ausente, ou nenhum modelo de texto escolhido em Configurações → IA (`settings['ai.text_model']` vazio); `422` documento sem texto extraído (mesma extração sob demanda do backfill do viewer — ver [Busca Híbrida](04-busca-hibrida.md#backfill-de-texto-pdf_text-ausente)); `502` a chamada generativa falhou na API Gemini; `500` erro interno.

`suggest-tags` nunca inventa uma tag: a resposta do modelo é normalizada (minúsculas, sem espaços nas bordas) e cruzada contra `GET /api/tags`, descartando qualquer linha que não bata com uma tag existente, cortada em 5 sugestões.

`citation` divide o trabalho em três: o modelo só extrai campos bibliográficos em JSON, o servidor consulta o Crossref (`https://api.crossref.org/works/{doi}`) quando há DOI, e o pacote `internal/citation` monta os textos em APA 7 e ABNT NBR 6023:2018. Um DOI ou link que não aparece no texto do documento é descartado antes da consulta; um DOI registrado com outro título é ignorado, porque costuma ser de uma obra citada. Os dados do Crossref prevalecem e as lacunas ficam com o que a IA leu. Falha do Crossref não falha a rota: `source` volta `document` e `notice` explica. Dado ausente sai com a convenção da norma e o nome do campo entra em `missing`.

Os campos `citation_apa` e `citation_abnt` da representação de PDF são texto com `*itálico*` e `**negrito**`, editáveis por `PATCH /api/pdfs/{id}`; `citation_apa_html` e `citation_abnt_html` são a versão renderizada e sanitizada. `GET /api/shared/{id}` devolve os quatro vazios.

`chat` valida a entrada antes de chamar o modelo: pergunta com 1–2000 caracteres, no máximo 20 trocas no histórico, corpo até 200 KB → `400` (ou `413` para o corpo) com mensagem legível; demais códigos iguais aos de `describe`. O prompt restringe a resposta ao conteúdo do documento, em português do Brasil.

## Anotações

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/annotations` | Query: `kind=comment\|highlight` (opcional), `pdf_id` (opcional), `cursor` | `200` `{"items":[<Anotação>...], "next_cursor"}` |
| `POST` | `/api/pdfs/{id}/annotations` | `{"kind":"comment"\|"highlight", "page": <n>, "text": "string"}` | `201` anotação criada |
| `PATCH` | `/api/annotations/{id}` | `{"text": "string"}` | `200` anotação atualizada |
| `DELETE` | `/api/annotations/{id}` | — | `204` |
| `GET` | `/api/annotations/export` | Query: `kind`, `pdf_id`, `format=json\|yaml` | `200` download (`Content-Disposition: attachment`) |

Todas exigem **Sessão**.

Erros por rota:
- `GET /api/annotations` → `400` (`kind` inválido), `401`, `500`.
- `POST /api/pdfs/{id}/annotations` → `400` (`kind` fora de `comment`/`highlight`, `page` ausente), `401`, `404` (PDF inexistente), `500`.
- `PATCH /api/annotations/{id}` → `400`, `401`, `404`, `500`.
- `DELETE /api/annotations/{id}` → `401`, `404`, `500`.
- `GET /api/annotations/export` → `400` (`format` inválido), `401`, `500`.

## Tags

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/tags` | — | `200` `[{"id","name","count"}]` |
| `PATCH` | `/api/tags/{id}` | `{"name": "string"}` | `200` tag renomeada |
| `DELETE` | `/api/tags/{id}` | — | `204` |
| `POST` | `/api/tags/substitute` | `{"from_id": "string", "to_id": "string"}` | `200` tags fundidas |

Todas exigem **Sessão**.

Erros por rota:
- `GET /api/tags` → `401`, `500`.
- `PATCH /api/tags/{id}` → `400`, `401`, `404`, `409` (nome já em uso — `idx_tags_name`), `500`.
- `DELETE /api/tags/{id}` → `401`, `404`, `500`.
- `POST /api/tags/substitute` → `400` (`from_id == to_id`), `401`, `404` (algum dos dois ids inexistente), `500`.

Notas: nomes de tag podem conter `/`; a normalização preserva esse separador para uma futura hierarquia (ver [Modelo de dados](02-modelo-de-dados.md), "Regra de normalização de tags") — o modo árvore que a exploraria nunca foi implementado, a lista de tags na SPA é sempre plana. `POST /api/tags/substitute` move todas as associações de `from_id` para `to_id` sem duplicar linha em `pdf_tags` (chave composta `pdf_id, tag_id`) e remove `from_id`. Toda mutação que afeta PDFs (renomear, excluir, fundir) dispara reindexação FTS5 dos documentos afetados, na mesma transação (ver [Busca híbrida](04-busca-hibrida.md)).

## Compartilhamento

| Método | Caminho | Auth | Payload | Resposta |
|---|---|---|---|---|
| `POST` | `/api/pdfs/{id}/share` | Sessão | — | `201` `{"id","url"}` |
| `DELETE` | `/api/pdfs/{id}/share` | Sessão | — | `204` |
| `GET` | `/api/shares` | Sessão | — | `200` `[{"id","pdf_id","pdf_name","views","created_at"}]` |
| `GET` | `/s/{share_id}` | Público | — | `200` HTML da SPA em modo compartilhado |
| `GET` | `/api/shared/{share_id}` | Público | — | `200` metadados do PDF, com os campos de citação vazios; incrementa `views` |
| `GET` | `/api/shared/{share_id}/file` | Público | Header `Range` opcional | `200`/`206` stream do PDF |

Erros por rota:
- `POST /api/pdfs/{id}/share` → `401`, `404`, `409` (PDF já compartilhado — `shares.pdf_id` é `UNIQUE`), `500`.
- `DELETE /api/pdfs/{id}/share` → `401`, `404`, `500`.
- `GET /api/shares` → `401`, `500`.
- `GET /s/{share_id}` → `404` (share inexistente ou revogado), `500`.
- `GET /api/shared/{share_id}` → `404`, `500`.
- `GET /api/shared/{share_id}/file` → `404`, `500`.

O compartilhamento público não tem senha nem expiração — mesmo comportamento do produto atual; é adição de escopo posterior, não parte desta refatoração.

## Preferências

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/settings` | — | `200` mapa completo chave→valor |
| `PATCH` | `/api/settings` | Mapa parcial `{"chave": "valor", ...}` | `200` mapa atualizado |

Todas exigem **Sessão**. Chaves e valores válidos são a lista fechada de [Modelo de dados](02-modelo-de-dados.md) — `PATCH` rejeita qualquer chave ou valor fora dela.

Erros por rota:
- `GET /api/settings` → `401`, `500`.
- `PATCH /api/settings` → `400` (chave desconhecida ou valor fora da lista fechada), `401`, `500`.

## Admin

| Método | Caminho | Payload | Resposta |
|---|---|---|---|
| `GET` | `/api/admin/info` | — | `200` `{"pdfs_count","tags_count","files_bytes","embed_model":"models/gemini-embedding-2","embedding_status_counts":{"none","current","stale"}}` |
| `POST` | `/api/admin/reindex` | — | `200` `{"reindexed": true}` |
| `GET` | `/api/admin/backup` | — | `200` binário `application/vnd.sqlite3`, `Content-Disposition: attachment` |
| `POST` | `/api/admin/restore` | corpo bruto: arquivo `.db`/`.sqlite3` | `200` `{"restored": true, "restarting": true}` |

Todas exigem **Sessão**.

Erros por rota:
- `GET /api/admin/info` → `401`, `500`.
- `POST /api/admin/reindex` → `401`, `500`.
- `GET /api/admin/backup` → `401`, `500`.
- `POST /api/admin/restore` → `400` (upload vazio, não é SQLite, `PRAGMA integrity_check` falhou, ou faltam as tabelas `pdfs`/`tags`/`settings`), `401`, `413` (excede `MAX_UPLOAD_MB`), `500`.

`POST /api/admin/reindex` reconstrói **somente** o índice FTS5 (`delete-all` + `INSERT ... SELECT`, ver [Busca híbrida](04-busca-hibrida.md)) — não dispara embedding de nada, porque embedding é sempre sob demanda. Não existe endpoint de storage: não há backend para escolher (ver [Storage](03-storage.md)).

`GET /api/admin/backup` gera o arquivo com `VACUUM INTO` (primitiva nativa de backup online do SQLite): produz uma cópia coerente de arquivo único, sem WAL, mesmo com o servidor respondendo outras requisições — não pausa escritores. Contém apenas o banco (metadados, tags, anotações, configurações, embeddings); os PDFs em si vivem em `FILES` e não fazem parte do backup.

`POST /api/admin/restore` valida o upload (`PRAGMA integrity_check` + presença das tabelas obrigatórias) antes de tocar no banco em uso. Validado, fecha a conexão ativa, remove os sidecars `-wal`/`-shm` do banco anterior e substitui o arquivo em `DB_PATH` pelo upload. Em seguida envia `SIGTERM` a si mesmo — o mesmo caminho de shutdown gracioso que o processo já usa para o sinal do SO (ver `cmd/newpdfding/main.go`) — para que a política de restart do container (`restart: unless-stopped` em `compose.yaml`) suba um processo novo com todo store e worker reabertos contra o arquivo restaurado. Fora de um orquestrador com restart automático, o processo simplesmente encerra após o `SIGTERM` e precisa ser iniciado de novo manualmente.

## Saúde

| Método | Caminho | Auth | Payload | Resposta |
|---|---|---|---|---|
| `GET` | `/healthz` | Público | — | `200` corpo texto `ok` |

Única rota fora do prefixo `/api` — convenção padrão para healthchecks de infraestrutura, usada pelo `HEALTHCHECK` do Dockerfile (ver [Docker/CI/Deploy](07-docker-ci-deploy.md)). Não usa o envelope `{"error":...}` porque não retorna erro estruturado.

Erros: `500` (ex.: banco inacessível).

## Comportamento de duplicidade

Detecção por SHA-256, com índice único `idx_pdfs_sha256` (ver [Modelo de dados](02-modelo-de-dados.md)). O hash é sempre calculado no servidor durante o próprio streaming do upload — nunca aceito do cliente.

| Caminho de entrada | Comportamento em duplicata |
|---|---|
| `POST /api/pdfs` | `409` `{"error":"PDF já existe","pdf_id":"<id>","name":"<nome>"}`; nada é gravado — nem linha em `pdfs`, nem arquivo em disco. |
| `POST /api/pdfs/bulk` | Regra idêntica, aplicada **por item**: cada arquivo do lote é verificado individualmente; o item duplicado entra no array `results` com `{"status":"duplicate","pdf_id":"<id>","name":"<nome>"}`, sem interromper o processamento dos demais itens do lote. |
| Watch-dir (`CONSUME_DIR`, processo de background — não é uma rota HTTP; ver [Storage](03-storage.md) e [Docker/CI/Deploy](07-docker-ci-deploy.md)) | Ao detectar hash já existente, apenas grava um log e apaga o arquivo de `CONSUME_DIR`; nenhum registro é criado e não há resposta HTTP para reportar. |

## Ver também

- [Modelo de dados](02-modelo-de-dados.md) — schema completo, chaves de `settings`, normalização de tags.
- [Storage](03-storage.md) — entrega de arquivo, `Range`, falhas de disco.
- [Busca híbrida](04-busca-hibrida.md) — FTS5, embeddings, fusão RRF, `embedding_status`.
- [Frontend](06-frontend.md) — formato do cursor de paginação, ponte `postMessage` do viewer.
- [Docker/CI/Deploy](07-docker-ci-deploy.md) — `MAX_UPLOAD_MB` e demais variáveis de ambiente.
- [Segurança](08-seguranca.md) — cookies, CSRF, rate limit, validação de upload.
