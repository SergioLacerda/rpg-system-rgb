# Arquitetura de Persistência, Carga e Busca da Skill `rgb-maker` (Avaliação para Delegação ao Reliquary)

Este documento descreve em detalhes como a skill **`rgb-maker`** (alias local `rpg-maker`) persiste, valida, lê, agrega e exporta conhecimento de campanha/história hoje, e define a fronteira técnica para avaliar a delegação da camada de **persistência e busca (`save / load / search / export`)** para um plugin dedicado (**Reliquary**).

---

## 1. Visão Geral da Arquitetura Atual

O `rgb-maker` segue uma separação estrita em duas camadas (ver ADR-015 e `internal/components/maker/types.go`):

1. **Camada Semântica (LLM — `skills/maker/`):**
   - Lê fontes brutas (textos e imagens).
   - Extrai entidades, observações visuais e conflitos seguindo regras de autoridade (`layer-separated`, `text-over-image`, `conflict-on-dispute`, `variant-preserved`, `non-canonical-status`).
   - Emite um payload estruturado em JSON (`BatchInput`).
2. **Camada Determinística (CLI Go — `cmd/rgb/maker.go`, `internal/app/maker.go`, `internal/components/maker/`):**
   - Roteia e valida o `BatchInput` contra schemas e invariantes de domínio.
   - Renderiza os artefatos Markdown em disco (`maker process`).
   - Calcula métricas do workspace (`maker stats`).
   - Gera projeções compactas para carregamento em chats (`maker export`).

> **Ponto-chave:** hoje **não existe banco de dados, índice invertido nem motor de busca** no runtime Go. A persistência é inteiramente baseada em **arquivo JSON monolítico de lote + arquivos Markdown derivados** em um diretório de workspace.

---

## 2. Modelo de Dados e Contratos

Todas as estruturas estão definidas em `internal/components/maker/types.go` e espelham os schemas YAML em `skills/maker/schemas/`.

### 2.1 Raiz de Persistência (`BatchInput`)

É o documento-mestre que representa o estado completo de um workspace/lote:

```json
{
  "report_id": "string",
  "input_batch": ["sources/text/...", "sources/images/..."],
  "entity_packages": [ /* EntityPackage[] */ ],
  "conflict_reports": [ /* ConflictReport[] */ ],
  "visual_observations": [ /* VisualObservation[] */ ],
  "open_questions": ["string"]
}
```

### 2.2 Entidade (`EntityPackage`)

Representa um elemento canônico/rascunho do universo (`npc`, `location`, `item`, `faction`, `other`):

| Campo | Tipo | Papel na Persistência |
|---|---|---|
| `id` | `string` (slug seguro) | Chave primária lógica (`^[a-z0-9-]+$`), vira nome do arquivo `<id>.md` |
| `entity_type` | enum | `npc` \| `location` \| `item` \| `faction` \| `other` |
| `status` | enum | `draft` \| `stale` \| `needs_review` \| `generated` |
| `source_refs` | `[]string` | Lista de rastreabilidade (`sources/text/<arquivo>#<seção>`) |
| `explicit_facts` | `[]ExplicitFact` | `{ field, value, source_ref }` — fatos declarados diretamente na fonte |
| `inferred_suggestions` | `[]InferredSuggestion` | `{ field, value, confidence (low\|medium\|high), rationale }` |
| `unresolved_fields` | `[]UnresolvedField` | `{ field, reason }` — lacunas ou campos em disputa aberta |
| `conflicts` | `[]string` | IDs de `ConflictReport` vinculados |
| `canonical_dependencies` | `[]string` | Opcional; vazio por padrão para manter isolamento de universo |
| `variants` | `[]EntityVariant` | `{ label, source_ref, summary, facts[] }` — versões alternativas/reboots preservadas sem sobrescrita |

### 2.3 Observação Visual (`VisualObservation`)

Registra aparência extraída de imagens (`text-over-image`: imagem governa apenas aparência):

