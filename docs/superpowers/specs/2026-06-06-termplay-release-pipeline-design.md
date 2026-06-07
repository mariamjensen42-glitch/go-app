# termplay Release Pipeline — Design

**Date:** 2026-06-06
**Status:** Approved — pending implementation
**Owner:** termplay maintainers
**Related artifacts:** `.goreleaser.yaml` (already present in `origin/main`)

## 1. Purpose

Allow users to install `termplay` without downloading source code, by publishing
pre-built binaries and SHA256SUMS to GitHub Releases on every SemVer tag.
A separate CI workflow guarantees that every push to `main` and every pull
request passes `vet`/`test`/`build` on Linux, macOS, and Windows before a tag
can be cut.

## 2. Goals & Non-Goals

**Goals**
- One `git tag vX.Y.Z && git push origin vX.Y.Z` produces a GitHub Release with
  cross-platform artifacts within ~5 minutes.
- PRs and pushes to `main` are gated by an automated test/vet/build check.
- Existing `.goreleaser.yaml` remains the single source of truth for build
  targets; the new workflows only orchestrate it.
- Permissions follow least-privilege; no long-lived secrets required (uses
  the auto-issued `GITHUB_TOKEN`).

**Non-Goals**
- Homebrew tap, scoop, AUR, `curl | sh` installer — explicitly out of scope
  for this iteration (YAGNI).
- Container images (Docker/OCI) — out of scope.
- cosign / sigstore signing — reserved by declaring `id-token: write` but not
  implemented yet.
- Pre-release tags (`v0.1.0-rc1`) are accepted by the tag regex but not
  marked as pre-release in the GitHub Release; this can be added later.

## 3. Architecture

Two independent workflows live under `.github/workflows/`:

```
.github/workflows/
├── ci.yml       # PR + push to main → quality gate
└── release.yml  # push v* tag → GoReleaser publish
```

```
                 ┌─────────────┐
   PR / push ──▶ │   ci.yml    │  go vet / go test -race / go build
   to main       └─────────────┘
                 ┌─────────────┐
   push tag v*──▶│ release.yml │
   (or dispatch) │   validate  │── regex ^v\d+\.\d+\.\d+$ ──▶ fail-fast
                 └──────┬──────┘
                        ▼
                 ┌─────────────┐
                 │    build    │── goreleaser release --clean
                 └──────┬──────┘
                        ▼
                 GitHub Release (assets: tar.gz, zip, SHA256SUMS)
```

The two workflows do not reference each other. PRs can never trigger a
release, and tag pushes never re-run the full CI matrix (the tag-triggered
build implicitly proves the commit builds).

## 4. Components

### 4.1 `ci.yml`

| Field             | Value                                                |
|-------------------|------------------------------------------------------|
| Triggers          | `pull_request` (any target), `push: branches: [main]` |
| Concurrency       | `group: ci-${{ github.workflow }}-${{ github.ref }}`, `cancel-in-progress: true` |
| Runner matrix     | `ubuntu-latest`, `macos-latest`, `windows-latest` (3 parallel jobs) |
| Go version        | `actions/setup-go@v5`, `go-version: '1.25'`, `cache: true` |
| Steps (per job)   | checkout → setup-go → `go vet ./...` → `go test -race -coverprofile=cover.out ./...` → `go build -trimpath -o termplay-ci ./cmd/termplay` |
| Timeout           | `timeout-minutes: 10`                                |
| Permissions       | `contents: read`                                     |
| Artifacts         | None (coverage file is discarded for now)            |

### 4.2 `release.yml`

| Field             | Value                                                |
|-------------------|------------------------------------------------------|
| Triggers          | `push: tags: ['v*.*.*']`, `workflow_dispatch` (with `tag` input, regex-validated) |
| Concurrency       | `group: release-${{ github.event.release.id || github.ref }}`, `cancel-in-progress: false` (do not cancel an in-flight release) |
| Runner            | `ubuntu-latest` only (GoReleaser cross-compiles)     |
| Go version        | `actions/setup-go@v5`, `go-version: '1.25'`, `cache: true` |
| Permissions       | `contents: write`, `id-token: write` (top-level)     |
| Job `validate`    | Asserts `github.ref_name` (or `inputs.tag`) matches `^v\d+\.\d+\.\d+$`; non-match → `exit 1` |
| Job `build`       | `needs: validate`; `actions/checkout@v4` with `fetch-depth: 0`; `goreleaser/goreleaser-action@v6` (`version: '~> v2'`, `args: release --clean`, `env.GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}`) |
| Timeout           | `timeout-minutes: 20`                                |
| Outputs           | GitHub Release tagged with the pushed tag, containing `termplay_<ver>_<os>_<arch>.tar.gz` (or `.zip` on Windows), `checksums.txt` (SHA256), README, LICENSE, `configs/*` |

