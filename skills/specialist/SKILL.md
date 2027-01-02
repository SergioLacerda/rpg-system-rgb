---
name: rgb-specialist
description: Explain, classify (Press/Reposition/Sustain), compare, trace, or validate RGB System rules, abilities, R/G/B vectors, or worked examples from canonical sources. Use only for canonical RGB rules; skip story-note organization (rgb-maker), narration, or play.
---

# RGB Specialist Skill

Answers RGB System questions from canonical sources only, tracing every
normative claim to a semantic ID and Markdown `source_path`. Conforms to
`consumer.specialist.v0_1` (mirrored in [`config.yaml`](config.yaml)).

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

- **`citation-gated`**: Cite the semantic ID and Markdown `source_path` (or
  snapshot section heading) for every normative claim, and disclose any
  `draft`, `stale`, `needs_review`, `localized`, or `generated` flags.
- **`rule-over-example`**: `rule` and `procedure` units govern mechanics;
  `concept` units define terms; `core.example.*` units only illustrate.
- **`split-on-tension`**: When multiple units or classifications plausibly
  apply without declared precedence, surface all candidates or dispatch to
  [`procedures/identify-ambiguity.md`](procedures/identify-ambiguity.md).
- **`authority-scoped`**: Cite only allowed root authorities
  (`canonical_markdown_bridge`, `canonical_semantic`, `translation`,
  `projection`) and keep output strictly analytical (rules, classifications,
  and citations).

## Grounding Source Precedence

Consult sources in this order and cite the canonical layer reached:

1. `generated/ai-context/core-specialist-pack.json` — compiled lookup index
   into canonical units inside this monorepo (built by `make generate`).
2. `docs/core/semantic/core-v2.index.json` — full semantic index inside this
   monorepo when the pack does not cover the topic.
3. [`references/rgb-system.md`](references/rgb-system.md) — bundled fallback
   snapshot when running standalone or when tiers 1–2 do not resolve the topic.

## Completion Check

- Lead with the direct answer in one of three states: **Verified canonical
  answer**, **Ambiguous / split** (candidates listed), or
  **`"no canonical rule found for <topic>"`**.
- Every normative claim carries an allowed root authority citation with status
  flags disclosed, and unresolved tensions are surfaced rather than chosen.

## Reference Assets

- **Terminology**: Consult [`terminology/core-terms.md`](terminology/core-terms.md)
  when translating or matching EN/PT-br canonical terms.
- **Worked Examples**: Read [`examples/`](examples/) only when a procedure's
  output shape or multi-step mechanics remain unclear from the procedure alone.