| Campo | Tipo | Papel |
|---|---|---|
| `id` | `string` | Chave primária lógica |
| `status` | enum | `draft` \| `needs_review` \| `stale` \| `generated` |
| `source_ref` | `string` | Caminho da imagem ou pasta/catálogo |
| `appearance_facts` | `[]AppearanceFact` | `{ field, value, confidence }` |
| `linked_entity` | `string` (opcional) | Foreign key lógica para `EntityPackage.id` (vazia se não confirmada) |
| `non_authoritative_note` | `string` | Aviso explícito de não-autoridade factual |

### 2.4 Relatório de Conflito (`ConflictReport`)

Registra uma disputa de campo único (texto vs. texto, ou imagem vs. imagem em aparência):

| Campo | Tipo | Papel |
|---|---|---|
| `id` | `string` | Chave primária lógica |
| `status` | enum | `draft` \| `needs_review` \| `stale` \| `generated` |
| `field` | `string` | Nome do campo em disputa |
| `linked_entity` | `string` (opcional) | Foreign key lógica para `EntityPackage.id` |
| `claims` | `[]Claim` | `{ value, source_ref, source_kind (text\|image) }` |
| `resolution` | enum | `unresolved` \| `resolved_by_authority_rule` \| `resolved_by_user` |
| `resolution_note` | `string` (opcional) | Decisão preservada literalmente |

### 2.5 Relatório de Sessão (`MakerReport`)

Gerado deterministicamente por `AggregateMakerReport`:
- Lista IDs produzidos (`entity_packages`, `conflict_reports`, `visual_observations`).
- Consolida `open_questions` e `pending_decisions` (todas as entidades `needs_review`, observações sem `linked_entity`, conflitos `unresolved` e entidades com múltiplos `variants`).

---

## 3. Estrutura de Persistência em Disco (Layout do Workspace)

Um workspace gerenciado pelo `rgb-maker` (ex.: `.analysis/aurora/`) segue esta árvore:

```text
<workspace>/
├── sources/
│   ├── text/                         # Fontes textuais brutas (imutáveis pelo runtime)
│   └── images/                       # Imagens brutas (subpastas preservadas)
│       └── IMAGE_CATALOG.md          # Manifesto arquivo -> visual-observation (para 20+ imagens)
├── packages/
│   ├── <nome>-batch.json             # FONTE DE VERDADE ESTRUTURADA (BatchInput completo)
│   ├── maker-report.md               # Projeção Markdown do MakerReport
│   ├── entities/
│   │   └── <entity-id>.md            # Projeção Markdown por entidade (1 arquivo por ID)
│   ├── visual-observations/
│   │   └── <obs-id>.md               # Projeção Markdown por observação visual
│   └── conflicts/
│       ├── <conflict-id>.md          # Apenas conflitos com resolution == "unresolved"
│       └── resolved/
│           └── <conflict-id>.md      # Conflitos arquivados (resolved_by_user / authority_rule)
└── output-chat/                      # Projeção compacta para loading em chat LLM
    ├── 00_BOOT_PROMPT.md
    ├── 01_CORE_AND_RULES.md
    ├── 02_CAST_AND_FACTIONS.md
    └── 03_TECH_AND_LOCATIONS.md
```

### Hierarquia Real de Verdade

1. **Fonte primária (input bruto):** `sources/text/` e `sources/images/`.
2. **Fonte estruturada persistida:** `packages/<nome>-batch.json`.
3. **Views/projeções derivadas (sobrescritas a cada execução):**
   - `packages/entities/*.md`, `packages/visual-observations/*.md`, `packages/conflicts/**/*.md`, `packages/maker-report.md` (geradas por `maker process`).
   - `output-chat/*.md` (geradas por `maker export` a partir do JSON em `packages/*.json`).

> **Atenção operacional:** editar manualmente um `.md` em `packages/entities/` **não** atualiza o `<nome>-batch.json` nem o `output-chat/`. A próxima execução de `maker process` sobrescreve qualquer edição manual nos `.md`.

---

## 4. Ciclo de Escrita (`Save` / `maker process`)

Comando:
```bash
go run ./cmd/rgb maker process --batch <batch.json> [--index <semantic-index.json>] --out-dir <packages-dir>
```

