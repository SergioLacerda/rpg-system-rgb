# Design: RGB PDF Print-Book Migration — Stage 0, ADR-022 & `book.nav.yml`

**Data:** 2026-12-05
**Escopo:** Exclusivamente o repositório `rpg-system-rgb` (preparação e baseline **R0** enquanto o kit `illusionist` com output `print` aguarda publicação no `ILLUSIONIST-WEB`).
**ADR associada:** `docs/adr/adr-022-illusionist-print-book-weasyprint-only-rendering.md` (a ser registrada como parte desta entrega).

---

## 1. Intenção e Porquê

Hoje a compilação do PDF em `tools/pdfbuild/` duplica o compilador do site (`illusionist`) usando MkDocs + Material + um scraper Python de 580 linhas (`combine-html.py`). Isso gerou seis defeitos concretos nos PDFs `v2.0` publicados:

1. 189 (en) e 196 (pt-br) links entre páginas viram URIs `file:///home/...` mortos.
2. As cinco subpáginas de `weapons/` caem em "Appendices" em vez de "Weapons".
3. A edição `pt-br` imprime rótulos de moldura em inglês (*Contents*, *Title*, *Version*, *Portuguese (Brazil)*).
4. As fichas de referência existem apenas hardcoded em `emit_reference_sheets` no Python, fora de `docs/core`.
5. Seções de engenharia ("Architecture Decisions") existem nos READMEs públicos e dependem de um script de strip.
6. O harness `CheckPDFRegression` falha em qualquer rebuild porque `pdfRegressionStampedLine` não normaliza carimbos de hash/data dentro de linhas mistas (`V2.0 - ENGLISH  6456FDB` e `v2.0 (2026-08-29)`).

O objetivo desta entrega é **travar o alvo de paridade (R0)** ainda no motor conhecido, endurecer o harness e preparar o contrato de navegação (`docs/core/book.nav.yml`) e a `ADR-022`, de modo que o Stage 1 (troca de motor para `illusionist build --output print`) seja puramente mecânico assim que a release do kit for publicada.

---

## 2. Objetivos, Não-Objetivos e Anti-Objetivos

### Objetivos (nesta entrega)
- Registrar `docs/adr/adr-022-illusionist-print-book-weasyprint-only-rendering.md` e referenciá-la em `docs/adr/README.md`.
- Corrigir `pdf_regression.go` (`0.1`–`0.2`):
  - Normalizar carimbos inline (hashes hex de 7–40 chars próximos a marcador de versão e datas ISO entre parênteses).
  - Adicionar modo de relatório completo (`--full-report`) listando todas as linhas divergentes.
  - Adicionar opção `--all-pages` para comparação raster de todas as páginas (e expor via CLI/Make).
- Implementar o gate de alvos de link (`0.3`):
  - Validar via `pdfinfo -url` que todo link aponta para `#...` (interno) ou `https://`, falhando em `file://` e alvos relativos.
  - **Proteção de CI:** manter esse gate ativo em `CheckPDFRegression` (e atrás de opção explícita em `CheckReleaseArtifacts` até que os PDFs em `generated/downloads/` sejam republicados), evitando quebrar o CI atual contra os `v2.0` já publicados.
- Corrigir a montagem Stage 0 no motor atual (`0.4`–`0.9`):
  - `0.4`: reescrever `href="<path>.html[#id]"` para âncoras internas `#page-...[-id]` em `combine-html.py`.
  - `0.5`: transformar `Weapons` em grupo completo no `mkdocs.pdf.yml` (`weapons/README.md` como *Overview* + `categories/*` + `mechanics/*`), eliminando o capítulo *Appendices* (8 -> 7 capítulos).
  - `0.6`: localizar cabeçalho de sumário, rótulos de ficha técnica e nome do idioma em `pt-br` usando exatamente o vocabulário do contrato `illusionist.print/v1` (*Sumário*, *Capítulo*, *Nesta seção*, *Índice remissivo*, *Ficha técnica*, *Título/Versão/Idioma/Autores/Licença/Fonte/Gerador*, *Português (Brasil)*).
  - `0.7`: migrar as fichas de referência para `docs/core/{en,PT-br}/reference/reference_sheets.md` (tabelas GFM + lista ordenada), registrá-las em `docs/core/semantic/l10n-manifest.v0.1.json`, posicioná-las como **página dentro do capítulo Reference / Referência**, e remover `emit_reference_sheets` de `combine-html.py`.
  - `0.8`: remover `{: .table-caption}` de `docs/core/{en,PT-br}/weapons/mechanics/weapon_ranges.md`, mantendo a frase como parágrafo normal.
  - `0.9`: remover seções `## Architecture Decisions` / `## Decisões de Arquitetura` dos READMEs públicos em `docs/core/`.
