package pkg

type T1 struct { //@ used("T1", true)
	a int //@ used("a", true)
	b int //@ used("b", true)
}

// The elided literals are shorthand for &T1{1, 2}, which uses all fields.
var X = []*T1{{1, 2}} //@ used("X", true)