Pipeline interno (`internal/components/maker/batch.go`):
1. **Deserialização:** `json.Unmarshal` integral do `batch.json` em `BatchInput`.
2. **Roteamento:** `RouteInputs` classifica `input_batch` em referências textuais vs. visuais.
3. **Validação determinística:**
   - Valida campos obrigatórios, enums, IDs seguros e invariantes de cada `EntityPackage`, `VisualObservation` e `ConflictReport`.
   - Opcionalmente valida `canonical_dependencies` contra `SemanticIndex` se `--index` for passado.
   - Se houver **qualquer** erro, aborta via `errors.Join` sem gravar nada em disco (atomicidade em nível de validação, mas não transacional em filesystem).
4. **Agregação:** `AggregateMakerReport` gera o `MakerReport` e calcula `pending_decisions`.
5. **Persistência (`WriteBatchFiles`):**
   - Grava `maker-report.md`.
   - Grava 1 arquivo `<id>.md` para cada item em `entities/` e `visual-observations/`.
   - Separa `ConflictReports`: `resolution == "unresolved"` vai para `conflicts/`, demais vão para `conflicts/resolved/`.
   - **Pruning (`pruneStaleMarkdowns`):** remove qualquer `.md` existente no diretório de destino cujo nome não esteja no conjunto `keep` do lote atual.

---

## 5. Ciclo de Leitura, Busca e Exportação (`Load / Search / Stats / Export`)

### 5.1 Leitura para Métricas (`maker stats`)

```bash
go run ./cmd/rgb maker stats --dir <workspace>
```
- Percorre `sources/text/`, `packages/entities/`, `packages/visual-observations/`, `packages/conflicts/` e `packages/conflicts/resolved/` contando arquivos `.md`, linhas e palavras (`os.ReadDir` + `os.ReadFile`).
- Percorre `sources/images/` recursivamente (`filepath.WalkDir`), ignorando `.md`, agrupando contagem por subpasta.
- Calcula a taxa de compressão (`EntityLines / RawTextLines`).

### 5.2 Leitura e Projeção para Contexto de Chat (`maker export`)

```bash
go run ./cmd/rgb maker export --dir <workspace> --out <output-chat>
```
- **Descoberta (`findWorkspaceBatchJSON`):** lê `workspace/packages/` e seleciona o **primeiro arquivo `.json`** encontrado.
- **Carga integral:** faz `json.Unmarshal` de todo o `BatchInput` em memória.
- **Indexação efêmera em memória (descartada após o comando):**
  - `indexVisualsByEntity`: `map[entityID][]VisualObservation` via `LinkedEntity`.
  - `groupEntitiesByType`: `map[entityType][]EntityPackage`.
- **Emissão dos 4 arquivos de contexto:**
  1. `00_BOOT_PROMPT.md` — instruções de carregamento e regras de fidelidade ao cânone.
  2. `01_CORE_AND_RULES.md` — entidades `other` + seção agregada `Open / Unresolved Mysteries` (coletada de todos os `UnresolvedFields`).
  3. `02_CAST_AND_FACTIONS.md` — TOC + `faction` + `npc` + linha `visual_reference` (primeiro `AppearanceFact` de cada observação vinculada).
  4. `03_TECH_AND_LOCATIONS.md` — TOC + `item` + `location` + linha `visual_reference`.

### 5.3 Como a "Busca" Funciona Hoje

Atualmente o `rgb-maker` **não possui comando `search` nem índice persistido**. Toda consulta acontece por uma de três vias externas:
1. **Full-context loading:** carregar os 4 arquivos de `output-chat/` inteiros na janela de contexto do LLM (~6k tokens no caso do Aurora — funciona bem até ~20k–30k tokens, mas não escala para múltiplos arcos/campanhas).
2. **Busca textual bruta no filesystem:** `rg` / `grep` sobre `packages/entities/*.md`, `packages/conflicts/**/*.md` ou `sources/text/`.
3. **Navegação manual por índice estático:** ler `maker-report.md` ou os cabeçalhos `## Index` do `output-chat/`.

