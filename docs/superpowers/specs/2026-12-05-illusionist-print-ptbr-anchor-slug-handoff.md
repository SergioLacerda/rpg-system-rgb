# Handoff Spec (`ILLUSIONIST-WEB`): ASCII Heading Anchor Slugs for `print` Output

**Data:** 2026-12-05
**Origem:** Auditoria visual (`/impeccable`) dos PDFs gerados no `rpg-system-rgb` com `illusionist-rgb-site-v1.1.0` + `WeasyPrint 62.3`.
**Escopo:** Repositório **`ILLUSIONIST-WEB`** (output `print` / geração de `id` de headings).

---

## 1. Problema Observado (P0 em `pt-br`)

Na edição `pt-br` do livro PDF (`rgb-system-core-v2-v2.0-pt-br.pdf`), **todos os títulos e termos com acento** no **Sumário** (`nav.book-toc`) e no **Índice Remissivo** (`section#book-index`) ficam **sem número de página**:

- Exemplos no Sumário: `Introdução`, `Referência`, `4. Estrutura Básica de Turno`, `5. Decisões de Combate`, `6. Resolução de Dano`, `Escolhas Táticas`, `Resolução de Ataque`, `Criação de Personagem`, `Progressão`.
- Exemplos no Índice Remissivo: `Absorção por Escudo`, `Nível`, `Redução por Armadura`.

Na edição `en` (sem diacríticos nos headings), 100% dos números de página resolvem corretamente.

---

## 2. Causa Raiz

Ao renderizar `print/pt-br/book.html`, o WeasyPrint emite dezenas de avisos:

```text
ERROR: Content discarded: target points to undefined anchor ('string', '#page-index-introdu%c3%a7%c3%a3o')
ERROR: Content discarded: target points to undefined anchor ('string', '#page-glossary-absor%c3%a7%c3%a3o-por-escudo')
ERROR: Content discarded: target points to undefined anchor ('string', '#page-glossary-n%c3%advel')
ERROR: Content discarded: target points to undefined anchor ('string', '#page-glossary-redu%c3%a7%c3%a3o-por-armadura')
```

O `illusionist` emite `id` com UTF-8 acentuado cru (`id="page-glossary-absorção-por-escudo"`), enquanto o WeasyPrint normaliza o `href` via percent-encoding (`#page-glossary-absor%c3%a7%c3%a3o-por-escudo`) ao resolver `target-counter(attr(href), page)`. Como os dois identificadores não casam byte-a-byte, o WeasyPrint descarta o `target-counter` e deixa o número de página em branco.

---

## 3. Correção Proposta no `ILLUSIONIST-WEB`

1. **Normalizar diacríticos para ASCII nos slugs de heading** (NFD + remoção de combining marks `unicode.Mn` -> lowercase `[a-z0-9-]`) ao gerar `id`s de headings e ao reescrever links `#fragment` (no pipeline `print`, ou de forma consistente entre `library` e `print`):
   - `Introdução` -> `introducao`
   - `Absorção por Escudo` -> `absorcao-por-escudo`
   - `Nível` -> `nivel`
   - `Redução por Armadura` -> `reducao-por-armadura`
2. **Opcional (melhoria bônus no `print`):** omitir `<a class="ilx-anchor">#</a>` no HTML do output `print` (em mídia impressa o link de âncora visual `#` não tem função; hoje o cliente esconde via `.ilx-anchor { display: none !important; }` no CSS).
3. **Teste golden no `ILLUSIONIST-WEB`:** adicionar um teste unitário/golden de `print` com headings acentuados (`pt-br`) garantindo que todo `href="#..."` em `nav.book-toc` e `section#book-index` é puro ASCII (`^[a-z0-9-]+$`) e casa exatamente com um `id="..."` existente em `book.html`.
4. **Release:** publicar nova release do kit (ex.: `rgb-site-v1.1.1`).

---

## 4. Follow-up no `rpg-system-rgb` após a release do kit

1. Atualizar `tools/illusionist-kit.env` com a nova tag e SHA-256.
2. Regenerar `en` e `pt-br` via `tools/pdfbuild/build-pdf.sh` + `make docs-pdf` (confirmando **0 avisos** `undefined anchor` do WeasyPrint).
3. Ativar em `internal/components/tooling/pdf_editorial.go` a verificação que falha caso qualquer entrada do Índice Remissivo ou Sumário apareça sem número de página.
