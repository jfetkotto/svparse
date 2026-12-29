// Package elab elaborates a compiled design (LRM 23.10, 27): it picks the top
// modules, instantiates the hierarchy below them, resolves every instance's
// parameters from overrides, defparams and defaults, and unrolls generate
// constructs, producing the tree of instances and generate blocks a design
// really contains.
package elab

import (
	"context"
	"fmt"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/ident"
	"github.com/jfetkotto/svparse/v2/sema"
)

// Options configure Elaborate.
type Options struct {
	// Tops names the modules, interfaces or programs to elaborate as roots. If
	// empty, the compilation's uninstantiated definitions are used.
	Tops []string
	// MaxDepth bounds the depth of the instance hierarchy; the default is 128.
	MaxDepth int
	// MaxInstances bounds the number of instances and generate blocks; the
	// default is one million.
	MaxInstances int
	// MaxGenerateIters bounds the iterations of one generate loop; the default
	// is 65536.
	MaxGenerateIters int
	// MaxSteps is the constant-evaluation step budget of each evaluation (one
	// parameter, override or generate condition); the default is the
	// evaluator's own, ten million.
	MaxSteps int
	// DefaultNettype is the type of an implicitly declared net (LRM 6.10):
	// "wire" (the default) or "none", which makes an undeclared name in a port
	// connection or on the left of a continuous assignment an error. It
	// applies to modules with no `default_nettype directive in force where
	// they are declared (ast.Container.DefaultNettype).
	DefaultNettype string
	// KeepUnresolved keeps an instance of a module that is defined nowhere as
	// a KindUnresolved node (a black box) instead of dropping it. The
	// unknown-module error is reported either way.
	KeepUnresolved bool
	// CheckAssignments type-checks the assignments (continuous, procedural,
	// initializers) in every elaborated node and the expressions around them:
	// comparisons, member selects, hierarchical names and part-select
	// direction (see checkAssignments). It is off by default: it binds both
	// sides of each assignment, which on a large design adds about a quarter to
	// the time and memory of elaboration.
	CheckAssignments bool
	// DisableSharing builds every instance from scratch. By default the body of
	// an instance is built once for each distinct definition and set of
	// parameter values and copied to the other instances with the same (see
	// share.go); the result is the same design, built faster, and the tests
	// require the two to be identical on the whole corpus and on real designs.
	// The switch is there to compare the two ways when changing elaboration, and
	// as a way out for a consumer that suspects a difference.
	DisableSharing bool
	// Bound, if not nil, is waited for before the upward hierarchical names
	// (LRM 23.8) are checked. Those are the names noted by whatever has bound
	// them (sema.Model.UpwardRefs), and only the name check binds some, so a
	// caller running the model's checks alongside elaboration closes Bound
	// when they are done. A cancelled context ends the wait.
	Bound <-chan struct{}
	// Previous is the design of an earlier elaboration of the compilation this
	// one continues (sema.NewCompilationFrom), or nil. It supplies two things:
	// what its checks found for each body that has not changed, which is then
	// not worked out again (see passcache.go), and whole subtrees of instances
	// that the edit did not change, which the new design takes over (see
	// reuse.go). A run that completes consumes Previous: it is ignored by
	// another run, so it must not be elaborated from twice. It is also ignored when
	// DisableSharing is set or the design has bind directives.
	Previous *Design
}

// NodeKind says what a Node is.
type NodeKind uint8

const (
	// KindInstance is an instance of a module, interface or program.
	KindInstance NodeKind = iota
	// KindBlock is a generate block: one iteration of a loop, a selected
	// branch of an if or case, or a bare begin/end.
	KindBlock
	// KindUnresolved is an instance of a module, interface or program that is
	// defined nowhere, kept when Options.KeepUnresolved is set. It has no Def,
	// Scope, Env or Params; ModuleName, Overrides and Ports say what the
	// instantiation wrote.
	KindUnresolved
)

// Override is one entry of a "#( ... )" list as written, for an unresolved
// instance. Name is "" for a positional override. Nothing is evaluated.
type Override struct {
	Name string
	Expr ast.Expr
}

