# termglow

**Turn noisy shell commands into a live terminal dashboard.**

Wrap a build, test run, or download in a live terminal panel. Follow the latest ten lines, spot warnings, and see how long the command took. If it fails, the full log comes back automatically.

```text
╭────────────────────────────────────────────────╮
│ ✓ complete  ·  exit 0  ·  sh                   │
│ 1.913s  ·  lines 8  ·  errors 0  ·  warnings 1 │
│ Output lines by step                           │
│ ####              2  Step 1/2 prepare          │
│ ##############    6  Step 2/2 build            │
╰────────────────────────────────────────────────╯
```

## Install

With Go 1.23 or later, run

```sh
go install github.com/blazze-dev/termglow/cmd/termglow@main
```

Add your Go bin directory to PATH. To build from a clone instead, run `make build`, which writes the executable to `bin/`. You can also run `make install` or `make test`.

## Usage

```sh
termglow [--style=NAME] [--raw-on-error=false] [--raw] -- command [args...]

termglow -- npm install
termglow --style=minimal -- pytest -v
termglow --raw-on-error=false -- go test ./...
termglow --raw -- git ls-files | sort
```

Everything after `--` goes directly to the executable. For shell syntax, invoke a shell explicitly. Try this short demo in a POSIX shell.

```sh
termglow -- sh -c '
  echo "Step 1/2 prepare"
  echo "✓ inputs ready"
  sleep 1
  echo "Step 2/2 build"
  for n in 0 25 50 75 100; do
    printf "Building %s%%\r" "$n"
    sleep 1
  done
  echo "PASS"
'
```

On Windows, use `termglow -- cmd.exe /c dir` for a Command Prompt built-in.

### What you see

- A spinner runs until the child exits. Progress appears for percentages, fractions such as `3/10 files`, and bars such as `[###   ]`.
- The panel counts output records, including carriage-return updates. Error and warning counts measure matching lines. A line with several errors counts once.
- The summary shows elapsed time, exit code, and totals. Two or more headings like `Step 1/3`, `Phase 2`, or `[3/3]` add a chart of lines per step for up to six recent steps.
- The child exit code determines success. A normal nonzero exit replays combined stdout and stderr to stderr. Use `--raw-on-error=false` to skip capture and replay. The default is `--raw-on-error=true`.

The live panel uses the alternate screen. Redirected stdout gets a summary only. Use **`--raw`** for pipelines, CI logs, and interactive programs. It connects all three streams directly and skips the summary.

Replay uses a temporary file removed on normal return. Allow disk space for the full log. Only the first 64 KiB of each record is parsed for display. Child programs may buffer output when connected to pipes. Progress and keyword detection are heuristic.

### Themes

`minimal` is the available theme. The following examples describe planned styles. The CLI rejects unimplemented names before launching the command.

| Planned style | Example | Direction |
| --- | --- | --- |
| Retro | `termglow --style=retro -- npm run build` | Amber and green scanlines |
| Matrix | `termglow --style=matrix -- pytest` | Falling green characters |
| Neon | `termglow --style=neon -- go test ./...` | Cyan and magenta on dark |

## Development

Run `go fmt ./...`, `go vet ./...`, and `go test ./...` before submitting changes.

- `cmd/termglow` handles flags, replay, and process exit.
- `internal/runner` streams child output and handles CR, LF, and CRLF.
- `internal/parser` turns each record into progress and status signals.
- `internal/ui` contains the Bubble Tea model and Lip Gloss styles. Add themes in `theme.go` and register their names in `Lookup`.

## Releases

Push a tag like `v0.1.0` to run tests and publish GoReleaser archives and checksums for Linux, macOS, and Windows on amd64 and arm64.

For Homebrew, create a tap, update and uncomment the cask block in `.goreleaser.yml`, and pass a tap write token as `HOMEBREW_TAP_TOKEN` to the release action.

## License

[MIT](LICENSE)
