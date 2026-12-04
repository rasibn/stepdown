# stepdown

A Go linter that keeps each file in the order a person reads it: **data
design first, then functions, both top-down.**

- **Data** (types, variables, constants) goes just above the first function
  that uses it, so you know its shape before you see it used. Within that
  data, each piece sits just below the data that uses it.
- **Functions** sit below the function that first calls them, so you read
  the big picture first and the helpers after.

## Install

Requires Go 1.26 or later.

As a tool of your module:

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

This file passes:

```go
package board

import "slices"

// Data top-down: Board uses Card, Card uses Status. The block sits just
// above NewBoard, the first function that uses Board.
type Board struct {
	Cards []Card
}

type Card struct {
	ID     int
	Title  string
	Status Status
}

type Status int

func NewBoard() *Board {
	return &Board{}
}

// Add is the first function to use Todo. A group counts as one declaration,
// used when any name in it is used.
const (
	Todo Status = iota
	Done
)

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
```

Also:

- **A method's receiver is a use**, so a type with no earlier use sits right
  above its first method.
- **Only the same file counts.** Files are read one at a time, so a
  declaration used only from other files (`main`, tests, an exported API) can
  go anywhere.
- **Mutual use is ignored.** Two declarations that use each other, such as
  `isEven` and `isOdd`, can't both be placed by the rule, so neither is
  reported.
- **Generated files are skipped**: files with a `// Code generated … DO NOT
  EDIT.` comment.

## Development

```sh
go test ./...   # runs testdata/ and every Go example in this README
go run . ./...  # stepdown follows its own rule
```

In README examples, a `// ✗ message` comment is a report the example must
produce; an example without one must produce none.
