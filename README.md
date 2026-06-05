# semver-scout

`semver-scout` is a small Go CLI that reads commit subjects and suggests the
next semantic-version bump for an open-source project.

It is meant for maintainers who want a quick release-prep signal before writing
release notes. Feed it a git range, a text file, or stdin; it classifies commits
into release buckets and recommends `major`, `minor`, `patch`, or `none`.

## Why

Release prep often starts with the same question:

> Did this change set require a major, minor, or patch release?

Humans should still make the final call, but a deterministic first pass helps
surface breaking changes, features, fixes, docs-only work, and maintenance-only
changes.

## Install

```bash
go install github.com/Dafenxz0/semver-scout/cmd/semver-scout@latest
```

From source:

```bash
go build ./cmd/semver-scout
```

## Usage

Analyze commits since the latest tag:

```bash
semver-scout --range "$(git describe --tags --abbrev=0)..HEAD"
```

Analyze a specific range:

```bash
semver-scout --range v1.2.0..HEAD
```

Analyze commit subjects from stdin:

```bash
git log --pretty=%s v1.2.0..HEAD | semver-scout
```

Print JSON:

```bash
semver-scout --range v1.2.0..HEAD --json
```

## Classification

The current rules are intentionally simple:

- `feat:` recommends a minor bump.
- `fix:` recommends a patch bump.
- `BREAKING CHANGE`, `!:` or `type!:` recommends a major bump.
- `docs:`, `test:`, `ci:`, `build:`, `chore:`, and `refactor:` are grouped as
  non-release or maintenance work unless they also declare a breaking change.

## Example

```text
Recommendation: minor

Features
- feat: add JSON output

Fixes
- fix: handle empty commit ranges

Maintenance
- docs: update release example
```

## Roadmap

- Conventional Commit footer parsing
- changelog Markdown generation
- config file for custom commit types
- GitHub release draft output
- CI-friendly exit codes for release policy checks

## License

MIT
