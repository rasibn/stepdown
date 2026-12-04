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

// A type above the type that uses it.
type Card struct{ Title string } // want `Card is declared above Board, which uses it; move Card below it`

type Board struct{ Cards []Card }

// A type above its methods: fine, the receiver is not a use.
type Counter struct{ n int }

func (c *Counter) Inc() { c.n += step }

// A constant below its user: fine.
const step = 1

// A method above the method that calls it.
func (c *Counter) reset() { c.n = 0 } // want `reset is declared above Reset, which uses it; move reset below it`

func (c *Counter) Reset() { c.reset() }

// A generic function above its caller.
func double[T int | float64](v T) T { return v * 2 } // want `double is declared above Twice, which uses it; move double below it`

func Twice() int { return double(2) }

// A method of a generic type above its caller, called on an instance.
type List[T any] struct{ items []T } // want `List is declared above Fill, which uses it; move List below it`

func (l *List[T]) push(v T) { l.items = append(l.items, v) } // want `push is declared above Fill, which uses it; move push below it`

func Fill() *List[int] {
	l := &List[int]{}
	l.push(1)
	return l
}

// Generated files are skipped: see generated.go.