- Criar `docs/core/book.nav.yml` (`1.1`) no schema explícito do Illusionist, reproduzindo exatamente a ordem e os rótulos do R0 em `en` e `pt-br` (7 capítulos, cada grupo com `id` estável para epígrafes e `README.md` como folha *Overview / Visão Geral*).
- Gerar e validar o baseline **R0** (`0.10`) localmente (se WeasyPrint/venv estiver disponível; caso contrário, documentar o comando exato de geração e validação).

### Não-Objetivos (aguardam release do `ILLUSIONIST-WEB`)
- Alterar o pin/digest do kit em `scripts/ci/build-illusionist-site.sh`.
- Reescrever `tools/pdfbuild/build-pdf.sh` para chamar `illusionist build --output print`.
- Renomear seletores de `docs/styles/rgb-pdf.css` para `illusionist.print/v1`.
- Deletar `mkdocs.pdf.yml`, `combine-html.py`, `cover.html`, `strip-public-engineering-markdown.py` (Stage 2).
- Republicar os PDFs em `generated/downloads/` (só ocorre após validação de paridade R0 vs. candidato).
- Criar o `Containerfile` e incluir `print.json` na proveniência (`write-release-supply-chain.sh`) — planejado para o Stage 1, onde já está acordado incluir `print.json` junto ao digest do kit.

### Anti-Objetivos
- Quebrar `make check-go`, `make check-generated-drift`, `make check-hygiene` ou `make public-artifact-check` no CI atual.
- Introduzir referências a diretórios internos/não-públicos em `docs/`.
- Alterar a ordem do site publicado antes da troca coordenada do Stage 1/3.

---

## 3. Abordagens Consideradas

| Abordagem | Trade-offs | Decisão |
|---|---|---|
| **1. Stage 0 completo + `ADR-022` + `book.nav.yml` (sem republicar `v2.0` agora)** | Mantém CI 100% verde nos `v2.0` atuais, fecha todo o escopo independente do kit em um ciclo auditável e deixa o swap do Stage 1 pronto para quando a release do `ILLUSIONIST-WEB` sair. | **Escolhida** |
| **2. Stage 0 já republicando `v2.0` em `generated/downloads/`** | Permitiria ligar o gate `file://` em `CheckReleaseArtifacts` imediatamente, mas gera dois churns de binários PDF no histórico antes mesmo do swap de motor. | Descartada |
| **3. Stage 0 + Stage 1 em paralelo (CSS/scripts reescritos antes do kit)** | Não testável ponta-a-ponta sem o binário `illusionist` publicado; risco de quebrar o pipeline atual de `pdf-author` antes de gerar R0. | Descartada |

---

## 4. Decisões Fechadas pelo Dono

1. **Recorte:** Opção 1 (Stage 0 + `ADR-022` + `docs/core/book.nav.yml`, contando com a versão pronta do Illusionist para o Stage 1).
2. **Posição de `reference_sheets.md`:** Página dentro do capítulo **Reference / Referência** (7 capítulos no total; sem capítulo isolado).
3. **Proveniência no Stage 1 (proposta aceita):** `print.json` será registrado na proveniência ao lado do digest do kit no Stage 1.

---

## 5. Pontos Técnicos Deixados ao Implementador

- Manter cobertura de testes ≥ 90% em `internal/components/tooling`, `internal/app` e `cmd/rgb` para todas as novas flags/funções (`--all-pages`, `--full-report`, verificação de alvos de link `file://`, normalização inline de carimbos).
- Atualizar os testes unitários do combiner (`tools/pdfbuild/test-combine-html` e `testdata/`) para refletir a reescrita de links internos, rótulos `pt-br` e remoção de `emit_reference_sheets`.
- Garantir que `docs/core/book.nav.yml` não seja capturado como documento Markdown pela validação semântica (`make validate`) nem quebre `l10n-manifest.v0.1.json`.
- Manter funções Go dentro dos limites de arquitetura do projeto (4–20 linhas, `golangci-lint` limpo com 0 issues, `make check-go` verde).
