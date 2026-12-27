package sema

import (
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// A Model may be read by several goroutines at once, once Compilation.Model has
// returned it. What it works out as it is asked is shared between them:
//
//   - a result already in the cache is read in parallel;
//   - a missing one is computed by one goroutine at a time, which keeps what it
//     makes to itself until the whole of it is complete, so that a type that
//     contains itself is never seen half built, and every goroutine sees the
//     same Type for the same declaration;
//   - cycles are detected by the goroutine computing.
//
// The caches of one instance (Env, Instance) are not shared and take no locks.
// To bind under the environments of a finished elaboration from several
// goroutines, each forks them (EnvForks): a fork reads what its original has
// worked out and keeps what it works out itself, so nothing writes the
// original. Adding or removing files is not safe while the Model is in use.
type sharing struct {
	read   sync.RWMutex // guards the published entries
	build  sync.Mutex   // held by the goroutine computing
	staged *typeCache   // what it has made and not published
	// dirty is set when anything has been staged since the last publish;
	// like staged, only the goroutine computing touches it.
	dirty bool
}

// claim makes b the goroutine computing the missing entries of tc until release
// is called, which publishes them. It does nothing for a private cache, or if b
// is computing already. Look an entry up again after claiming: another may have
// published it meanwhile.
func (b *binder) claim(tc *typeCache) (release func()) {
	sh := tc.shared
	if sh == nil {
		return func() {}
	}
	restore := b.ownBudget()
	if b.building {
		if restore == nil {
			return func() {}
		}
		return restore
	}
	sh.build.Lock()
	b.building = true
	return func() {
		if restore != nil {
			restore()
		}
		sh.publish(tc)
		b.building = false
		sh.build.Unlock()
	}
}

// publish makes what the claim staged visible to every reader. A claim that
// found everything it needed already published (most of them, once a Model
// has answered a few requests) staged nothing, and then the readers are not
// stopped: taking the write lock for nothing made parallel requests slower
// than serial ones.
func (sh *sharing) publish(tc *typeCache) {
	s := sh.staged
	if !sh.dirty {
		clear(s.busy) // only the goroutine computing reads it
		return
	}
	sh.dirty = false
	sh.read.Lock()
	defer sh.read.Unlock()
	merge(&tc.byNode, &s.byNode)
	merge(&tc.byPos, &s.byPos)
	merge(&tc.classes, &s.classes)
	merge(&tc.symTypes, &s.symTypes)
	merge(&tc.params, &s.params)
	merge(&tc.boundExprs, &s.boundExprs)
	merge(&tc.boundCases, &s.boundCases)
	merge(&tc.signatures, &s.signatures)
	clear(s.busy)
}

// merge moves what is staged into to.
func merge[K comparable, V any](to, staged *map[K]V) {
	if len(*staged) == 0 {
		return
	}
	if *to == nil {
		*to = map[K]V{}
	}
	for k, v := range *staged {
		(*to)[k] = v
	}
	// A new map, as a large one would stay large.
	*staged = nil
}

// cached looks k up in the map of tc that which selects.
func cached[K comparable, V any](b *binder, tc *typeCache, which func(*typeCache) *map[K]V, k K) (V, bool) {
	sh := tc.shared
	switch {
	case sh == nil:
		if tc.base != nil {
			if v, ok := (*which(tc))[k]; ok {
				return v, true
			}
			for base := tc.base; base != nil; base = base.base {
				if v, ok := (*which(base))[k]; ok {
					return v, true
				}
			}
			var zero V
			return zero, false
		}
	case b.building:
		// Only this goroutine writes, to either.
		if v, ok := (*which(sh.staged))[k]; ok {
			return v, true
		}
	default:
		sh.read.RLock()
		defer sh.read.RUnlock()
	}
	v, ok := (*which(tc))[k]
	return v, ok
}

// keep adds an entry to tc; for a shared cache b must have claimed it.
func keep[K comparable, V any](b *binder, tc *typeCache, which func(*typeCache) *map[K]V, k K, v V) {
	if tc.shared != nil {
		if !b.building {
			panic("sema: shared cache written without claim")
		}
		tc.shared.dirty = true
		tc = tc.shared.staged
	}
	m := which(tc)
	if *m == nil {
		*m = map[K]V{}
	}
	(*m)[k] = v
}

// working is the set of what is being resolved, to find cycles.
func (tc *typeCache) working() map[any]bool {
	if tc.shared != nil {
		return tc.shared.staged.busy
	}
	return tc.busy
}

func byNode(tc *typeCache) *map[ast.Node]Type             { return &tc.byNode }
func byPos(tc *typeCache) *map[posKey]Type                { return &tc.byPos }
func classScopes(tc *typeCache) *map[*Class]*Scope        { return &tc.classes }
func symTypes(tc *typeCache) *map[*Symbol]Type            { return &tc.symTypes }
func paramInfos(tc *typeCache) *map[*Symbol]*paramInfo    { return &tc.params }
func boundExprs(tc *typeCache) *map[boundKey]BoundExpr    { return &tc.boundExprs }
func boundCases(tc *typeCache) *map[*ast.Case]*boundCase  { return &tc.boundCases }
func signatureTypes(tc *typeCache) *map[signatureKey]Type { return &tc.signatures }

// Query is Bind for a caller that only asks about the design, such as a hover:
// it leaves no upward reference behind for elaboration to check, so asking
// about an expression, from whatever scope, does not change what is reported.
func (m *Model) Query(s *Scope, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := m.newBinder(s)
	b.quiet = true
	r := b.bindSelf(e)
	if r == nil {
		r = &BBad{exprInfo{Invalid, e}}
	}
	return r, b.diags()
}

// QueryAssign is BindAssign as Query is Bind.
func (m *Model) QueryAssign(s *Scope, target Type, e ast.Expr) (BoundExpr, []diag.Diagnostic) {
	b := m.newBinder(s)
	b.quiet = true
	r := b.bindAssign(target, e)
	return r, b.diags()
}

// indexOf is the "item.index" of an iterator symbol, or nil.
func (m *Model) indexOf(iter *Symbol) *Symbol {
	m.iterMu.Lock()
	defer m.iterMu.Unlock()
	return m.iterIndexOf(iter)
}

// iterIndexOf is indexOf for one that holds iterMu.
func (m *Model) iterIndexOf(iter *Symbol) *Symbol {
	call, ok := iter.Decl.(*ast.Call)
	if !ok || iter.Kind != SymLoopVar || iter.Scope.syms[key(iter.Name)] != iter {
		return nil
	}
	idx := m.iterIndex[iter]
	if idx == nil {
		idx = &Symbol{Name: iter.Name + "." + iteratorNames(call)[1], Kind: SymLoopVar, Decl: call, Scope: iter.Scope}
		if m.iterIndex == nil {
			m.iterIndex = map[*Symbol]*Symbol{}
		}
		m.iterIndex[iter] = idx
	}
	return idx
}

// scopeOfClass is the scope of the class type cl.
func (b *binder) scopeOfClass(cl *Class) *Scope {
	s, _ := cached(b, b.m.cache(), classScopes, cl.declared()) // kept by classType
	return s
}
