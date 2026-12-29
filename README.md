<p align="center">
  <img src="docs/imagens/icone.png" alt="Ícone do newPdfDing" width="128" height="128">
</p>

<h1 align="center">newPdfDing</h1>

<p align="center">
  <strong>Encontre seus PDFs pelo que eles dizem, não pelo nome do arquivo.</strong><br>
  Uma biblioteca de PDFs pessoal, no seu próprio servidor, com busca por significado, anotações e IA sob demanda.
</p>

<p align="center">
  <a href="https://github.com/edalcin/newPdfDing/actions/workflows/docker-publish.yaml"><img src="https://github.com/edalcin/newPdfDing/actions/workflows/docker-publish.yaml/badge.svg?branch=main" alt="Situação da CI"></a>
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white" alt="Go 1.27">
  <img src="https://img.shields.io/badge/SvelteKit-SPA-FF3E00?logo=svelte&logoColor=white" alt="SvelteKit">
  <img src="https://img.shields.io/badge/SQLite-FTS5-003B57?logo=sqlite&logoColor=white" alt="SQLite com FTS5">
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-AGPL--3.0-2EA44F" alt="Licença AGPL-3.0"></a>
</p>

<p align="center">
  <a href="#o-que-ele-faz">Recursos</a> ·
  <a href="#instalar">Instalar</a> ·
  <a href="#configurar">Configurar</a> ·
  <a href="#como-funciona-por-dentro">Arquitetura</a> ·
  <a href="#desenvolver">Desenvolver</a> ·
  <a href="#documentação">Documentação</a>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/biblioteca-escuro.png">
  <img src="docs/imagens/biblioteca-claro.png" alt="Biblioteca do newPdfDing com capas de PDFs em grade, caixa de busca, tags e filtros">
</picture>

Contratos, manuais, receitas escaneadas, artigos: quem junta PDFs conhece o documento que *sabe* que tem, mas não lembra onde guardou. O newPdfDing organiza, indexa e encontra esses arquivos, mesmo quando você não lembra a palavra exata.

Ele atende uma pessoa, sem assinatura nem conta em serviço de terceiros. É um único binário em Go, com SQLite embutido e a interface web no mesmo processo. A IA é opcional: sem ela, seus documentos não saem do servidor.

## O que ele faz

### Busca por significado

A mesma caixa procura pelas palavras e pelo sentido. No exemplo, o contrato não contém a palavra "rescisão": o texto fala em *"extinção antecipada do vínculo"*. Mesmo assim, ele vem em primeiro.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/busca-escuro.png">
  <img src="docs/imagens/busca-claro.png" alt="Busca por cláusula de rescisão, com o contrato de locação comercial em primeiro lugar">
</picture>

| Você busca | O documento diz |
|---|---|
| cláusula de rescisão | "extinção antecipada do vínculo" |
| superaquecimento do motor | "falha térmica por sobrecarga" |
| sobremesa sem glúten | uma receita de bolo que "não leva farinha de trigo" |

