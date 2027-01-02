---
name: rgb-maker
description: Organize story notes and images into entity packages and visual observations, resolve source conflicts or reboots, measure workspace stats, or export a chat-loading pack. Use only for story-universe material; skip canonical RGB rules, play, or GM narration.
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
     (validates schemas, archives resolved conflicts, and deletes any `.md` in
     `entities/`, `visual-observations/`, or `conflicts/` not in `<batch.json>`).
   - **Standalone fallback (outside `rpg-system-rgb`):** author and validate
     `maker-report.md`, `entities/*.md`, `visual-observations/*.md`, and
     `conflicts/*.md` directly from [`schemas/`](schemas/) and [`templates/`](templates/).
5. **Measure or export on demand**:
   - `go run ./cmd/rgb maker stats --dir <workspace-dir>` — raw vs. filtered line
     counts and cataloged image breakdown.
   - `go run ./cmd/rgb maker export --dir <workspace-dir> --out <chat-dir> [--locale en|pt-br] [--exclude-future]`
     — condenses the workspace into `00_BOOT_PROMPT.md`, `01_CORE_AND_RULES.md`,
     `02_CAST_AND_FACTIONS.md`, and `03_TECH_AND_LOCATIONS.md`.

Consult a schema or template below only when constructing `<batch.json>` or
fixing a `maker process` error:

| Kind | Schema | Template |
|---|---|---|
| Entity Package | [`schemas/entity-package.schema.yaml`](schemas/entity-package.schema.yaml) | [`templates/entity-package.md`](templates/entity-package.md) |
| Maker Report | [`schemas/maker-report.schema.yaml`](schemas/maker-report.schema.yaml) | [`templates/maker-report.md`](templates/maker-report.md) |
| Visual Observation | [`schemas/visual-observation.schema.yaml`](schemas/visual-observation.schema.yaml) | [`templates/visual-observation.md`](templates/visual-observation.md) |
| Conflict Report | [`schemas/conflict-report.schema.yaml`](schemas/conflict-report.schema.yaml) | [`templates/conflict-report.md`](templates/conflict-report.md) |

## Core Rules (Single Source of Truth)

- **`layer-separated`**: Classify properties into `explicit_facts`,
  `inferred_suggestions`, or `unresolved_fields`, keeping **canonical truth**,
  **in-fiction/public knowledge**, and **observed representation** distinct.
  Leave `canonical_dependencies` as `[]` unless the user explicitly asks for them.
- **`text-over-image`**: Text governs facts; images govern appearance only. Link
  an image to an entity only when confirmed by text or the user; otherwise leave
  `linked_entity` empty with `status: needs_review`.
- **`conflict-on-dispute`**: Open a `conflict-report` (`resolution: unresolved`)
  under `packages/conflicts/` for any single-field dispute not settled by
  `text-over-image`; archive resolved reports under `packages/conflicts/resolved/`.
- **`variant-preserved`**: For reboots or divergent timelines, keep shared core
  facts once in `explicit_facts` and preserve each version in `variants` with
  `status: needs_review`.
- **`prompt-user-decisions`**: End every extraction or image-mapping run with a
  numbered `pending_decisions` prompt covering all `needs_review` entities,
  unlinked visual observations, open conflicts, and multi-variant entities.
- **`non-canonical-status`**: Tag every output with `draft`, `needs_review`, or
  `stale`, and preserve user decisions verbatim.

## Completion Check

- `maker process` exits 0 with zero validation errors and zero unarchived
  resolved conflicts (only `resolution: unresolved` stays in `packages/conflicts/`).
- Deliver the generated package paths (`maker-report.md`, `entities/`,
  `visual-observations/`, `conflicts/`) and the numbered `pending_decisions`
  prompt for all remaining ambiguities.

## Worked Example

Read [`examples/harbor-quartermaster.md`](examples/harbor-quartermaster.md)
only when constructing `<batch.json>` for the first time or checking end-to-end
packaging across text, image, and conflict artifacts.
