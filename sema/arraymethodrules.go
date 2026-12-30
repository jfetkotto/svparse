package sema

import (
	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// arrayArity is how many arguments the built-in methods of each kind of array
// take, as a minimum and a maximum (LRM 7.5.2, 7.8, 7.9, 7.10, 7.11, 7.12).
var (
	queueArity = map[string][2]int{
		"size": {0, 0}, "insert": {2, 2}, "delete": {0, 1}, "pop_front": {0, 0}, "pop_back": {0, 0},
		"push_front": {1, 1}, "push_back": {1, 1},
	}
	dynamicArity = map[string][2]int{"size": {0, 0}, "delete": {0, 0}}
	fixedArity   = map[string][2]int{"size": {0, 0}}
	assocArity   = map[string][2]int{
		"num": {0, 0}, "size": {0, 0}, "delete": {0, 1}, "exists": {1, 1},
		"first": {1, 1}, "last": {1, 1}, "next": {1, 1}, "prev": {1, 1},
	}
	// locators need a "with" clause, and these methods take none (LRM 7.12).
	needsWith = map[string]bool{
		"find": true, "find_index": true, "find_first": true, "find_first_index": true,
		"find_last": true, "find_last_index": true,
	}
	noWith = map[string]bool{"reverse": true, "shuffle": true, "size": true, "delete": true}
)

// checkArrayMethod reports a call of a built-in array method with the wrong
// number of arguments, an argument that does not fit, a missing or unwanted
// "with" clause, or a reduction over elements that cannot be reduced.
func (b *binder) checkArrayMethod(e *ast.Call, name string, recv Type, args []BoundExpr) {
	var table map[string][2]int
	var elem Type
	switch t := Resolve(recv).(type) {
	case *Queue:
		table, elem = queueArity, t.Elem
	case *DynamicArray:
		table, elem = dynamicArity, t.Elem
	case *UnpackedArray:
		table, elem = fixedArity, t.Elem
	case *AssocArray:
		table, elem = assocArity, t.Elem
	default:
		return
	}
	if want, ok := table[name]; ok {
		switch got := len(e.Args); {
		case got > want[1]:
			b.errorf(diag.CodeArgumentCount, methodClause(recv, name), e.Pos(), "%s takes at most %d argument(s), not %d", name, want[1], got)
			return
		case got < want[0]:
			b.errorf(diag.CodeArgumentCount, methodClause(recv, name), e.Pos(), "%s takes at least %d argument(s), not %d", name, want[0], got)
			return
		}
	}
	if needsWith[name] && e.With == nil {
		b.errorf(diag.CodeInvalidExpression, "7.12.1", e.Pos(), "%s needs a with clause", name)
	}
	if noWith[name] && e.With != nil {
		b.errorf(diag.CodeInvalidExpression, "7.12.2", e.Pos(), "%s takes no with clause", name)
	}
	switch name {
	case "push_back", "push_front", "insert":
		if _, isQueue := Resolve(recv).(*Queue); isQueue && len(args) > 0 && !unknownType(elem) {
			a := args[len(args)-1]
			if !unknownType(a.Type()) && Assignment(elem, a.Type()) == Incompatible {
				b.errorf(diag.CodeIncompatibleTypes, "7.10", e.Pos(), "cannot put a %s in a queue of %s", a.Type(), elem)
			}
		}
	case "sum", "product", "and", "or", "xor":
		if r := Resolve(elem); r == String || (name != "sum" && name != "product" && IsReal(r)) {
			b.errorf(diag.CodeIncompatibleTypes, "7.12.3", e.Pos(), "%s cannot reduce elements of type %s", name, elem)
		}
	case "first", "last", "next", "prev":
		if _, assoc := Resolve(recv).(*AssocArray); assoc && len(e.Args) == 1 && !isLvalueExpr(e.Args[0]) {
			b.errorf(diag.CodeInvalidExpression, "7.9", e.Args[0].Pos(), "the argument of %s receives the index and must be a variable", name)
		}
	}
}

// isLvalueExpr reports whether e is plainly not a variable (a literal or an
// operator on operands); anything else may be one.
func isLvalueExpr(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Literal, *ast.Binary, *ast.Unary:
		return false
	case *ast.Paren:
		return isLvalueExpr(x.X)
	}
	return true
}

