# stepdown

A Go linter for the **stepdown rule**: code should read from top to bottom.
In each file:

- a **function** goes below its first use, so you meet it where it is called
  and find its details further down;
- a **type, variable or constant** goes just above its first use, so you see
  it right before the code that needs it.

Helpers first, data last:

```go
package board

import "fmt"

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

// ✗ Card should be declared just above format, its first use
type Card struct {
	Title string
}

// ✗ bullet should be declared just above format, its first use
var bullet = "- "
```

The way stepdown wants it:

```go
package board

import "fmt"

type Card struct {
	Title string
}

type Board struct {
	Cards []Card
}

func (b *Board) Print() {
	for _, c := range b.Cards {
		fmt.Println(format(c))
	}
}

var bullet = "- "

func format(c Card) string {
	return bullet + c.Title
}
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

This file passes:

```go
package board

import "slices"

// Types, variables and constants may have each other in between, so they
// build up in a chain: Status is used first by Card, Card by Board, and
// Board by NewBoard.
type Status int

type Card struct {
	ID     int
	Title  string
	Status Status
}

type Board struct {
	Cards []Card
}

func NewBoard() *Board {
	return &Board{}
}

// Add is the first use of Todo. A group counts as one declaration, used
// when any name in it is used.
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