// Param is one parameter of a node with the value it ended up with.
type Param struct {
	Name string
	Sym  *sema.Symbol
	// Local is true for a localparam, and for a parameter of a module whose
	// header has a parameter port list (LRM 6.20.1), neither of which can be
	// overridden.
	Local bool
	// IsType is true for "parameter type T". Its value is TypeValue.
	IsType     bool
	Value      sema.Const
	TypeValue  sema.Type
	Overridden bool
	// Valid is false if the value could not be computed (a diagnostic says why).
	Valid bool
}

// Node is an element of the elaborated hierarchy: an instance or a generate
// block, with the instances and blocks it contains.
type Node struct {
	Kind NodeKind
	// Name is the instance name, with its index for an array element
	// ("u[2]"), or the block name ("g", "genblk1"), with the loop index for a
	// loop iteration ("g[3]"). An escaped name is ended by a space before the
	// index ("\u [2]"), so that an element never reads as the one escaped
	// identifier "\u[2] " (LRM 5.6.1); Child and Find compare names that way.
	Name     string
	Index    int
	HasIndex bool
	Parent   *Node
	// Def is the definition of an instance; nil for a block and for an
	// unresolved instance (tell them apart by Kind).
	Def *sema.Definition
	// ModuleName is the module an unresolved instance names; empty otherwise.
	ModuleName string
	// Overrides are the parameter overrides of an unresolved instance, as
	// written.
	Overrides []Override
	// Scope is the scope the node's names are declared in: the definition's for
	// an instance, the block's for a block.
	Scope  *sema.Scope
	Env    *sema.Env
	Params []Param
	// Children are the instances and blocks directly inside, in source order
	// (loop iterations in iteration order).
	Children []*Node
	// Ports binds each port of the instantiated module to what the instance
	// connects to it, in port order. It is empty for a top and for a block.
	// For an unresolved instance it holds the connections as written, in
	// order, with Port nil and Direction unspecified: Name is "" for a
	// positional connection, and ".*" is not recorded.
	Ports []PortBinding
	// ImplicitNets are the nets this node's scope declares implicitly, by being
	// connected to an instance port or driven by a continuous assignment.
	ImplicitNets []ImplicitNet
	// Decl is the *ast.Instance or *ast.GenerateBlock this node comes from;
	// nil for a top, and for the instance that a nested module with no ports
	// has without being instantiated (LRM 23.4), whose Parent is set.
	Decl ast.Node

	defparams []defparam
	// sig is signature(n), worked out once, for an instance.
	sig string
	// delta is what a generate block adds to the genvars it inherits.
	delta []loopVar
	// connScope is where the instance's connections are written, and ahead
	// what the look-ahead worked out for the node (see interfaceLookup).
	connScope *sema.Scope
	ahead     *lookAhead
	// refsIfc is set on a node of a template whose ports point at interface
	// instances, which a copy must point at its own (see share.go). frozen is
	// set once nothing more is worked out for the node: from then on its
	// look-ahead only reads ahead, which the assignment-check workers and the
	// lint lanes do at once (see freeze). A later elaboration that takes the
	// node over may thaw a node its look-ahead made and work it out again,
	// before its own workers start (see freezer.note).
	refsIfc bool
	frozen  bool
	// key is SpecializationKey, when keyed: worked out when the node was made as
	// a copy of one that had it.
	key   string
	keyed bool
	// ri is what a later elaboration needs to take the node over, and old the
	// node of the earlier design this one is matched with (see reuse.go).
	ri  *reuseInfo
	old *Node
}

// Path is the hierarchical name from the top, such as "top.g[1].u".
func (n *Node) Path() string {
	if n == nil {
		return ""
	}
	if n.Parent == nil {
		return n.Name
	}
	return n.Parent.Path() + "." + n.Name
}

// Param returns the parameter with the given name.
func (n *Node) Param(name string) (Param, bool) {
	for _, p := range n.Params {
		if ident.Same(p.Name, name) {
			return p, true
		}
	}
	return Param{}, false
}

// Child returns the direct child with the given name.
func (n *Node) Child(name string) *Node {
	for _, c := range n.Children {
		if ident.SamePath(c.Name, name) {
			return c
		}
	}
	return nil
}

