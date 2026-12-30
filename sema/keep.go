package sema

import (
	"reflect"
	"strings"
	"sync"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// maxNamesAsked bounds the work of affected: one for each name asked about in each file.
const maxNamesAsked = 1 << 21

// affected is the paths of the files with a name whose meaning is not what it was in pm,
// or that name something that has one, and so on. All other files read the same as they
// did. all is set if there are too many to tell. It must be called while both models have
// their compilations, and pm is one that m may keep scopes of (see reusableModel), so that
// no package and nothing in the $unit scope of a kept file is another.
//
// What is found of a design element may rest on another in many ways: on its ports, on a
// parameter or function reached through an interface port, on whether a name is that of an
// interface at all. Rather than have each place that looks a name up say so, which one that
// is added later would not, this goes by the text. Whatever is found from a file is reached
// through a name that is written in it, or in a file reached so before, a package among
// them. So the files with no name on the way to what differs are not affected, whatever is
// asked of them. That takes in too much, never too little.
func (m *Model) affected(pm *Model) (paths map[string]bool, all bool) {
	differs := map[nameKey]bool{}
	var todo []nameKey
	add := func(k nameKey) {
		if !differs[k] {
			differs[k] = true
			todo = append(todo, k)
		}
	}
	was, now := pm.comp.index(), m.comp.index()
	// The first definition of a name is what it means, so this is also for a file that is
	// the same but comes before another now.
	differ(was.design, now.design, add)
	differ(was.packages, now.packages, add)
	differ(was.configs, now.configs, add)
	differ(was.externs, now.externs, add)
	differ(was.checkers, now.checkers, add)
	differ(was.checkerDecls, now.checkerDecls, add)
	before := map[string]*ast.File{}
	for _, f := range pm.comp.files {
		before[f.Path] = f
	}
	var gone, come []*ast.File
	for _, f := range m.comp.files {
		if old := before[f.Path]; old != f {
			come = append(come, f)
			if old == nil {
				continue
			}
			gone = append(gone, old)
		}
		delete(before, f.Path)
	}
	for _, f := range before {
		gone = append(gone, f)
	}
	// The rest of what the index says of names in all files (see instanceNames).
	a, b := instanceNamesOf(gone), instanceNamesOf(come)
	named := func(name string) { add(key(name)) }
	differ(a.scopes, b.scopes, named)
	differ(a.bound, b.bound, named)
	differ(a.nested, b.nested, named)

	in := make([]map[nameKey]bool, len(m.comp.files))
	for i, f := range m.comp.files {
		names, ok := pm.names.Load(f)
		if !ok {
			names = namesIn(f)
		}
		m.names.Store(f, names)
		in[i] = names.(map[nameKey]bool)
	}
	paths = map[string]bool{}
	for asked := 0; len(todo) > 0; {
		k := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if asked += len(m.comp.files); asked > maxNamesAsked {
			return nil, true
		}
		for i, f := range m.comp.files {
			if paths[f.Path] || !in[i][k] {
				continue
			}
			paths[f.Path] = true
			for _, d := range f.Decls {
				if def := now.byDecl[d]; def != nil {
					add(key(def.Name))
				}
			}
		}
	}
	return paths, false
}

// differ calls f for each key that a and b do not have the same for.
func differ[K, V comparable](a, b map[K]V, f func(K)) {
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			f(k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			f(k)
		}
	}
}

// namesIn is every name written in f: all the text in its tree, whatever node or field has
// it, so that a new one cannot be missed. "a::b" and "a.b" in one text are also its parts.
func namesIn(f *ast.File) map[nameKey]bool {
	out := map[nameKey]bool{}
	add := func(s string) {
		if s == "" || out[key(s)] {
			return
		}
		out[key(s)] = true
		if strings.ContainsAny(s, ".:") {
			for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == ':' }) {
				out[key(part)] = true
			}
		}
	}
	var walk func(v reflect.Value, p *plan)
	walk = func(v reflect.Value, p *plan) {
		switch p.kind {
		case reflect.String:
			add(v.String())
		case reflect.Pointer:
			if !v.IsNil() {
				walk(v.Elem(), p.elem)
			}
		case reflect.Interface:
			if !v.IsNil() {
				e := v.Elem()
				if q := planOf(e.Type()); q != nil {
					walk(e, q)
				}
			}
		case reflect.Slice, reflect.Array:
			for i := range v.Len() {
				walk(v.Index(i), p.elem)
			}
		case reflect.Map:
			for it := v.MapRange(); it.Next(); {
				if p.key != nil {
					walk(it.Key(), p.key)
				}
				if p.elem != nil {
					walk(it.Value(), p.elem)
				}
			}
		case reflect.Struct:
			for _, x := range p.fields {
				walk(v.Field(x.at), x.plan)
			}
		}
	}
	walk(reflect.ValueOf(f), planOf(reflect.TypeOf(f)))
	return out
}

// plan is how to find the text in a value of one type.
type plan struct {
	kind      reflect.Kind
	key, elem *plan
	fields    []planField // those that may hold text
}

type planField struct {
	at   int
	plan *plan
}

// plans holds the plan of each type met, nil for one that holds no text. planMu is for
// making one, which is not to be seen until those it is made of are there.
var (
	plans  sync.Map // reflect.Type to *plan
	planMu sync.Mutex
)

func planOf(t reflect.Type) *plan {
	if p, ok := plans.Load(t); ok {
		return p.(*plan)
	}
	planMu.Lock()
	defer planMu.Unlock()
	made := map[reflect.Type]*plan{}
	p := makePlan(t, made)
	for t, p := range made {
		plans.Store(t, p)
	}
	return p
}

func makePlan(t reflect.Type, made map[reflect.Type]*plan) *plan {
	if p, ok := made[t]; ok {
		return p
	}
	p := &plan{kind: t.Kind()}
	made[t] = p // one that holds itself is taken to hold text
	some := true
	switch t.Kind() {
	case reflect.String, reflect.Interface:
	case reflect.Pointer, reflect.Slice, reflect.Array:
		p.elem = makePlan(t.Elem(), made)
		some = p.elem != nil
	case reflect.Map:
		p.key, p.elem = makePlan(t.Key(), made), makePlan(t.Elem(), made)
		some = p.key != nil || p.elem != nil
	case reflect.Struct:
		for i := range t.NumField() {
			if t == reflect.TypeFor[ast.Position]() || t == reflect.TypeFor[preprocessor.Token]() && t.Field(i).Name != "Token" {
				continue // where it is, and the macros it comes from, are no names in the tree
			}
			if q := makePlan(t.Field(i).Type, made); q != nil {
				p.fields = append(p.fields, planField{i, q})
			}
		}
		some = len(p.fields) > 0
	default:
		some = false
	}
	if !some {
		made[t] = nil
		return nil
	}
	return p
}
