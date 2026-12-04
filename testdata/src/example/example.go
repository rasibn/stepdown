package example

// A function above its only caller.
func helper() int { return 1 } // want `helper is declared above Use, which uses it; move helper below it`

func Use() int { return helper() + below() }

// A function below its caller: fine.
func below() int { return 2 }

// Functions that call each other: ignored.
func ping(n int) int {
	if n == 0 {
		return 0
	}
	return pong(n - 1)
}

func pong(n int) int { return ping(n) }

// Data top-down, just above the first function that uses it: fine.
type Board struct{ Cards []Card }

type Card struct{ Title string }

func (b *Board) Count() int { return len(b.Cards) }

// Data above the data that uses it.
type Item struct{ Name string } // want `Item should be declared just below Order, its first use`

type Order struct{ Items []Item }

// Data below the data that uses it, but past a function.
type Shelf struct{ Books []Book }

func (s *Shelf) Size() int { return len(s.Books) }

type Book struct{ Title string } // want `Book should be declared just below Shelf, its first use`

// A type below its first use.
func Describe(t Ticket) string { return t.Title }

type Ticket struct{ Title string } // want `Ticket should be declared just above Describe, its first use`

// A type too far above its first use.
type Label struct{ Text string } // want `Label should be declared just above Show, its first use`

func unrelated() {}

func Show(l Label) string { return l.Text }

// Types that use each other: ignored.
type Node struct{ Children []*Tree }

func spacer() {}

type Tree struct{ Root *Node }

// A constant below its first use.
type Counter struct{ n int }

func (c *Counter) Inc() { c.n += step }

const step = 1 // want `step should be declared just above Inc, its first use`

// A method above the method that calls it.
func (c *Counter) reset() { c.n = 0 } // want `reset is declared above Reset, which uses it; move reset below it`

func (c *Counter) Reset() { c.reset() }

// A variable just above its first use: fine.
var greeting = "hi"

func Greet() string { return greeting }

// A variable too far above its first use.
var farewell = "bye" // want `farewell should be declared just above Leave, its first use`

func spacer2() {}

func Leave() string { return farewell }

// A generic function above its caller.
func double[T int | float64](v T) T { return v * 2 } // want `double is declared above Twice, which uses it; move double below it`

func Twice() int { return double(2) }

// A method of a generic type above its caller, called on an instance.
type List[T any] struct{ items []T }

func (l *List[T]) push(v T) { l.items = append(l.items, v) } // want `push is declared above Fill, which uses it; move push below it`

func Fill() *List[int] {
	l := &List[int]{}
	l.push(1)
	return l
}

// Generated files are skipped: see generated.go.