A busca por palavras funciona sempre. A busca por significado requer uma [chave do Gemini](#ativar-a-ia) e vale para os PDFs em que você clicou em **Embedar**.

### Pergunte ao documento

O **Chat do documento** responde só com base no texto do PDF e avisa quando o assunto não está nele. A conversa não fica guardada: **Copiar para Notas** a leva para o editor, onde você ajusta e salva.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/chat-escuro.png">
  <img src="docs/imagens/chat-claro.png" alt="Chat do documento respondendo sobre a multa do contrato e avisando que o texto não trata de sublocação">
</picture>

### Descrição e tags em um clique

**Descrever com IA** escreve um parágrafo de até 60 palavras. **Sugerir tags** propõe apenas tags que já existem no seu acervo, e um clique aplica cada uma.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/ia-escuro.png">
  <img src="docs/imagens/ia-claro.png" alt="Descrição gerada por IA para um contrato e a sugestão da tag jurídico">
</picture>

### Citação em APA e ABNT

**Gerar com IA**, no card **Citação**, monta a referência do documento nos dois padrões:

> **APA:** Zappi, D. C., Filardi, F. L. R., Leitman, P., […] & Zickel, C. S. (2015). Growing knowledge: an overview of Seed Plant diversity in Brazil. *Rodriguésia*, *66*(4), 1085–1113.
>
> **ABNT:** ZAPPI, Daniela C. *et al.* Growing knowledge: an overview of Seed Plant diversity in Brazil. **Rodriguésia**, Rio de Janeiro, v. 66, n. 4, p. 1085-1113, 2015.

- A IA lê os dados no PDF. Quando há DOI, eles são conferidos no [Crossref](https://www.crossref.org), a base de registro das editoras.
- O que não for encontrado é avisado na tela, em vez de inventado.
- Os dois textos ficam salvos e podem ser corrigidos à mão. **Copiar** preserva itálico e negrito em editores como o Word.

Sem DOI, os dados vêm só da leitura da IA: confira antes de usar.

### Leia e anote no navegador

O leitor tem destaques, comentários, formas, busca no texto, miniaturas e inversão de cores. Ele lembra a página em que você parou.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/leitor-escuro.png">
  <img src="docs/imagens/leitor-claro.png" alt="Leitor com um contrato aberto e três trechos destacados em verde, amarelo e rosa">
</picture>

<table>
  <tr>
    <th width="50%">Todos os destaques em um lugar</th>
    <th width="50%">O acervo sob controle</th>
  </tr>
  <tr>
    <td><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/destaques-escuro.png">
  <img src="docs/imagens/destaques-claro.png" alt="Lista de destaques, com o texto, a nota e a página de cada um">
</picture></td>
    <td><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/admin-escuro.png">
  <img src="docs/imagens/admin-claro.png" alt="Página de administração com totais do acervo e botões de backup">
</picture></td>
  </tr>
  <tr>
    <td valign="top">Destaques e comentários de todos os PDFs, com exportação em JSON e YAML.</td>
    <td valign="top">Totais, espaço em disco, reindexação da busca, e backup e restauração do banco.</td>
  </tr>
</table>

### E mais

| Área | Recursos |
|---|---|
| **Biblioteca** | Grade, lista, compacto ou mínimo; 7 ordenações; favoritos, arquivamento e rolagem infinita. |
| **Envio** | Um ou vários PDFs de uma vez. A capa e o texto são extraídos no navegador, e o documento já entra na busca. |
| **Pasta observada** | Opcional: PDFs deixados em uma pasta entram sozinhos no acervo, com as tags que você definir. |
| **Tags** | Autocompletar e criar na ficha do PDF, filtrar na biblioteca, e renomear, excluir ou fundir em **Tags**. |
| **Compartilhamento** | Link público de leitura, com contador de visualizações. Não tem senha nem validade: vale até você revogar. |
| **Notas** | Editor de texto rico em cada PDF, com aviso antes de sair sem salvar. |
| **Aparência** | Tema claro, escuro ou o do sistema. Pode ser instalado como aplicativo (PWA). |

## Instalar

### Docker

```bash
docker run -d \
  --name newpdfding \
  --restart unless-stopped \
  --read-only \
  --cap-drop=ALL \
  -p 8000:8000 \
  -e ADMIN_PASSWORD=change-me \
  -e DB_PATH=/data/newpdfding.db \
  -e FILES=/files \
  -v newpdfding-data:/data \
  -v newpdfding-files:/files \
  ghcr.io/edalcin/newpdfding:latest
```

Troque a senha, abra `http://localhost:8000` e entre. O container roda sem root e só escreve nos dois volumes, por isso `--read-only` e `--cap-drop=ALL` são recomendados.

> [!IMPORTANT]
> Fora do `localhost`, use HTTPS, com um proxy reverso à frente. O cookie de sessão é marcado como `Secure`, e o navegador não o guarda em um endereço `http://` comum.

### Docker Compose

```bash
git clone https://github.com/edalcin/newPdfDing.git
cd newPdfDing
cp .env.example .env          # defina ADMIN_PASSWORD e revise o resto
docker compose up --build -d
```

### Unraid

O [guia para Unraid](UNRAID.md) traz os campos exatos de **Docker → Add Container**: porta, volumes e variáveis.

### Backup

O backup em **Administração** contém o banco: metadados, tags, anotações e configurações. **Os PDFs não estão nele.** Copie também o volume montado em `/files`.

## Configurar

### Ativar a IA

1. Crie uma chave em [aistudio.google.com/apikey](https://aistudio.google.com/apikey).
2. Defina `GEMINI_API_KEY` no container e reinicie-o.
3. Em **Configurações → IA**, escolha o modelo de texto para descrição, tags, citação e chat.
4. Clique em **Embedar** nos PDFs que devem entrar na busca por significado.

> [!NOTE]
> Com a chave definida, o texto dos PDFs em que você usa esses recursos é enviado à API do Gemini, assim como o que você digita na busca. Ao gerar uma citação, o DOI do documento é enviado ao Crossref. Nenhum PDF é processado sem um clique seu, e quem abre um link compartilhado não tem acesso à IA.

O estado de cada PDF aparece no ícone de cérebro, e a biblioteca filtra por ele: **Sem embedding**, **Atualizado** ou **Desatualizado**, quando o nome, a descrição ou o texto mudou. PDFs escaneados sem texto extraível não têm descrição, tags sugeridas, citação nem chat.

### Variáveis de ambiente

| Variável | Obrigatória | Default |
|---|---|---|
| `ADMIN_PASSWORD` | Sim | — |
| `DB_PATH` | Sim | — |
| `FILES` | Sim | — |
| `LISTEN_ADDR` | Não | `:8000` |
| `BASE_URL` | Não | derivado da requisição |
| `SESSION_IDLE_MINUTES` | Não | `43200` |
| `MAX_UPLOAD_MB` | Não | `200` |
| `TRUST_PROXY_HEADERS` | Não | `false` |
| `LOG_LEVEL` | Não | `info` |
| `GEMINI_API_KEY` | Não | *(vazio — desliga a busca semântica e os recursos de IA)* |
| `CONSUME_ENABLE` | Não | `false` |
| `CONSUME_DIR` | Não | `<FILES>/consume` |
| `CONSUME_INTERVAL_MINUTES` | Não | `5` |
| `CONSUME_TAGS` | Não | `""` |
| `CONSUME_SKIP_EXISTING` | Não | `true` |

A [referência completa](refatoracao/07-docker-ci-deploy.md#variáveis-de-ambiente) explica cada uma, e o [`.env.example`](.env.example) serve de modelo.

## Como funciona por dentro

```mermaid
flowchart LR
    N["Navegador<br/>SvelteKit, pdf.js e EmbedPDF"] -->|API REST| S["Servidor Go<br/>binário único"]
    P["Pasta observada<br/>(opcional)"] --> S
    S --> D[("SQLite<br/>metadados, FTS5 e vetores")]
    S --> F["Arquivos PDF"]
    S -.->|só com chave| G["API Gemini"]
    S -.->|"DOI, ao gerar citação"| C["Crossref"]
```

Cada busca gera duas listas: a das palavras (FTS5) e a do significado (similaridade de cosseno entre vetores). As duas são fundidas por *Reciprocal Rank Fusion*:

```mermaid
flowchart LR
    Q["Sua busca"] --> L["Palavras<br/>FTS5"]
    Q -.-> V["Significado<br/>vetores"]
    L --> R["Fusão RRF"]
    V -.-> R
    R --> O["Resultados"]
```

O embedding roda em uma fila, um PDF por vez, e a interface acompanha o andamento ao vivo. O modelo é [fixo no código](docs/adr/0001-modelo-de-embedding-fixo-no-codigo.md), porque trocá-lo invalidaria os vetores gravados. Também [não há embedding em massa](docs/adr/0002-sem-embedding-em-massa.md), por decisão de projeto.

## Desenvolver

Requer Go 1.27+ e Node 22+.

```bash
# Interface: gera frontend/build
cd frontend
npm ci
npm run build
cd ..

# O binário embute a interface a partir desta pasta
cp -r frontend/build/. internal/server/web/dist/

# Servidor local em http://localhost:8000
export ADMIN_PASSWORD=dev DB_PATH=./dev.db FILES=./dev-files
go run ./cmd/newpdfding
```

Verificações:

```bash
go test ./...
cd frontend && npm run check
```

## Documentação

- [Arquitetura e especificação](refatoracao/README.md): dados, API, interface, implantação e segurança.
- [Busca híbrida](refatoracao/04-busca-hibrida.md): texto embedado, fusão, custo e limites de escala.
- [Segurança](SECURITY.md): como relatar uma vulnerabilidade.
- [Glossário](CONTEXT.md): termos do projeto.
- [Próximos passos](docs/proximosPassos.md) e [histórico de mudanças](CHANGELOG.md).

Encontrou um problema ou tem uma ideia? [Abra uma issue](https://github.com/edalcin/newPdfDing/issues).

## Licença

[AGPL-3.0](LICENSE). O newPdfDing é derivado do [PdfDing](https://github.com/mrmn2/PdfDing), de [mrmn2](https://github.com/mrmn2).

<sub>As telas mostram um acervo fictício, criado para esta página.</sub>