// Find follows a dotted path of child names from n.
func (n *Node) Find(path string) *Node {
	cur := n
	if path == "" {
		return n
	}
	for _, part := range splitPath(path) {
		if cur = cur.Child(part); cur == nil {
			return nil
		}
	}
	return cur
}

// splitPath splits on dots outside brackets, so "g[1].u" has two parts. An
// escaped identifier runs to the white space that ends it, dots included,
// and that white space is not part of the name (LRM 5.6.1), so "\top .t" is
// \top and t.
func splitPath(p string) []string {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(p); i++ {
		switch p[i] {
		case '\\':
			for i+1 < len(p) && p[i+1] != ' ' && p[i+1] != '\t' && p[i+1] != '\n' && p[i+1] != '\r' {
				i++
			}
		case '[':
			depth++
		case ']':
			depth--
		case '.':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(p[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(p[start:]))
}

// Walk calls f for n and every node below it, parents first, stopping the
// descent below a node when f returns false.
func (n *Node) Walk(f func(*Node) bool) {
	if n == nil || !f(n) {
		return
	}
	for _, c := range n.Children {
		c.Walk(f)
	}
}

// Design is the result of elaboration.
type Design struct {
	Comp *sema.Compilation
	Tops []*Node
	// Unrooted are the design elements that were not made tops because a
	// parameter has no default (LRM 6.20.1), elaborated as they stand so that
	// what they contain is still checked: their parameters without a default
	// have no value and are not blamed, and the instances in them are not
	// elaborated (nothing instantiates the element). They are not part of the
	// hierarchy: Walk, and what the later passes read, do not reach them.
	Unrooted []*Node
	// Count is the number of nodes (instances and generate blocks).
	Count int

	shared   int // instances whose body was copied, for the tests
	replayed int // bodies whose findings were taken from Previous, for the tests
	taken    int // instances whose children were taken from Previous, for the tests
	cache    *passCache
	// consumed is set when nodes of the design belong to a later one.
	consumed bool
}

// Reused says how much of the design came from Options.Previous: the instances
// whose children were taken over from it, and the bodies whose findings were.
// Both are 0 when there was nothing to reuse, which is worth knowing when an
// edit is slow.
func (d *Design) Reused() (instances, bodies int) { return d.taken, d.replayed }

// Find returns the node at a path starting with a top's name, such as
// "top.u1.g[0]".
func (d *Design) Find(path string) *Node {
	parts := splitPath(path)
	for _, t := range d.Tops {
		if ident.SamePath(t.Name, parts[0]) {
			return t.Find(strings.Join(parts[1:], "."))
		}
	}
	return nil
}

// Walk calls f for every node of every top, parents first.
func (d *Design) Walk(f func(*Node) bool) {
	for _, t := range d.Tops {
		t.Walk(f)
	}
}

type elaborator struct {
	ctx   context.Context
	comp  *sema.Compilation
	model *sema.Model
	opts  Options
	set   diag.Set
	count int
	// texts bounds the long strings the design's parameters hold.
	texts *sema.ParamTexts
	// standalone is set while an element that is no top is elaborated as it
	// stands: see Design.Unrooted.
	standalone bool
	stop       bool
	// looking counts the look-aheads running, one inside another.
	looking int
	// events counts what makes a subtree depend on where it sits (recursion,
	// the depth and instance limits, a stop); a body built while it changed
	// is not kept for reuse. templates holds the bodies that are (see share.go).
	events    int
	templates map[templateKey][]*template
	// outerIDs and outers are what outerID keeps.
	outerIDs map[*Node]int
	outers   map[uint64][]*Node
	// ifaceDefs is the definitions found to have an interface port, whose bodies
	// are looked for only once the ports are connected (see share.go).
	ifaceDefs map[*sema.Definition]bool
	// shared counts the instances whose body was copied (for the tests).
	shared int
	// cache is what the checks find, for the next elaboration; before is the
	// one the last left.
	cache     *passCache
	before    *passCache
	replayed  int
	captured  []diag.Diagnostic
	capturing bool
	// What taking nodes over needs (see reuse.go): the frame being built, the
	// design and tops taken from, what is taken, and what is known to be right.
	fr      *frame
	prevD   *Design
	prevTop map[string]*Node
	used    map[*Node]bool
	right   map[*frame]bool
	oldIdx  map[*Node]map[string]*Node
	matched []*Node // nodes given an old, to clear it
	pending []adoption
	taken   int
	binds   []*ast.Bind
	// bindIn is the module or generate block a bind directive is written in, nil
	// for the compilation unit. boundBy tells which directive made an instance,
	// binding is the target of the one that is being applied, and cut holds the instances whose body was not elaborated because they
	// recur or are too deep.
	bindIn  map[*ast.Bind]ast.Node
	boundBy map[*Node]*ast.Bind
	binding *Node
	cut     map[*Node]bool
	// boundNames are the modules the bind directives name (see boundImplicit),
	// nestedUsed is where the elements nested in each top-level definition are
	// instantiated, and ignored the nested elements that have no instance.
	boundNames map[string]bool
	nestedUsed map[*sema.Definition]map[*sema.Definition][]*sema.Scope
	ignored    []ignored
	// boundAs are the names of the instances that bind directives make, true if one
	// of them is of a module that is no top-level one, so perhaps unknown. Unlike
	// the above it is kept with the design, for Env.Missing (see topHas, lacks).
	boundAs map[string]bool
	// design and placed, the definitions it has instances of, are for Env.Missing
	// too: a name may lead to any top (see searchTops).
	design *Design
	placed func() map[*sema.Definition]bool

	// namedFn is buildNamed, made once; hierHits counts the hierarchical
	// names bound while building that a frame cannot record, until built is
	// set, before the checks start their goroutines; while inParams,
	// paramRefs collects what the parameters of the instance being made look
	// up.
	namedFn   func(*sema.Env, *sema.Scope, []string)
	hierHits  int
	built     bool
	inParams  bool
	paramRefs map[string]defRef
	// connEnv is the environment of the instance whose ports are being
	// connected, and connHier is set when a hierarchical name was bound in it.
	connEnv  *sema.Env
	connHier bool
	// containedDefs is what contained found for each definition.
	containedDefs map[*sema.Definition]*containment
}

// Elaborate builds the instance hierarchy of comp. Problems are returned as
// diagnostics, sorted by position: those from evaluating parameters and
// generate conditions (not-constant and the like) together with the
// elaboration errors in diag.Known (unknown-module, unknown-parameter,
// recursive-instantiation, instance-limit, ...). The design holds whatever
// could be elaborated even when there are errors. If ctx is cancelled,
// elaboration stops at the next instance and the design so far is returned;
// the caller can see this from ctx.Err().
func Elaborate(ctx context.Context, comp *sema.Compilation, opts Options) (*Design, []diag.Diagnostic) {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 128
	}
	if opts.MaxInstances <= 0 {
		opts.MaxInstances = 1_000_000
	}
	if opts.MaxGenerateIters <= 0 {
		opts.MaxGenerateIters = 65536
	}
	e := &elaborator{ctx: ctx, comp: comp, model: comp.Model(), opts: opts, texts: new(sema.ParamTexts)}
	e.namedFn = e.buildNamed
	e.startCache()
	e.binds = e.bindDirectives()
	for _, b := range e.binds {
		if e.boundNames == nil {
			e.boundNames, e.boundAs = map[string]bool{}, map[string]bool{}
		}
		e.boundNames[ident.Canon(b.Inst.ModuleType)] = true
		_, known := comp.Lookup(b.Inst.ModuleType)
		for _, in := range b.Inst.Instances {
			name := ident.Canon(in.Name)
			e.boundAs[name] = e.boundAs[name] || !known
		}
	}
	e.startReuse(len(e.binds) > 0)
	d := &Design{Comp: comp}

	var tops, unrooted []*sema.Definition
	if len(opts.Tops) > 0 {
		for _, name := range opts.Tops {
			def, ok := comp.Lookup(name)
			if !ok || def.Kind == sema.DefUDP {
				e.emit(diag.Diagnostic{Code: diag.CodeUnknownTop, Clause: "", Severity: diag.Error, Message: fmt.Sprintf("top module %q is not defined", name)})
				continue
			}
			tops = append(tops, def)
		}
	} else {
		for _, def := range comp.Tops() {
			// A library module with a bare "parameter int W" is checked as it
			// stands, not elaborated. Naming it with Options.Tops still
			// elaborates it, as the caller asked.
			if e.model.NeedsOverride(def) {
				unrooted = append(unrooted, def)
			} else {
				tops = append(tops, def)
			}
		}
		if len(tops) == 0 && len(comp.Definitions()) > 0 {
			e.emit(diag.Diagnostic{Code: diag.CodeNoTop, Clause: "", Severity: diag.Warning, Message: "the design has no top-level module"})
		}
	}
	for _, def := range tops {
		if e.cancelled() {
			break
		}
		e.refPorts(def)
		top := e.instance(def, def.Name, nil, nil, nil, nil, nil, nil)
		e.topInterfacePorts(top)
		d.Tops = append(d.Tops, top)
	}
	e.standalone = true
	for _, def := range unrooted {
		if e.cancelled() {
			break
		}
		if n := e.instance(def, def.Name, nil, nil, nil, nil, nil, nil); n != nil {
			d.Unrooted = append(d.Unrooted, n)
		}
	}
	e.standalone = false
	e.commitTakeovers()
	e.applyBinds(d)
	e.built = true
	e.freeze(d, e.setHierarchy(d))
	e.ignored = e.ignoredElements(d)
	e.checkPartSelects(d)
	if e.opts.CheckAssignments {
		e.checkAssignments(d)
	}
	e.checkEnums(d)
	e.checkUpward(d)
	e.checkNestedDrivers(d)
	scopeImplicitNets(d)
	d.Count = e.count
	defer e.release(d)
	d.shared, d.replayed, d.cache, d.taken = e.shared, e.replayed, e.cache, e.taken
	return d, e.set.Sorted()
}

func (e *elaborator) cancelled() bool {
	if e.stop {
		return true
	}
	if e.ctx != nil && e.ctx.Err() != nil {
		e.stop = true
		e.events++
	}
	return e.stop
}

func (e *elaborator) errorf(code, clause string, at ast.Position, format string, args ...any) {
	e.emit(diag.Diagnostic{Code: code, Clause: clause, Severity: diag.Error, Range: at, Message: fmt.Sprintf(format, args...)})
}

// addAll records diagnostics from the semantic layer.
func (e *elaborator) addAll(ds []diag.Diagnostic) {
	for _, d := range ds {
		e.emit(d)
	}
}

// newEnv makes the evaluation environment of a node: it shares the overrides
// and the values of the enclosing generate variables, and starts with fresh
// caches, so a parameter is evaluated once per node.
func (e *elaborator) newEnv(params map[*sema.Symbol]sema.Const, vars *sema.Genvars, types map[*sema.Symbol]sema.Type) *sema.Env {
	return &sema.Env{Params: params, Genvars: vars, Types: types, MaxSteps: e.opts.MaxSteps, Texts: e.texts}
}

// reserve counts a new node against the limit. It reports false, after a
// diagnostic, once the limit is exceeded.
func (e *elaborator) reserve(at ast.Position) bool {
	e.count++
	if e.count > e.opts.MaxInstances {
		e.events++
		if !e.stop {
			e.errorf(diag.CodeInstanceLimit, "", at, "the design has more than %d instances and generate blocks", e.opts.MaxInstances)
		}
		e.stop = true
		return false
	}
	return true
}

// refPorts reports a top-level module with a ref port: a ref port is the very
// variable of the instantiating scope, and a top has none (LRM 23.3.3.3).
func (e *elaborator) refPorts(def *sema.Definition) {
	c, ok := def.Decl.(*ast.Container)
	if !ok {
		return
	}
	dir := ast.DirUnspecified
	for i := range c.Ports {
		p := &c.Ports[i]
		if p.Direction != ast.DirUnspecified {
			dir = p.Direction
		}
		if dir == ast.DirRef && !p.Explicit && p.Name != "" {
			e.errorf(diag.CodeUnconnectedRefPort, "23.3.3.3", p.Pos(), "top-level module %q has the ref port %q, which nothing can connect", def.Name, p.Name)
		}
	}
}
