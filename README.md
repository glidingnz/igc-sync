# igc-sync

Keeps a local folder in sync with an event's IGC flight files on [gliding.net.nz](https://gliding.net.nz), so SeeYou live scoring can watch it. Runs on Windows, macOS and Linux. No login needed.

![igc-sync picking an event and downloading its IGC files](docs/demo.gif)

## Usage

Download the binary for your platform from the [latest release](../../releases/latest), then run it from the folder SeeYou watches:

```sh
cd /path/to/seeyou/watch/folder
igc-sync
```

Pick an event with the arrow keys and press Enter; the list shows the last 5 events and the next 10, starting on the one closest to today. Files land in `./{event-slug}/{filename}.igc`. Leave it running: it checks again every 60 seconds (Enter checks now), and `q` quits. If a newer igc-sync has been released, the sync screen shows a link to download it.

Each check compares every remote file's SHA-256 with the local copy, downloads new and changed files (e.g. a corrected re-upload), and discards any download whose hash doesn't match.

## Development

Requires Go 1.26+ (see `go.mod`).

```sh
go test ./...                              # unit tests
go test -tags live ./internal/live/        # real anonymous GETs against gliding.net.nz (CI runs these too)
git config core.hooksPath .githooks        # block direct pushes to main
go run .
```

Set `IGC_SYNC_NOW=YYYY-MM-DD` to pretend it's another day when choosing which events to list. Cross-compile with `GOOS`/`GOARCH`, e.g. `GOOS=windows GOARCH=amd64 go build .`

Requests go to `GET /api/v1/events/{id}/igc-files` with `User-Agent: igc-sync/<version>` so a WAF can allow it. Relates to [glidingnz/58gliding.net.nz#231](https://github.com/glidingnz/58gliding.net.nz/issues/231).

The demo GIF is recorded with [VHS](https://github.com/charmbracelet/vhs); see [docs/demo.tape](docs/demo.tape) to regenerate it.

## Releasing

Versions follow [SemVer](https://semver.org/). The public API is everything an organiser's setup relies on: how it's run, where files land and what they're called, and the supported platforms.

| Bump | When |
|---|---|
| Major | An existing setup breaks: a different output folder or filenames, a dropped platform, a new required step |
| Minor | New capability; existing setups unaffected |
| Patch | Bug fixes, and Go dependency bumps worth shipping (e.g. a security fix) |
| None | Tests, CI, docs and GitHub Actions bumps; the binary doesn't change |

Weekly Dependabot bumps accumulate on `main` until there's a reason to ship. Release well before a competition, not during one: organisers download the binary once and leave it running.

With CI green on `main`, push a version tag:

```sh
git fetch origin
git tag vX.Y.Z origin/main
git push origin vX.Y.Z
```

The [Release workflow](.github/workflows/release.yml) then tests, builds all four platform binaries with the tag embedded, and publishes the release with them attached, within a few minutes.

Don't publish a release from GitHub's Releases page or with `gh release create`: releases are immutable, so the binaries can't be added afterwards.

If the workflow fails before publishing, re-run it. If the code needs a fix, merge it to `main` and tag the next patch version.
