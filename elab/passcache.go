package elab

import (
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// What the checks of a design's bodies found, kept for the next elaboration.
//
// checkPartSelects and checkAssignments bind every distinct body of the design
// (one for each specialization key, see Node.SpecializationKey), which is most
// of the time elaboration takes once the instances are built. What they report
// is by source position and follows from the body, the values of its parameters
// and the interfaces it is connected to, which is what the key says. So when an
// editor elaborates again after a change to one module, the findings for every
// body that was not touched are the ones found before: they are replayed, not
// found again.
//
// A finding is kept only while the definitions it came from are the same
// objects with the same scopes (sema.NewCompilationFrom keeps them for files
// that did not change): the entry holds them, so that an address in a key cannot
// be taken by another object, and a changed definition, or a rebuilt scope,
// drops it. Options that change what is found drop the lot.

// defRef is a definition a finding came from and the scope it had.
type defRef struct {
	def   *sema.Definition
	scope *sema.Scope
}

// passEntry is what one pass found for one key.
type passEntry struct {
	refs  []defRef
	diags []diag.Diagnostic
}

type pass int

const (
	passPartSelects pass = iota
	passAssignments
	passCount
)

// passCache is what a design keeps for the elaboration after it.
type passCache struct {
	opts   Options
	tables [passCount]map[string]*passEntry
}

// sameOptions is whether two sets of options find the same things in a body.
func sameOptions(a, b Options) bool {
	return a.MaxDepth == b.MaxDepth && a.MaxInstances == b.MaxInstances && a.MaxGenerateIters == b.MaxGenerateIters &&
		a.MaxSteps == b.MaxSteps && a.DefaultNettype == b.DefaultNettype && a.KeepUnresolved == b.KeepUnresolved &&
		a.CheckAssignments == b.CheckAssignments
}

// startCache makes the cache this elaboration leaves, and finds the one it can
// take findings from.
func (e *elaborator) startCache() {
	kept := e.opts
	kept.Previous = nil // or each design would keep the one before it
	e.cache = &passCache{opts: kept}
	if p := e.opts.Previous; p != nil && p.cache != nil && sameOptions(p.cache.opts, e.opts) && !e.opts.DisableSharing {
		e.before = p.cache
	}
}

// fresh reports whether every definition of ent is the one the compilation has
// now, with the scope it was analysed in.
func (e *elaborator) fresh(ent *passEntry) bool {
	for _, r := range ent.refs {
		if cur, ok := e.comp.Lookup(r.def.Name); !ok || cur != r.def {
			return false
		}
		if s, ok := e.model.DefinitionScope(r.def); !ok || s != r.scope {
			return false
		}
	}
	return true
}

// replay adds what an earlier elaboration found for key, if it is still right,
// and keeps it for the next.
func (e *elaborator) replay(p pass, key string) bool {
	if e.before == nil || key == "" {
		return false
	}
	ent := e.before.tables[p][key]
	if ent == nil || !e.fresh(ent) {
		return false
	}
	e.set.AddAll(ent.diags)
	e.keep(p, key, ent)
	e.replayed++
	return true
}

func (e *elaborator) keep(p pass, key string, ent *passEntry) {
	if e.cache.tables[p] == nil {
		e.cache.tables[p] = map[string]*passEntry{}
	}
	e.cache.tables[p][key] = ent
}

// capture starts collecting what is reported, for store.
func (e *elaborator) capture() { e.captured = e.captured[:0]; e.capturing = true }

// store keeps what was reported since capture as the findings for key.
func (e *elaborator) store(p pass, key string, n *Node) {
	e.capturing = false
	e.storeFindings(p, key, n, e.captured)
}

// storeFindings keeps diags as the findings of pass p for key, found on n.
func (e *elaborator) storeFindings(p pass, key string, n *Node, diags []diag.Diagnostic) {
	if key == "" || e.stop {
		return
	}
	ent := &passEntry{diags: append([]diag.Diagnostic(nil), diags...)}
	defs := map[*sema.Definition]bool{}
	// Each interface instance is visited once, however many ports lead to it.
	inst := owningInstance(n)
	todo, seen := []*Node{inst}, map[*Node]bool{inst: true}
	add := func(d *sema.Definition) {
		if d == nil || defs[d] {
			return
		}
		defs[d] = true
		if s, ok := e.model.DefinitionScope(d); ok {
			ent.refs = append(ent.refs, defRef{d, s})
		}
	}
	add(definitionOf(n.Scope))
	for len(todo) > 0 {
		at := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		add(definitionOf(at.Scope))
		add(at.Def)
		visit := func(ifc *Node) {
			if ifc != nil && !seen[ifc] {
				seen[ifc] = true
				todo = append(todo, ifc)
			}
		}
		for i := range at.Ports {
			visit(at.Ports[i].Interface)
			for _, el := range at.Ports[i].Elements {
				visit(el.Interface)
			}
		}
	}
	e.keep(p, key, ent)
}

// emit adds a diagnostic from a check, and notes it if the findings are being
// collected.
func (e *elaborator) emit(d diag.Diagnostic) {
	if e.looking > 0 {
		return // looking ahead: what is reported there is dropped
	}
	e.set.Add(d)
	if e.capturing {
		e.captured = append(e.captured, d)
	}
	if e.fr != nil {
		e.fr.diags = append(e.fr.diags, d)
	}
}
