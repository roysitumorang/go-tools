//go:build go1.28

package ir_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"honnef.co/go/tools/go/ir"
	"honnef.co/go/tools/go/ir/irutil"
)

// TestInferredCompositeLit tests that composite literals whose types are
// inferred from the assignment context (new in Go 1.28) have the right types in
// all contexts. In particular, literals of inferred type *T must be lowered to
// &T{...}.
func TestInferredCompositeLit(t *testing.T) {
	const src = `package p

type T struct{ x, y int }

type S struct {
	V T
	P *T
}

func val(T)
func ptr(*T)
func variadic(...*T)
func ptrSlice(*[]int)
func ptrMap(*map[string]int)
func ptrArray(*[3]int)
func generic[P *T](P)       {}

func retVal() T            { return {1, 2} }
func retPtr() *T           { return {1, 2} }
func retTwo() (T, *T)      { return {1, 2}, {} }
func retGeneric[P *T]() P  { return {5, 6} }

var global *T = {1, 2}
var _ *T = {1, 2}

func f(ch chan *T, m map[*T]*T, s []*T) {
	val({1, 2})
	ptr({1, 2})
	ptr({})
	ptr({x: 1})
	variadic({1, 2}, {})
	ptrSlice({1, 2, 3})
	ptrMap({"a": 1})
	ptrArray({1, 2, 3})
	generic[*T]({1, 2})
	retGeneric[*T]()

	var p *T = {1, 2}
	p = {p.y, p.x}
	_ = p
	ch <- {1, 2}
	m[{1, 2}] = {3, 4}
	s[0] = {1, 2}
	s = append(s, {1, 2})
	_ = S{V: {1, 2}, P: {3, 4}}
	defer ptr({1, 2})
	go ptr({1, 2})
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []ir.BuilderMode{0, ir.NaiveForm, ir.GlobalDebug, ir.InstantiateGenerics} {
		pkg, _, err := irutil.BuildPackage(&types.Config{GoVersion: "go1.28"}, fset,
			types.NewPackage("p", ""), []*ast.File{f}, mode|ir.SanityCheckFunctions)
		if err != nil {
			t.Fatal(err)
		}

		for _, b := range pkg.Func("f").Blocks {
			for _, instr := range b.Instrs {
				call, ok := instr.(ir.CallInstruction)
				if !ok {
					continue
				}
				callee := call.Common().StaticCallee()
				if callee == nil {
					continue
				}
				params := callee.Signature.Params()
				for i, arg := range call.Common().Args {
					if want := params.At(i).Type(); !types.Identical(arg.Type(), want) {
						t.Errorf("mode %v: %s: argument has type %s, want %s", mode, instr, arg.Type(), want)
					}
				}
			}
		}
	}
}
