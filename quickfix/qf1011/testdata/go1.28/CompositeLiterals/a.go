package pkg

type T struct{ x, y int }

func fn() {
	// The types of these literals are inferred from the declarations, which
	// makes the declared types necessary.
	var _ T = {1, 2}
	var a T = {1, 2}
	var b *T = {1, 2}
	var c []int = {1, 2}
	var d map[string]*T = {"a": {1, 2}}

	var f T = T{1, 2}         //@ diag(`omit type T`)
	var g []*T = []*T{{1, 2}} //@ diag(`omit type []*T`)

	_, _, _, _, _, _ = a, b, c, d, f, g
}
