# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Mestres (GMs) e jogadores de RPG de mesa consultando regras rapidamente durante uma sessão — seja na mesa física (livro A4 impresso) ou em tablet/computador (PDF e Library web).

## Product Purpose

Fornecer um sistema de RPG de mesa leve, modular e tático baseado em três vetores (**R · Pressão**, **G · Relação**, **B · Preservação**), publicado a partir de uma única fonte canônica em Markdown (`docs/core/`) para a web (Library), livro editorial em PDF (`en` e `pt-br`) e skills de apoio para agentes de IA (`rgb-specialist` e `rgb-maker`).

Sucesso significa que qualquer pessoa na mesa encontra, compreende e aplica uma regra sob pressão em segundos, sem contradições entre idiomas ou formatos.

## Positioning

Toda resolução mecânica do jogo passa pelos três vetores R/G/B em vez de subsistemas paralelos, com documentação **AI-first** onde `docs/core/` é a única fonte de verdade que compila deterministicamente a Library web (via kit pinado do Illusionist), o livro A4 em PDF e os pacotes das skills.

## Operating Context

- **Na mesa:** consulta rápida mid-session em livro A4 impresso frente-e-verso (abertura de capítulos em página ímpar/recto, sumário, folhas de referência e índice remissivo) ou PDF em tablet/desktop.
- **Na web:** leitura e busca na Library bilíngue (`pt-br` e `en`) publicada em GitHub Pages (`https://sergiolacerda.github.io/rpg-system-rgb/`).
- **Em agentes de IA:** consumo estruturado via skills `rgb-specialist` (consulta canônica de regras) e `rgb-maker` (estruturação de campanhas/histórias).
- **Pipeline de publicação:** Go 1.27.5 (zero dependências externas no módulo Go), kit pinado do Illusionist (`tools/illusionist-kit.env`) para site e `print` (`book.html`), e WeasyPrint 70.0 (13 pacotes com hash / `Containerfile` pinado) para renderização A4.

## Capabilities and Constraints

- **Paridade bilíngue estrita (`pt-br` e `en`):** todo documento canônico em `docs/core/en/` possui espelho validado em `docs/core/PT-br/` via `docs/core/semantic/l10n-manifest.v0.1.json`.
- **Fonte única de verdade (`docs/core/`):** regras não podem existir apenas em scripts ou templates; a ordem do livro e da Library é governada por `docs/core/book.nav.yml`.
- **Livro A4 frente-e-verso:** capítulos abrem em páginas ímpares (recto), links internos do livro não podem conter URIs `file://` nem alvos relativos quebrados, e o índice remissivo e sumário devem resolver todas as páginas corretamente.
- **Licença e abertura:** projeto de código aberto sob licença MIT (`LICENSE`), com governança de ADRs em `docs/adr/`.

## Brand Commitments

- Nome oficial: **RGB System** (núcleo **RGB Core V2**).
- Os três vetores nomeados de forma consistente em ambos os idiomas: **R** (*Pressure* / *Pressão*), **G** (*Relation* / *Relação*) e **B** (*Preservation* / *Preservação*).
- Documentação pública livre de referências internas de engenharia/ADRs.

## Evidence on Hand

- Regras canônicas bilíngues (`36` documentos pareados): `docs/core/en/`, `docs/core/PT-br/`, `docs/core/book.nav.yml`.
- PDFs editoriais publicados: assets da GitHub Release `pdf-core-v2.0`, baixados para `generated/downloads/` por `make pdf-fetch` e verificados pelo manifesto e `SHA256SUMS` versionados; commit, kit e renderizador constam na ficha técnica de cada PDF.
- Skills empacotadas (`v1.1.0`): `skills/specialist/`, `skills/maker/`; os `.zip` são gerados em `build/downloads/` por `make skill-package`.
- Ausências explícitas (não fabricar): não há depoimentos de usuários, métricas de adoção, precificação comercial ou casos de estudo externos publicados.

## Product Principles

1. **Legibilidade sob pressão na mesa:** toda decisão de estrutura, hierarquia e paginação existe para acelerar consulta durante o jogo.
2. **Uma fonte, múltiplas superfícies:** conteúdo vive exclusivamente em `docs/core/` e flui sem divergência para Library web, PDF A4 e skills.
3. **Paridade bilíngue real:** `pt-br` e `en` são cidadãos de primeira classe — rótulos de moldura, sumário, ficha técnica e índice devem estar 100% localizados.
4. **Fidelidade à impressão frente-e-verso:** o PDF é um livro editorial A4 real (recto, cabeçalhos correntes, números de página verificados), não um print de página web.

## Accessibility & Inclusion

- **PDF/UA-1** com tags semânticas (`Tagged: yes`) obrigatórias na validação de release.
- Alto contraste em papel claro e hierarquia tipográfica clara para leitura rápida em condições reais de mesa (incluindo impressão física).
