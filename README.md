# stepdown

A Go linter for the **stepdown rule**: code should read from top to bottom.
In each file, a declaration must come below a declaration that uses it, so
you meet a name where it is used first and find its details further down.

Written bottom-up, helpers first:

```go
package board

import "fmt"

// ✗ bullet is declared above format, which uses it; move bullet below it
var bullet = "- "

// ✗ Card is declared above format, which uses it; move Card below it
type Card struct {
	Title string
}

// ✗ format is declared above Print, which uses it; move format below it
func format(c Card) string {
	return bullet + c.Title
}

type Board struct {
	Cards []Card
}

func (b *Board) Print() {
	for _, c := range b.Cards {
		fmt.Println(format(c))
	}
}
```

Top-down, the way stepdown wants it:

```go
package board

import "fmt"

type Board struct {
	Cards []Card
}

func (b *Board) Print() {
	for _, c := range b.Cards {
		fmt.Println(format(c))
	}
}

func format(c Card) string {
	return bullet + c.Title
}

type Card struct {
	Title string
}

var bullet = "- "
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
variables. This file passes:

```go
package board

import "slices"

// Nothing in this file uses NewBoard, so it can go anywhere.
func NewBoard() *Board {
	return &Board{}
}

// A receiver is not a use, so a type goes above its methods.
type Board struct {
	Cards []Card
}

// Add uses Card and Todo, so they go below it.
func (b *Board) Add(title string) {
	b.Cards = append(b.Cards, Card{ID: len(b.Cards), Title: title, Status: Todo})
}

// Move calls indexOf, so indexOf goes below it.
func (b *Board) Move(id int, to Status) {
	b.Cards[b.indexOf(id)].Status = to
}

func (b *Board) indexOf(id int) int {
	return slices.IndexFunc(b.Cards, func(c Card) bool { return c.ID == id })
}

type Card struct {
	ID     int
	Title  string
	Status Status
}

type Status int

// A group counts as one declaration, used when any name in it is used.
const (
	Todo Status = iota
	Done
)
```

Also:

- **Only the same file counts.** Files are read one at a time, so a
  declaration used only from other files (`main`, tests, an exported API) can
  go anywhere.
- **Mutual use is ignored.** Two declarations that use each other, such as
  `isEven` and `isOdd`, can't both be below the other, so neither is reported.
- **Generics work.** Using `List[int]` or calling `l.Push` on it counts as a
  use of `List[T]` and its `Push` method.
- **Generated files are skipped**: files with a `// Code generated … DO NOT
  EDIT.` comment.

## Development

```sh
go test ./...   # runs testdata/ and every Go example in this README
go run . ./...  # stepdown follows its own rule
```

In README examples, a `// ✗ message` comment is a report the example must
produce; an example without one must produce none.
