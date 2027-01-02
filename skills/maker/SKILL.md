---
name: rgb-maker
description: Organize story notes and images into entity packages and visual observations, resolve source conflicts or reboots, measure workspace stats, or export a chat-loading pack. Skip for canonical RGB rule lookups, character play, or GM narration.
---

# Maker Skill

Structures raw story notes, lore, and images into organized, source-grounded
artifacts (`npc`, `location`, `item`, `faction`, and `other`: pivotal events,
projects, phenomena, or unclassified named systems) strictly within the target
story's own universe.

Conforms to `consumer.maker.v0_1` (`docs/core/semantic/consumer-contracts.v0.1.json`, mirrored in [`config.yaml`](config.yaml)).

## Workflow

1. **Organize raw inputs** by type before extraction:
   - `sources/text/` — notes, lore docs, recaps, transcripts
   - `sources/images/` — portraits, concept art, sketches, maps (preserve subfolders)
2. **Extract entities and map visuals** from all text and image inputs → follow
   [`prompts/extract-entities.md`](prompts/extract-entities.md).
3. **Resolve or surface single-field disputes** across sources → follow
   [`prompts/detect-conflicts.md`](prompts/detect-conflicts.md).
4. **Validate and render packages** under `packages/` (`maker-report.md`,
   `entities/`, `visual-observations/`, `conflicts/`, `conflicts/resolved/`):
   - `go run ./cmd/rgb maker process --batch <batch.json> --out-dir <packages-dir>`
     (validates schemas, archives resolved conflicts, and prunes stale `.md` files).
   - **Standalone fallback (outside `rpg-system-rgb`):** when `./cmd/rgb` is unavailable,
     author and validate `maker-report.md`, `entities/*.md`, `visual-observations/*.md`,
     and `conflicts/*.md` directly from [`schemas/`](schemas/) and [`templates/`](templates/).
5. **Measure or export on demand**:
   - `go run ./cmd/rgb maker stats --dir <workspace-dir>` — raw vs. filtered line
     counts and cataloged image breakdown.
   - `go run ./cmd/rgb maker export --dir <workspace-dir> --out <chat-dir>` —
     condenses the workspace into four token-efficient Markdown files
     (`00_BOOT_PROMPT.md`, `01_CORE_AND_RULES.md`, `02_CAST_AND_FACTIONS.md`,
     `03_TECH_AND_LOCATIONS.md`) for chat loading.

Consult a schema or template below only when constructing `<batch.json>` or
fixing a `maker process` validation error:

| Kind | Schema | Template |
|---|---|---|
| Entity Package | [`schemas/entity-package.schema.yaml`](schemas/entity-package.schema.yaml) | [`templates/entity-package.md`](templates/entity-package.md) |
| Maker Report | [`schemas/maker-report.schema.yaml`](schemas/maker-report.schema.yaml) | [`templates/maker-report.md`](templates/maker-report.md) |
| Visual Observation | [`schemas/visual-observation.schema.yaml`](schemas/visual-observation.schema.yaml) | [`templates/visual-observation.md`](templates/visual-observation.md) |
| Conflict Report | [`schemas/conflict-report.schema.yaml`](schemas/conflict-report.schema.yaml) | [`templates/conflict-report.md`](templates/conflict-report.md) |

## Core Rules (Single Source of Truth)

- **`layer-separated`**: Classify every candidate property into `explicit_facts`,
  `inferred_suggestions`, or `unresolved_fields` from the story's own sources,
  keeping **canonical truth**, **in-fiction/public knowledge**, and
  **observed representation** distinct. Populate `canonical_dependencies` only
  on explicit user request; otherwise leave `[]`.
- **`text-over-image`**: Text governs facts (names, stats, relationships, canon
  status); images govern appearance only. Link an image to a named entity only
  when confirmed by a text source or the user; otherwise leave `linked_entity`
  empty with `status: needs_review`.
- **`conflict-on-dispute`**: Open a `conflict-report` (`resolution: unresolved`)
  under `packages/conflicts/` and keep the field in `unresolved_fields` for any
  single-field dispute not settled by `text-over-image`. Archive resolved
  reports (`resolved_by_user` or `resolved_by_authority_rule`) under
  `packages/conflicts/resolved/`.
- **`variant-preserved`**: For reboots, remakes, or divergent timeline drafts,
  keep shared core facts once in `explicit_facts` and preserve each version in
  `variants` with `status: needs_review`.
- **`prompt-user-decisions`**: End every extraction or image-mapping run with a
  numbered decision prompt covering all `needs_review` entities, unlinked
  visual observations, unresolved conflicts, and multi-variant entities.
- **`non-canonical-status`**: Tag every output with `draft`, `stale`,
  `needs_review`, or `generated`, and preserve user decisions verbatim.

## Response

- Deliver the generated package paths (`maker-report.md`, `entities/`,
  `visual-observations/`, `conflicts/`), `maker process` validation result, and
  the numbered `pending_decisions` prompt.
- Allowed output states: **`draft`** / **`needs_review`** (valid provisional
  artifacts), **`unresolved`** (open disputes in `packages/conflicts/`), or
  **`stale`** (superseded outputs awaiting refresh).

## Completion Check

- `maker process` succeeds with zero validation errors and zero stale `.md` files.
- Every resolved conflict is archived in `packages/conflicts/resolved/`, leaving
  only `unresolved` reports in `packages/conflicts/`.
- Every remaining ambiguity is surfaced in `pending_decisions` and presented to
  the user.

## Worked Example

Read [`examples/harbor-quartermaster.md`](examples/harbor-quartermaster.md)
only when constructing `<batch.json>` for the first time or checking end-to-end
packaging across text notes, an image sketch, and a text-vs-text conflict report.
