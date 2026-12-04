# stepdown

A Go linter for the **stepdown rule**: code should read from top to bottom.
In each file, a declaration must come below a declaration that uses it, so
you meet a name where it is used first and find its details further down.

```go
// ✗ helper is declared above Use, which uses it; move helper below it
func helper() int { return 1 }

func Use() int { return helper() }
```

```go
// ✓
func Use() int { return helper() }

func helper() int { return 1 }
```

## Install

As a tool of your module (Go 1.24+):

```sh
go get -tool github.com/rasibn/stepdown@latest
go tool stepdown ./...
```

Or on your `PATH`:

```sh
go install github.com/rasibn/stepdown@latest
stepdown ./...
```

It exits with a non-zero status when it reports something, so it fits in CI
or a pre-commit hook.

## Rules

Every top-level declaration counts: functions, methods, types, constants and
variables. A parenthesised group (`const ( … )`) counts as one declaration.

- **Same file only.** Files are read one at a time, so only uses within the
  file count. Something nothing in its file uses (`main`, tests, an exported
  API) can go anywhere.
- **Types above their methods.** A method's receiver is not a use, so
  `type Board struct{…}` still goes above `func (b *Board) Add(…)`.
- **Mutual use is ignored.** Two declarations that use each other can't both
  be below the other.
- **Generated files are skipped.**

## Development

```sh
go test ./...   # expected reports are the `// want` comments in testdata/
go run . ./...  # stepdown follows its own rule
```