---

## 6. Limitações e Gargalos Atuais (Motivação para o Reliquary)

| Dimensão | Estado Atual no `rgb-maker` | Impacto ao Escalar |
|---|---|---|
| **Granularidade de escrita** | Rewrite completo do `batch.json` e de todos os `.md` a cada mudança | Alto risco de erro/custo de tokens para o agente atualizar 1 fato em um JSON de 100KB+ |
| **Escrita incremental (CRUD)** | Inexistente (não há `upsert-entity`, `resolve-conflict`, `link-visual`) | Exige editar JSON gigante ou escrever scripts ad-hoc |
| **Consistência JSON vs. MD** | Unidirecional (`JSON -> MD`); editar `.md` gera drift silencioso | Facilmente quebra a fonte de verdade se alguém editar o Markdown |
| **Descoberta de lote** | `findWorkspaceBatchJSON` pega o primeiro `.json` em `packages/` | Ambíguo se houver mais de um `.json` no diretório |
| **Busca e recuperação** | Sem FTS, sem filtro estruturado (`type`, `status`, `source_ref`), sem grafo de relações, sem busca semântica | Não permite "buscar tudo ligado à Vetra ou ao Arco 3" sem ler tudo ou fazer `grep` |
| **Histórico / Auditoria** | Sem versionamento por entidade ou log de decisões fora do Git | Difícil rastrear *quando* e *por que* um fato mudou de `inferred` para `explicit` |
| **Multi-universo / Multi-campanha** | Isolado apenas por pasta manual (`--dir`) | Sem catálogo central de workspaces/coleções |

---

## 7. Fronteira de Delegação: `rgb-maker` + Reliquary

Se o **Reliquary** assumir a coordenação de persistência e runtime (`save / load / search`), a divisão de responsabilidades fica limpa:

```text
[Fontes Brutas: texto + imagens]
            │
            ▼
┌───────────────────────────────────────┐
│  Skill: rgb-maker (Camada Semântica)  │
│  - Extração de fatos e aparência      │
│  - Regras: layer-separated,           │
│    text-over-image, conflict-on-      │
│    dispute, variant-preserved         │
│  - Mediação de decisões com o usuário │
└───────────────────┬───────────────────┘
                    │ Contrato de Persistência / Busca
                    ▼
┌───────────────────────────────────────┐
│  Plugin: Reliquary (Runtime & Store)  │
│  - Save / Upsert granular + validação │
│  - Load por ID, tipo, status, grafo   │
│  - Search (FTS + filtros + semântica) │
│  - Ciclo de vida de conflitos/versões │
│  - Projeções: Markdown, Stats,        │
│    Chat Pack (output-chat)            │
└───────────────────────────────────────┘
```

### Operações que o `rgb-maker` delegaria ao Reliquary

1. **Save / Upsert Granular:**
   - `upsert_entity(workspace, EntityPackage)` (atualizar ou criar 1 entidade sem reescrever o universo inteiro).
   - `upsert_visual_observation(workspace, VisualObservation)` + `link_visual(obs_id, entity_id)`.
   - `open_conflict(workspace, ConflictReport)` e `resolve_conflict(conflict_id, resolution, resolution_note)` (movendo/marcando automaticamente como arquivado).
   - `import_batch(workspace, BatchInput)` (compatibilidade total com o formato atual do `rgb-maker`).
2. **Load Estruturado:**
   - `get_entity(id)` (com observações visuais, conflitos abertos/resolvidos e variantes já resolvidos).
   - `list_entities(filters: type, status, has_open_conflicts, has_variants)`.
   - `list_pending_decisions(workspace)` (substitui o cálculo em lote do `MakerReport`).
3. **Search (Busca):**
   - **Full-text + filtros estruturados:** buscar por termo em `explicit_facts`, `inferred_suggestions`, `unresolved_fields`, `variants`, `source_refs`, filtrando por `entity_type`, `status`, `layer` (`explicit` vs. `inferred`).
   - **Traversal / Grafo (desejável):** encontrar entidades relacionadas por `source_ref` compartilhado, `linked_entity`, ou menções cruzadas (ex.: tudo ligado à `faction-vetra-operations`).
   - **Busca semântica / vetorial (opcional):** útil quando o universo ultrapassar dezenas de milhares de tokens e não couber mais inteiro no chat.
