# RGB System

![status](https://img.shields.io/badge/status-active-brightgreen)
![license](https://img.shields.io/badge/license-open-blue)
![rpg](https://img.shields.io/badge/system-RGB-orange)

A lightweight **tabletop role‑playing system** designed to keep rules simple while enabling **tactical combat**, **modular design**, and **adaptable worlds**.

## Languages

This project documentation is available in multiple languages.

- 🇬🇧 English (official) → [English Documentation](core/en/)
- 🇧🇷 Português → [Documentação em Português](core/PT-br/)

## Quick Navigation

- Quick Start → [Quick Start](core/en/introduction/quick_start.md)
- System Overview → [System Overview](core/en/introduction/system_overview.md)
- One page Rules → [One page Rules](core/en/introduction/rgb_one_page_rules.md)

- Core Rules → [Core Rules](core/en/core/)
- Combat System → [Combat System](core/en/combat/)
- Damage Model → [Damage Model](core/en/combat/damage_model.md)
- Combat Decision Model → [Combat Decision Model](core/en/combat/combat_decision_model.md)

- Equipment → [Equipment](core/en/equipment/)
- Weapons → [Weapons](core/en/weapons/)

- Examples & Reference → [Examples & Reference](core/en/reference/)
- Damage Model and Interaction Design Notes → [Damage Model and Interaction Design Notes](core/en/reference/rgb_damage_interaction_model.md)
- Gameplay Loop → [Gameplay Loop](core/en/reference/gameplay_loop.md)
- RGB System Architecture → [RGB System Architecture](core/en/reference/rgb_system_architecture_notes.md)
- RGB Interaction Model → [RGB Interaction Model](core/en/reference/rgb_damage_interaction_model.md)
- RGB System Engine → [RGB System Engine](core/en/reference/rgb_system_engine.md)

## Public Status

| Surface | Status | Notes |
| --- | --- | --- |
| RGB Core V2 | Implemented | Playable rules, examples, Go rule-engine tests, and semantic docs validation exist. |
| Semantic tooling | Implemented | `make validate` and `make generate` validate and produce indexed projections from `docs/core/semantic/**`. |
| Bundle output | Experimental | `make bundle` produces a minimal semantic bundle; ADR-007 records the current consumer-contract limits. |
| Library HTML | Implemented | The pinned Illusionist site kit builds the Docs tab from `docs/core`; `scripts/ci/compose-site.sh` adds RGB downloads. |
| PDF downloads | Implemented | `make docs-pdf` publishes latest and versioned PDFs with manifest, checksums, and editorial smoke checks. |
| Landing | Implemented | Hosted outside this repository: the Pages site is composed from a pinned external ILLUSIONISTA surface by `scripts/ci/compose-site.sh`. See [ADR-019](adr/adr-019-consume-illusionista-surface-and-retire-landing-consumer.md). |
| Encounter CLI | Experimental | `rgb encounter run` executes a scripted encounter from a JSON file; the file format is versioned `0.x` and may change. |
| Maker | Contract + Go runtime | Contract, schemas, templates, prompts, and examples exist alongside the Go validation, diffing, aggregation, and Markdown rendering runtime (`internal/components/maker/`, `rgb maker process`). |
| Specialist | Contract defined | Contract, procedures, terminology, examples, and benchmark scaffolding exist; runtime behavior is not implemented. |
| PDF/UA tagging | Deferred | Full accessibility tagging is outside the first editorial PDF quality gate. |

## Running An Encounter

```bash
go run ./cmd/rgb encounter run --file docs/examples/encounters/attack-defense-loop.json
```

The command runs the actions in file order and prints each resolution, the
final state of every character and the objective outcome. It exits 0 whenever
the encounter runs, including a failed objective or actions that could not be
resolved (reported as `unresolved`). Usage, read and validation errors go to
stderr with exit code 1.

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `--file` | yes | | Encounter JSON file |
| `--format` | no | `text` | `text` for reading, `json` for scripts |

The input file has `"schema": "rgb-encounter/0.1"`, a `characters` list and an
`encounter`; see the
[versioned example](examples/encounters/attack-defense-loop.json). Unknown
fields are rejected.

| Object | Required fields | Optional fields |
| --- | --- | --- |
| Character | `id`, `name`, `vectors` (`R`, `G`, `B`) | `armor` (default 0) |
| Encounter | `id`, `name`, `actions` | `objective` |
| Action | `actor`, `target`, `primary_vector`, `procedure`, `intent`, `consequence` | `secondary_vector`, `defense_procedure`, `target_state_change`, `round` (default 1), `damage` |
| Damage | `source` (`melee`, `firearm`, `explosive`, `ability`) | `weapon_value`, `penetration` (default 0) |
| Objective | `deadline_rounds`, `target`, `required_state`, `failure_reason` | |

`procedure` is what the actor does and `defense_procedure` is what the target
opposes with (`evade` against an `attack` when omitted). An `attack` requires
`primary_vector` to be `R`. Health and shield are derived from the vectors,
without the starting point budget.

With `--format json` the output is a single document with
`"schema": "rgb-encounter-result/0.1"`, `encounter_id`, `steps`, `characters`
(sorted by ID, states sorted by name) and `objective`. A step has `status`
`resolved` with a `resolution`, or `unresolved` with an `error`. `objective` is
omitted when none is declared, and `failure_reason` only appears on failure.

## Compatibility Matrix

| Surface | Runtime | Supported version | Source |
| --- | --- | --- | --- |
| Go CLI, components, tests, and release tooling | Go | 1.27.5+ | `go.mod` |

## Core Concept

The **RGB System** is based on three fundamental vectors.

```text
Vector  Name     Function
------  -------- -------------------------------------------------------
R       Red      attacks, power, strength tests, hit chance, damage dealt
G       Green    agility, mobility, dodge, reaction speed
B       Blue     magical shields, special protection, energy manipulation,
                 intellect, wisdom, resistance
```

These vectors define how characters interact with the world and combat.

---

## Design Principles

The RGB system was designed with four guiding principles:

- **Structural simplicity**
- **Tactical depth**
- **Modularity**
- **Scalability**

The goal is to allow game masters and players to adapt the system to different genres without rewriting core mechanics.

---

## Supported Campaign Types

Because the RGB System separates **core mechanics** from **setting rules**, it can easily support multiple genres:

- Modern campaigns
- Fantasy settings
- Science fiction worlds
- Super‑powered universes

The same rule structure can be reused across different campaign types with minimal adjustments.

## Philosophy

RGB intentionally avoids excessive rule complexity.  
Instead it focuses on:

- clear numeric relationships
- tactical positioning
- flexible character design
- modular mechanics

This allows the system to work both for **story‑driven campaigns** and **tactical combat playstyles**.

## Project Structure

```text
rpg-system-rgb/
cmd/
   rgb/              unified CLI: status, validate, generate, bundle, release, docs, maker, encounter (ADR-006)
   rgb-tooling/      deprecated compatibility path for validate/generate/bundle

internal/
   app/              thin orchestration layer (only import path for cmd/*)
   components/
      core/          RGB rule engine: characters, actions, combat, states
      tooling/       semantic-docs validators + projection generator
      maker/         campaign/content structuring: router, validators, differ, aggregator, renderer (ADR-015)
      specialist/    planned rule consultation and validation boundary
      bundles/       experimental semantic bundle output (ADR-007)

docs/
   core/
      en/            canonical bilingual rule source (bridge)
         combat/
         core/
         equipment/
         reference/
         weapons/

      PT-br/         localized projection
         combat/
         core/
         equipment/
         reference/
         weapons/

      semantic/      stable IDs, l10n manifest, projection manifest, contracts

   adr/               architecture decision records
   architecture/       C4 diagrams (context, containers, components)
   engineering/         review workflow and guardrail documentation

skills/
   maker/            RGB Maker skill contract; deterministic Go runtime in internal/components/maker/
   specialist/       RGB Specialist skill contract; runtime not implemented

build/                disposable output, ignored by git
   site/             generated Illusionist site and Docs tab

generated/            tracked derived artifacts, never edited by hand
   downloads/        release baseline: PDFs, manifests, checksums, skill packages
   ai-context/       AI context packs
   bundles/          consolidated projection bundle
   library/          core-v2-rules.json semantic projection (make generate)
   pdf/              core-v2-rules.manifest.json PDF export manifest (make generate)
   search/           search index

tests/                repo-wide guardrails (architecture, semantic docs, features)

Makefile
go.mod
.golangci.yml
LICENSE
README.md
```

The **English documentation under `docs/core/en` is the official reference
version** of the system.

Translations aim to remain synchronized with the English documentation.

## Development

Common commands (see `Makefile` for the full list):

### Tests

```bash
make test        # run the full test suite
make test-arch   # run the Clean Architecture boundary guardrail tests
make cover       # run tests with a coverage report
```

### Documentation guardrails

```bash
make validate    # validate docs/core/semantic/** (l10n, index, contracts, projections)
make generate    # regenerate the semantic projection JSON artifacts
```

### HTML site and PDF

The Illusionist kit builds the site and Docs tab from `docs/core`. RGB publishes
the PDF downloads. CI composes both with `scripts/ci/compose-site.sh`.

```bash
make docs-build  # build the Illusionist site into an empty build/site directory
make docs-pdf    # publish latest and versioned PDF downloads through Go
make pdf-author  # manually author a reviewed PDF candidate with ADR-016 tooling
```

`make docs-pdf` writes latest aliases and versioned PDFs under
`generated/downloads/`. It also refreshes the release manifest
and checksums used by `make pdf-editorial-check`.

The PDFs are not tracked in git. `make pdf-fetch` downloads them from the GitHub
Release `pdf-core-<version>` and verifies them against `SHA256SUMS`; it needs an
authenticated `gh` when the files are missing. Publish the release before pushing
new checksums (ADR-023). Skill packages are built into `build/downloads/` by
`make skill-package`.

`make pdf-author` is a manual release-authoring step, not part of the default
Go, web, or CI gates. It renders a reviewed candidate through
`tools/pdfbuild/` and ADR-016's external authoring exception; publish the
reviewed result through `make docs-pdf PDF_SRC_EN=... PDF_SRC_PT_BR=...`.

`make pdf-publish` remains available for publishing a reviewed external PDF
source when needed, but the normal release path is automated.

### Full gate

```bash
make check-fast       # Go, architecture, semantic, coverage, public artifacts, generated drift, hygiene
make check            # check-fast + workflow and shell lint
make release-check    # check + PDF build and editorial artifact gate
```

## Contributing

Contributions are welcome.

Examples of useful contributions:

- rule clarifications
- additional combat examples
- translation improvements
- optional modular systems (magic, technology, powers)

Please read [CONTRIBUTING.md](../CONTRIBUTING.md) before opening an issue or pull
request.

## License

See [LICENSE](../LICENSE) — the project is MIT licensed.
