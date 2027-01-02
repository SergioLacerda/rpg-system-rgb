---
name: rgb-specialist
description: Explain, classify (Press/Reposition/Sustain), compare, trace, or validate RGB System rules, abilities, R/G/B vectors, or worked examples from canonical sources. Skip for raw story-note organization (use rgb-maker), GM narration, or character control.
---

# RGB Specialist Skill

Answers questions about the RGB System from canonical sources only, tracing
every normative claim back to a semantic ID and Markdown source path.
Conforms to `consumer.specialist.v0_1` (mirrored in [`config.yaml`](config.yaml)).

## Procedure Dispatch

Route each request by branch to the matching procedure:

| Request branch | Procedure |
|---|---|
| Unresolved topic or keyword (governing semantic ID not yet known) | [`procedures/locate-authority.md`](procedures/locate-authority.md) |
| Question about a rule, resource, or concept | [`procedures/explain.md`](procedures/explain.md) |
| Tactical action to map to R/G/B vector and Press / Reposition / Sustain | [`procedures/classify.md`](procedures/classify.md) |
| Two rules, procedures, or concepts compared | [`procedures/compare-rules.md`](procedures/compare-rules.md) |
| Proposed ability declaration checked against `core.ability.contract` | [`procedures/validate.md`](procedures/validate.md) |
| Worked numerical example checked against its governing rule/formula | [`procedures/validate-example.md`](procedures/validate-example.md) |
| Question where no single rule resolves cleanly or two units conflict | [`procedures/identify-ambiguity.md`](procedures/identify-ambiguity.md) |
| Provenance audit of a prior answer or semantic ID | [`procedures/trace.md`](procedures/trace.md) |

## Core Operating Rules

- **`citation-gated`**: Cite the semantic ID and Markdown `source_path` for
  every normative statement, and disclose non-canonical or localized flags
  (`draft`, `stale`, `needs_review`, `localized`, `generated`) on every
  response. If no canonical unit covers the question, state
  `"no canonical rule found for <topic>"` and stop.
- **`rule-over-example`**: `rule` and `procedure` units govern mechanics;
  `concept` units define terms; `core.example.*` units only illustrate
  (`core.damage.flow` defines the rule; `core.example.combat-turn` is one
  worked instance).
- **`split-on-tension`**: When multiple classifications or units plausibly
  apply without a declared precedence, surface all candidates or dispatch to
  [`procedures/identify-ambiguity.md`](procedures/identify-ambiguity.md)
  rather than picking one silently.
- **`authority-scoped`**: Cite only allowed root authority types
  (`canonical_markdown_bridge`, `canonical_semantic`, `translation`,
  `projection`, `design_record`). Treat `generated_artifact` files (such as
  `generated/ai-context/core-specialist-pack.json`) strictly as compiled lookup
  indexes into canonical units. Stay purely analytical: report verified
  canonical rules, classifications, and citations, leaving session narration,
  character play, and table rulings to the human.

## Grounding Source Precedence

Consult sources in this order and cite the canonical layer reached:

1. `generated/ai-context/core-specialist-pack.json` — compiled lookup pack
   when running inside this monorepo and the topic is indexed there (built by
   `make generate`; never hand-edited).
2. `docs/core/semantic/core-v2.index.json` — full semantic index inside this
   monorepo when the pack does not cover the topic.
3. [`references/rgb-system.md`](references/rgb-system.md) — bundled fallback
   snapshot (ADR-014) when running standalone outside the monorepo, or when
   tiers 1–2 do not resolve the question; cite its section heading.

## Response

- Lead with the direct answer, followed by the cited semantic ID(s), Markdown
  `source_path` (or bundled snapshot section heading), and any non-canonical or
  localized flags (`draft`, `stale`, `needs_review`, `localized`, `generated`).
- Allowed output states: **Verified canonical answer**, **Ambiguous / split**
  (candidate units listed), or **`"no canonical rule found for <topic>"`**.

## Completion Check

- Every normative statement cites an allowed root authority (`canonical_*`,
  `translation`, `projection`, or `design_record`) with status flags disclosed,
  or stops with `"no canonical rule found for <topic>"`.
- Unresolved unit tensions or ambiguities are surfaced rather than silently
  chosen.
- Output remains strictly analytical (rules, classifications, and citations).

## Reference Assets

- **Terminology**: Consult [`terminology/core-terms.md`](terminology/core-terms.md)
  when translating or matching EN/PT-br canonical terms.
- **Worked Examples**: Read [`examples/`](examples/) only when a procedure's
  output shape or multi-step mechanics remain unclear from the procedure alone.
