# Changelog

Notable changes to this repository, newest first. Each PR adds a Changie
fragment under `.changes/unreleased/`; merging to `main` releases them.

## v0.2.7 - 2026-12-28

### Fixed

* Dependency updates: fix(go): update module github.com/jackc/pgx/v5 to v5.14.1 (#36)

## v0.2.6 - 2026-12-25

### Fixed

* Dependency updates: feat(go): update module github.com/jackc/pgx/v5 to v5.14.0 (#21)

## v0.2.5 - 2026-12-21

### Fixed

* Dependency updates: chore(container): update image golang to 8a75a68 (#34)

## v0.2.4 - 2026-12-14

### Fixed

* Dependency updates: chore(container): update image golang to 116c17d (#27)

## v0.2.3 - 2026-12-09

### Fixed

* Dependency updates: chore(container): update image golang to cf2fc05 (#20)

## v0.2.2 - 2026-11-09

### Fixed

* Dependency updates: feat(container): update image golang to v1.27 (#15)

## v0.2.1 - 2026-11-03

### Fixed

* Dependency updates: feat(go): update module github.com/jackc/pgx/v5 to v5.12.0 (#11)

## v0.2.0 - 2026-11-03

### Changed

* CI and the repo setup now come from iT3E/app-template v0.1.0: the workflows are thin callers of its reusable workflows, and Copier manages the shared files (.copier-answers.yml). Same checks and image tags as before; Renovate gets template updates as their own PRs.

## v0.1.0 - 2026-11-03

### Changed

* Repo setup follows the tnwks-ops app-repo standard: lint and test in CI, Renovate, pre-commit hooks, Changie releases (vX.Y.Z tags build :X.Y.Z), labels, secret and privacy scanning. Base images pinned by digest. No behaviour change (gofmt only re-spaced main.go).
