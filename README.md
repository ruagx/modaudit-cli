# modaudit-cli

A small Go CLI that checks a `go.mod` file for `replace` directives and `require` lines without a version. It is meant for quick local audits before a dependency review.

## Quick start

```sh
go install github.com/ruagx/modaudit-cli@latest
modaudit . --strict
```

You can also run it from a checkout:

```sh
go run . ./testdata
```

## Flags

| Flag | Default | What it does |
| --- | --- | --- |
| `--strict` | `false` | Also fail when a `replace` directive is present. |
| `--suggest` | `false` | Ask the module proxy for the latest version of modules missing one. |
| `--proxy` | `https://proxy.golang.org` | Base URL for the module proxy. |
| `--timeout` | `5s` | Timeout for each proxy request. |
| `--json` | `false` | Print issues as JSON instead of text. |

The positional argument is a directory containing `go.mod`. It defaults to `.`.

## Example

Given a file like this:

```go
module example.com/app

require (
    example.com/lib
    example.com/other v1.2.3
)

replace example.com/other => ../other
```

Running `modaudit . --strict` prints:

```text
go.mod:4: missing_version: require line has no version
go.mod:8: replace_directive: replace directive overrides module resolution
```

With `--suggest`, a missing version line can also show the latest version reported by the proxy.

## Exit codes

- `0`: no blocking issues found
- `1`: missing versions, or any issue when `--strict` is set
- `2`: the file could not be read, flags were invalid, or output failed

## Tests

```sh
go test ./...
```

The tests use temporary `go.mod` files and do not call the network.

## License

MIT. See `LICENSE`.