4. **Projeções & Observabilidade:**
   - `stats(workspace)` — contagem de fontes brutas, imagens, entidades, taxa de compressão e conflitos.
   - `export_chat_pack(workspace, out_dir, budget_tokens?)` — gerar `output-chat/` (ou subconjunto filtrado por arco/facção sob demanda).
   - `render_markdown(workspace, out_dir)` — opcional, para manter snapshots legíveis por humanos/Git.

---

## 8. Matriz de Avaliação para o Plugin Reliquary

Use este checklist para avaliar se o Reliquary consegue absorver a persistência do `rgb-maker` sem perda de rigor canônico:

### Requisitos Obrigatórios (Must-Have)
- [ ] **Preservação das 3 camadas epistêmicas:** distingue nativamente (ou via schema estrito) `explicit_facts`, `inferred_suggestions` (com `confidence` e `rationale`) e `unresolved_fields` — nunca achatando tudo em "notas livres".
- [ ] **Rastreabilidade de fonte (`source_ref`):** cada fato explícito e cada claim de conflito mantém referência exata ao arquivo/seção de origem.
- [ ] **Suporte a variantes (`variants`) e conflitos (`ConflictReport`):** não sobrescreve silenciosamente reboots ou disputas; suporta estado `unresolved` vs. `resolved_by_user` / `resolved_by_authority_rule` com `resolution_note` preservada verbatim.
- [ ] **Separação de autoridade visual (`text-over-image`):** observações visuais ficam separadas de fatos textuais e suportam `linked_entity` opcional.
- [ ] **Isolamento de workspace/universo:** permite manter múltiplos mundos/campanhas (ex.: `aurora`, outro cenário) sem vazamento de entidades ou regras externas.
- [ ] **CRUD granular via CLI ou MCP/Tool:** o agente consegue atualizar 1 entidade ou resolver 1 conflito sem reenviar 100KB de JSON.
- [ ] **Exportação determinística:** consegue exportar `BatchInput` JSON (compatibilidade/backup) e/ou gerar pacotes compactos estilo `output-chat/` para uso em chats externos.

### Requisitos Desejáveis (Nice-to-Have / Evolução)
- [ ] **Busca híbrida (FTS + filtros estruturados + semântica):** recupera somente o subgrafo relevante para uma cena/arco sem estourar janela de contexto.
- [ ] **Histórico de alterações (changelog/audit log):** registra promoções de `inferred -> explicit` e decisões canônicas do usuário.
- [ ] **Sincronização amigável ao Git:** armazenamento legível em texto (ex.: SQLite + export JSON/YAML, ou 1 JSON/YAML por entidade com índice derivado descartável) para facilitar diff e backup.
- [ ] **Gestão de catálogo de mídia:** indexação nativa de `sources/images/` com metadados e vínculo 1:N com `VisualObservation`.

---

## 9. Caminho Recomendado de Migração (Se o Reliquary Passar na Avaliação)

1. **Fase 1 — Adapter de Importação/Exportação:** criar um adaptador no Reliquary que importe diretamente o `aurora-batch.json` existente (`42` entidades, `16` observações visuais, `10` conflitos resolvidos) e consiga regenerar o `output-chat/` equivalente.
2. **Fase 2 — Substituição do Runtime na Skill:** atualizar `skills/maker/SKILL.md` para apontar o passo 4 e 5 (`save`, `search`, `stats`, `export`) para os comandos/tools do Reliquary, mantendo as regras semânticas (`prompts/*.md`) intactas.
3. **Fase 3 — Busca Dinâmica em Sessão:** permitir que o `rgb-maker` consulte o Reliquary antes de extrair novos documentos (evitando duplicatas e detectando conflitos contra o cânone já salvo de forma incremental, em vez de carregar o `batch.json` inteiro).