// sysArity is how many arguments the system functions take that have a fixed
// count, as a minimum and a maximum (LRM 20.5 to 20.9, 20.8).
var sysArity = map[string][2]int{
	"$clog2": {1, 1}, "$bits": {1, 1}, "$dimensions": {1, 1}, "$unpacked_dimensions": {1, 1},
	"$size": {1, 2}, "$left": {1, 2}, "$right": {1, 2}, "$low": {1, 2}, "$high": {1, 2}, "$increment": {1, 2},
	"$countones": {1, 1}, "$onehot": {1, 1}, "$onehot0": {1, 1}, "$isunknown": {1, 1},
	"$signed": {1, 1}, "$unsigned": {1, 1}, "$itor": {1, 1}, "$rtoi": {1, 1},
	"$realtobits": {1, 1}, "$bitstoreal": {1, 1}, "$shortrealtobits": {1, 1}, "$bitstoshortreal": {1, 1},
	"$sqrt": {1, 1}, "$ln": {1, 1}, "$log10": {1, 1}, "$exp": {1, 1}, "$floor": {1, 1}, "$ceil": {1, 1},
	"$sin": {1, 1}, "$cos": {1, 1}, "$tan": {1, 1}, "$pow": {2, 2}, "$atan2": {2, 2}, "$hypot": {2, 2},
	"$asin": {1, 1}, "$acos": {1, 1}, "$atan": {1, 1}, "$sinh": {1, 1}, "$cosh": {1, 1}, "$tanh": {1, 1},
	"$asinh": {1, 1}, "$acosh": {1, 1}, "$atanh": {1, 1},
	"$countbits": {2, 1 << 20}, "$urandom_range": {1, 2}, "$cast": {2, 2}, "$rose": {1, 2}, "$fell": {1, 2}, "$stable": {1, 2}, "$changed": {1, 2}, "$sampled": {1, 1}, "$past": {1, 4}, "$fopen": {1, 2}, "$value$plusargs": {2, 2}, "$test$plusargs": {1, 1}, "$sdf_annotate": {1, 7}, "$time": {0, 0}, "$stime": {0, 0}, "$realtime": {0, 0}, "$finish": {0, 1}, "$stop": {0, 1}, "$exit": {0, 0}, "$urandom": {0, 1}, "$random": {0, 1},
}

// exactSystemArity is the required count for math and conversion functions.
// Every argument in their signatures needs an expression (LRM 11.7, 20.5,
// 20.8.1 and 20.8.2).
func exactSystemArity(name string) (int, bool) {
	switch systemClause(name) {
	case "11.7", "20.5", "20.8.1", "20.8.2":
		want, ok := sysArity[name]
		return want[0], ok
	}
	return 0, false
}

// systemArity reports a call of a system function with the wrong number of
// arguments.
func (b *binder) systemArity(e ast.Expr, name string, args []ast.Expr) {
	want, ok := sysArity[name]
	if !ok {
		return
	}
	got := len(args)
	switch {
	case got > want[1]:
		b.errorf(diag.CodeArgumentCount, systemClause(name), e.Pos(), "%s takes at most %d argument(s), not %d", name, want[1], got)
	case got < want[0]:
		b.errorf(diag.CodeArgumentCount, systemClause(name), e.Pos(), "%s takes at least %d argument(s), not %d", name, want[0], got)
	default:
		if _, exact := exactSystemArity(name); exact {
			for i, arg := range args {
				_, empty := arg.(*ast.Empty)
				if named, isNamed := arg.(*ast.NamedArg); empty || isNamed && named.Value == nil {
					b.errorf(diag.CodeArgumentCount, systemClause(name), e.Pos(), "%s needs a value for argument %d", name, i+1)
					return
				}
			}
		}
	}
}