### 4.3 `.goreleaser.yaml` (existing, unchanged)

- Builds linux/darwin/windows on amd64 and arm64; explicitly ignores
  `windows/arm64`.
- Archives: `tar.gz` everywhere, additional `zip` for Windows; archive name
  `{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}`.
- SHA256SUMS, snapshot naming, and changelog filters already configured.
- `flags: -ldflags=-s -w -X main.version={{.Version}}` — `version` is the
  resolved tag (e.g. `0.1.0`), injected at link time so `./termplay --version`
  reports the release tag.

## 5. Data Flow

1. Maintainer: `git tag v0.1.0 && git push origin v0.1.0`
2. GitHub fires `release.yml` with `github.ref_name = v0.1.0`.
3. `validate` job runs regex; on success, `build` job starts.
4. `goreleaser-action` runs `go mod tidy`, `go fmt ./...` (per the
   `.goreleaser.yaml` `before:` hooks), then builds all target binaries on
   the Linux runner.
5. GoReleaser creates/updates the GitHub Release, uploads archives +
   `checksums.txt`, and publishes a changelog.
6. Users install via either:
   - `go install github.com/example/termplay/cmd/termplay@v0.1.0`
   - Manual download from the Release page, extract, run `./termplay`.

## 6. Error Handling

| Failure                          | Behaviour                                                      |
|----------------------------------|----------------------------------------------------------------|
| Invalid tag format               | `validate` job fails with `exit 1`; no Release created         |
| `go vet` / `go test` failure     | CI workflow fails; merge button blocked on PRs                |
| GoReleaser build error           | `build` job fails; partial assets are NOT auto-deleted (intentional) |
| Network/auth error with GH API   | Workflow fails; maintainer deletes the partial Release via UI and re-pushes the tag |
| Concurrent tag push              | `concurrency.cancel-in-progress: false` prevents two releases from racing |

Rollback procedure: `git tag -d vX.Y.Z && git push origin :refs/tags/vX.Y.Z`,
delete the Release in the UI, fix the offending commit, re-tag.

## 7. Testing & Validation

Before merging this design, the implementation plan must include:

- A **dry-run validation**: push a throwaway tag like `v0.0.0-test` to a
  fork, confirm the Release is created and contains the expected assets,
  then delete both.
- A **CI dry-run**: open a PR adding only the workflow files; confirm all
  three matrix jobs go green.
- A **local GoReleaser sanity check**: `goreleaser release --snapshot --clean`
  on a developer machine to verify the YAML still parses after any future
  edits.

## 8. Security

- `permissions:` block at the top of each workflow declares the minimum set.
  No third-party actions are added beyond `actions/checkout@v4`,
  `actions/setup-go@v5`, and `goreleaser/goreleaser-action@v6` — all pinned
  to major versions and supplied by reputable publishers.
- No long-lived secrets required; `GITHUB_TOKEN` is auto-issued and scoped
  per workflow run.
- `id-token: write` is declared only in `release.yml` for future cosign
  integration; it is unused today and can be removed if the signing plan is
  dropped.

## 9. Migration / Rollout

1. Land the two workflow files on `main` via a normal PR — they will not
   trigger a release (no tag yet).
2. Cut the first real release with `git tag v0.1.0 && git push origin v0.1.0`.
3. Smoke-test the install paths above on Linux amd64.
4. Update `README.md` install section to point at the new Release URL (out of
   scope for this spec; tracked separately).

## 10. Open Questions

None — all decisions were resolved during brainstorming (install method:
direct Release; trigger: `v*` tag; CI scope: PR + push to main).
