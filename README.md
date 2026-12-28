# RGB System

**Published site:** <https://sergiolacerda.github.io/rpg-system-rgb/>

[![CI](https://github.com/SergioLacerda/rpg-system-rgb/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/SergioLacerda/rpg-system-rgb/actions/workflows/ci.yml)
[![CodeQL](https://github.com/SergioLacerda/rpg-system-rgb/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/SergioLacerda/rpg-system-rgb/actions/workflows/codeql.yml)
[![Pages Deploy](https://img.shields.io/github/actions/workflow/status/SergioLacerda/rpg-system-rgb/ci.yml?branch=main&label=pages%20deploy)](https://sergiolacerda.github.io/rpg-system-rgb/)
[![License](https://img.shields.io/github/license/SergioLacerda/rpg-system-rgb)](LICENSE)
[![Release](https://img.shields.io/github/v/tag/SergioLacerda/rpg-system-rgb?label=release)](https://github.com/SergioLacerda/rpg-system-rgb/tags)
[![Last Commit](https://img.shields.io/github/last-commit/SergioLacerda/rpg-system-rgb/main)](https://github.com/SergioLacerda/rpg-system-rgb/commits/main)
[![Commit Activity](https://img.shields.io/github/commit-activity/m/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb/pulse)
[![Issues](https://img.shields.io/github/issues/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb/issues)
[![Pull Requests](https://img.shields.io/github/issues-pr/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb/pulls)
[![Stars](https://img.shields.io/github/stars/SergioLacerda/rpg-system-rgb?style=flat)](https://github.com/SergioLacerda/rpg-system-rgb/stargazers)
[![Forks](https://img.shields.io/github/forks/SergioLacerda/rpg-system-rgb?style=flat)](https://github.com/SergioLacerda/rpg-system-rgb/network/members)
[![Repo Size](https://img.shields.io/github/repo-size/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb)
[![Code Size](https://img.shields.io/github/languages/code-size/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb)
[![Top Language](https://img.shields.io/github/languages/top/SergioLacerda/rpg-system-rgb)](https://github.com/SergioLacerda/rpg-system-rgb)
[![Go](https://img.shields.io/github/go-mod/go-version/SergioLacerda/rpg-system-rgb)](go.mod)
![RPG](https://img.shields.io/badge/RPG-RGB%20Core%20V2-orange)
![Docs](https://img.shields.io/badge/docs-EN%20%7C%20PT--br-blue)
![Illusionist Kit](https://img.shields.io/badge/illusionist--kit-rgb--site--v1.2.0-6f42c1)
![Skills](https://img.shields.io/badge/skills-maker%20%7C%20specialist-informational)

RGB System is a lightweight tabletop role-playing system focused on simple
rules, tactical combat, modular design, and adaptable worlds.

## Links

| Resource | Link |
| --- | --- |
| Published site | <https://sergiolacerda.github.io/rpg-system-rgb/> |
| Library | <https://sergiolacerda.github.io/rpg-system-rgb/en/library/> |
| Portuguese Library | <https://sergiolacerda.github.io/rpg-system-rgb/library/> |
| Detailed README | [docs/README-details.md](docs/README-details.md) |
| English rules | [docs/core/en/](docs/core/en/) |
| Portuguese rules | [docs/core/PT-br/](docs/core/PT-br/) |
| License | [LICENSE](LICENSE) |

## Status

| Surface | Status |
| --- | --- |
| RGB Core V2 | Implemented |
| Semantic tooling | Implemented |
| Bundle output | Experimental |
| Library HTML | Implemented |
| PDF downloads | Implemented |
| Landing | Implemented |
| Maker | Contract + Go runtime |
| Specialist | Contract defined |
| PDF/UA tagging | Deferred |

## Development

**Prerequisites:** Go 1.27.5 or newer.

```bash
git clone https://github.com/SergioLacerda/rpg-system-rgb.git
cd rpg-system-rgb
make install        # installs pinned local validation tools (actionlint, shellcheck)
```

Then run the gate locally before opening a PR:

```bash
make check-fast
make check
make release-check
```

See [docs/README-details.md](docs/README-details.md) for project structure,
documentation links, compatibility details, publication commands, contributing
notes, and licensing details.
