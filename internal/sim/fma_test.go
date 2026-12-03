package sim

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fmaDirs are the packages whose float math decides sim state.
var fmaDirs = []string{".", "mathx", "nav", "planet", "econ", "defs", "../geo", "../placement"}

// nonPortableMath are math functions whose results differ across architectures
// (arm64 fuses their internals into FMA, amd64 has assembly for some). The sim
// uses the mathx versions instead. math.Sqrt, Abs, Floor, Min, Max etc. are
// exact and fine.
var nonPortableMath = map[string]string{
	"Sin": "mathx.Sin", "Cos": "mathx.Cos", "Tan": "", "Asin": "mathx.Asin", "Acos": "mathx.Acos",
	"Atan": "mathx.Atan", "Atan2": "mathx.Atan2", "Sincos": "mathx.Sin and mathx.Cos",
	"Exp": "", "Exp2": "", "Expm1": "", "Log": "", "Log2": "", "Log10": "", "Log1p": "",
	"Pow": "", "Hypot": "math.Sqrt of explicitly rounded squares", "Cbrt": "",
	"Sinh": "", "Cosh": "", "Tanh": "", "Asinh": "", "Acosh": "", "Atanh": "",
}

// fmaCommandDirs are packages outside the sim whose float math decides the
// commands fed into it (the AI), so lockstep and replays with them need the
// same rounding (T14). Kept apart from fmaDirs only to stay off that line.
var fmaCommandDirs = []string{"../ai"}

// fmaPending exempts whole functions ("file.go:func") that another open PR is
// rewriting, so this check doesn't have to edit them and cause a conflict.
// Remove an entry once that PR lands; an entry matching nothing is harmless.
var fmaPending = map[string]string{
	"ai.go:canPlace": "PR #46 replaces its body with placement.Check (rounded there)",
}

// TestNoFusableFloatMath guards determinism across builds and architectures.
// The Go spec lets the compiler fuse x*y + z into one FMA instruction, and
// whether it does depends on the architecture, inlining and build mode (-race),
// so the same sim could give different results in two binaries. An explicit
// conversion float64(x*y) forces rounding and blocks fusion (ARCHITECTURE.md,
// Determinism). This test type-checks the sim's source and fails on any float
// multiplication that isn't rounded that way, and on non-portable math
// functions.
//
// It is a static check rather than a golden state value, so it doesn't change
// whenever sim behavior changes. The dynamic check is the cross-build
// comparison in WORKFLOW.md.
func TestNoFusableFloatMath(t *testing.T) {
	if testing.Short() {
		t.Skip("type-checks the sim's source")
	}
	var problems []string
	for _, dir := range append(fmaDirs[:len(fmaDirs):len(fmaDirs)], fmaCommandDirs...) {
		problems = append(problems, fusableInDir(t, dir)...)
	}
	if len(problems) > 0 {
		t.Fatalf("%d float expressions can round differently across builds:\n  %s\n"+
			"Fix: write float64(a*b) + c instead of a*b + c (and x = float64(x*y) instead of x *= y); "+
			"use mathx.Sin/Cos/Acos/Atan2 instead of math.*. See ARCHITECTURE.md, Determinism.",
			len(problems), strings.Join(problems, "\n  "))
	}
}

// TestFusableCheckCatches proves the check above can fail: it must flag the
// three bad lines of a small package and none of the good ones.
func TestFusableCheckCatches(t *testing.T) {
	dir := t.TempDir()
	src := `package p

import "math"

const k = 2.0

func bad(a, b, c float64) float64 {
	x := a*b + c
	x *= a
	return x + math.Sin(a)
}

func good(a, b, c float64, n int) float64 {
	x := float64(a*b) + c
	x = float64(x * a)
	y := (a * b) / c
	if a*b > c {
		x += float64(a * b * c)
	}
	return x + y + k*3 + math.Sqrt(a) + float64(n*n)
}
`
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := fusableInDir(t, dir)
	if len(got) != 3 {
		t.Fatalf("want 3 problems (lines 8, 9, 10), got %d:\n%s", len(got), strings.Join(got, "\n"))
	}
	for i, line := range []string{":8:", ":9:", ":10:"} {
		if !strings.Contains(got[i], line) {
			t.Errorf("problem %d = %q, want line %s", i, got[i], line)
		}
	}
}

func fusableInDir(t *testing.T, dir string) []string {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check(dir, fset, files, info); err != nil {
		t.Fatalf("type-checking %s: %v", dir, err)
	}

	isFloat := func(e ast.Expr) bool {
		tv, ok := info.Types[e]
		if !ok || tv.Value != nil { // constants are folded exactly
			return false
		}
		b, ok := tv.Type.Underlying().(*types.Basic)
		return ok && b.Info()&types.IsFloat != 0
	}
	isConversion := func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) != 1 {
			return false
		}
		tv, ok := info.Types[c.Fun]
		return ok && tv.IsType()
	}

	var problems []string
	report := func(n ast.Node, what string) {
		p := fset.Position(n.Pos())
		problems = append(problems, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(p.Filename), p.Line, what))
	}
	for _, f := range files {
		trigFile := strings.HasSuffix(fset.Position(f.Pos()).Filename, filepath.Join("mathx", "trig.go"))
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if fd, ok := n.(*ast.FuncDecl); ok {
				key := filepath.Base(fset.Position(f.Pos()).Filename) + ":" + fd.Name.Name
				if _, pending := fmaPending[key]; pending {
					return false // no push: Inspect sends no nil for a pruned node
				}
			}
			stack = append(stack, n)
			switch n := n.(type) {
			case *ast.AssignStmt:
				if n.Tok == token.MUL_ASSIGN && isFloat(n.Lhs[0]) {
					report(n, "float *= (the product can fuse into a later add)")
				}
			case *ast.SelectorExpr:
				if obj, ok := info.Uses[n.Sel]; ok && obj.Pkg() != nil && obj.Pkg().Path() == "math" && !trigFile {
					if alt, bad := nonPortableMath[obj.Name()]; bad {
						msg := "math." + obj.Name() + " differs across architectures"
						if alt != "" {
							msg += "; use " + alt
						}
						report(n, msg)
					}
				}
			case *ast.BinaryExpr:
				if n.Op != token.MUL || !isFloat(n) {
					return true
				}
				// Walk up through parentheses to the consumer of the product.
				i := len(stack) - 2
				for i >= 0 {
					if _, ok := stack[i].(*ast.ParenExpr); !ok {
						break
					}
					i--
				}
				if i >= 0 {
					p := stack[i]
					if isConversion(p) {
						return true // float64(a*b): rounded
					}
					if pb, ok := p.(*ast.BinaryExpr); ok {
						switch pb.Op {
						case token.MUL, token.QUO, token.LSS, token.GTR, token.LEQ, token.GEQ, token.EQL, token.NEQ:
							return true // only add/sub fuse; a product chain is checked at its top
						}
					}
				}
				report(n, "unrounded float product")
			}
			return true
		})
	}
	return problems
}
