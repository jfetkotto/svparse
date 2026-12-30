package sema

import (
	"strconv"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// udpRules checks a primitive declaration against LRM chapter 29: the output
// is the first port and the only one, ports are scalar inputs, every table row
// has a field for each input (and a current state for a sequential one), no
// two rows disagree, and the initial value is 0, 1 or x.
func (c *nameChecker) udpRules(n *ast.UDP) {
	if c.suppress > 0 {
		return
	}
	add := func(clause string, at ast.Position, msg string) {
		c.set.Add(diag.Diagnostic{Code: diag.CodeInvalidType, Clause: clause, Severity: diag.Error, Range: at, Message: msg})
	}
	inputs, outputs := 0, 0
	seqOutput := false
	if ex := c.m.comp.index().externs[key(n.Name)]; n.WildcardPorts && (ex == nil || ex.Kind != "primitive") {
		c.set.Add(diag.Diagnostic{Code: diag.CodeUndeclared, Clause: "23.5", Severity: diag.Error, Range: n.Pos(),
			Message: "primitive " + n.Name + " takes its ports from an extern declaration with (.*), and none is declared"})
		return // without its ports the rows cannot be checked
	}
	ports := c.m.comp.UDPPorts(n)
	for i := range ports {
		p := &ports[i]
		switch p.Direction {
		case ast.DirOutput:
			outputs++
			if i != 0 {
				add("29.3", p.Pos(), "the output of a primitive is its first port")
			}
			seqOutput = p.Type.Name == "reg"
		case ast.DirInput, "":
			inputs++
		case ast.DirInout:
			add("29.3", p.Pos(), "a primitive has inputs and one output, not an inout")
		}
		if len(p.Type.PackedDims) > 0 {
			add("29.3", p.Pos(), "a primitive port is a scalar")
		}
	}
	if outputs > 1 {
		add("29.3", n.Pos(), "a primitive has one output")
	}
	for _, d := range n.Body {
		if v, ok := d.(*ast.Variable); ok && v.Type.Name == "reg" {
			seqOutput = true // "output q; reg q;"
		}
	}
	for _, d := range n.Body {
		if in, ok := d.(*ast.Initial); ok {
			if !seqOutput && !n.Sequential {
				add("29.3.3", in.Pos(), "only a sequential primitive has an initial value")
			}
			if a, ok := in.Body.(*ast.Assign); ok {
				if lit, ok := a.RHS.(*ast.Literal); ok && !validUDPInitial(lit.Text) {
					add("29.3.3", lit.Pos(), "the initial value of a primitive is 0, 1 or x")
				}
			}
		}
	}
	overlaps := udpOverlapCheck{
		remaining: 1 << 24,
		groups:    make(map[udpOverlapKey]*udpOverlapGroup),
		// Direct coverage covers the input counts a tool must support
		// (LRM 29.3.2). Small tables need only a few trie nodes.
		dense: inputs <= 10 && len(n.Rows) > 256,
	}
	for i := range n.Rows {
		r := &n.Rows[i]
		if len(r.Inputs) != inputs {
			add("29.3.4", r.Pos(), "a table row has "+strconv.Itoa(inputs)+" input field(s), not "+strconv.Itoa(len(r.Inputs))+"")
			continue
		}
		if seqOutput && r.Current == "" {
			add("29.3.4", r.Pos(), "a sequential primitive row has a current state field")
		}
		if !seqOutput && r.Current != "" {
			add("29.3", r.Pos(), "a combinational primitive row has no current state field")
		}
		if overlaps.remaining > 0 {
			conflict := overlaps.add(r)
			if conflict {
				add("29.3.4", r.Pos(), "this row and an earlier one have overlapping inputs but different outputs")
			}
			if overlaps.remaining <= 0 {
				c.set.Add(diag.Diagnostic{Code: diag.CodeUDPOverlapLimit, Severity: diag.Error, Range: r.Pos(),
					Message: "primitive table overlap checking exceeded its work limit"})
			}
		}
	}
}

const udpAnyLevel = 0b111

// udpLevel returns the supported input levels. High impedance on a UDP input
// is represented by x (LRM 29.3.5, 29.3.6).
func udpLevel(symbol string) uint8 {
	switch symbol {
	case "0":
		return 1
	case "1":
		return 2
	case "x", "X":
		return 4
	case "b", "B":
		return 3
	case "?":
		return udpAnyLevel
	default:
		return 0
	}
}

// udpTransition expands an edge into a mask of actual changes (LRM 29.3.6).
func udpTransition(symbol string) byte {
	switch symbol {
	case "r", "R":
		symbol = "(01)"
	case "f", "F":
		symbol = "(10)"
	case "*":
		symbol = "(??)"
	case "p", "P":
		return 1<<1 | 1<<2 | 1<<7 // 01, 0x, x1
	case "n", "N":
		return 1<<3 | 1<<5 | 1<<6 // 10, 1x, x0
	}
	if len(symbol) != 4 || symbol[0] != '(' || symbol[3] != ')' {
		return 0
	}
	from, to := udpLevel(symbol[1:2]), udpLevel(symbol[2:3])
	var mask byte
	for i := range 3 {
		for j := range 3 {
			if i != j && from&(1<<i) != 0 && to&(1<<j) != 0 {
				mask |= 1 << (3*i + j)
			}
		}
	}
	return mask
}

type udpOverlapKey struct {
	edge       int
	sequential bool
	state      int
}

type udpOverlapNode struct {
	outputs  uint8 // outputs below this prefix
	children []udpOverlapBranch
}

type udpOverlapBranch struct {
	mask byte
	node *udpOverlapNode
}

type udpOverlapGroup struct {
	root udpOverlapNode
	// Each output has a union of the masks at every input. A disjoint
	// column rules out that output even below a long wildcard prefix.
	columns [3][]byte
}

func (g *udpOverlapGroup) possibleOutputs(fields []byte, output uint8) uint8 {
	var possible uint8
	for i, columns := range g.columns {
		if columns == nil || output == 1<<i {
			continue
		}
		compatible := true
		for j, mask := range fields {
			if columns[j]&mask == 0 {
				compatible = false
				break
			}
		}
		if compatible {
			possible |= 1 << i
		}
	}
	return possible
}

func (g *udpOverlapGroup) insert(fields []byte, output uint8) {
	for i := range g.columns {
		if output == 1<<i {
			if g.columns[i] == nil {
				g.columns[i] = make([]byte, len(fields))
			}
			for j, mask := range fields {
				g.columns[i][j] |= mask
			}
			break
		}
	}
	g.root.insert(fields, output)
}

// udpCoverage stores concrete input combinations for one edge and current
// state. Up to three inputs fit in a word: even with one edge there are at
// most 6*3*3 combinations. The other inputs select the word.
type udpCoverage struct {
	radices [10]int
	words   [][3]uint64 // one bitset for each output
}

func newUDPCoverage(inputs, edge int) *udpCoverage {
	c := &udpCoverage{}
	words := 1
	for i := range inputs {
		c.radices[i] = 3
		if i == edge {
			c.radices[i] = 6
		}
		if i >= 3 {
			words *= c.radices[i]
		}
	}
	c.words = make([][3]uint64, words)
	return c
}

func (c *udpCoverage) add(fields []byte, edge int, output uint8) bool {
	if edge >= 0 {
		// Pack the six off-diagonal transitions into consecutive bits.
		var packed [10]byte
		copy(packed[:], fields)
		m := packed[edge]
		packed[edge] = m>>1&7 | m>>2&56
		fields = packed[:len(fields)]
	}
	var word uint64 = 1
	stride := 1
	low := min(3, len(fields))
	for i, mask := range fields[:low] {
		var next uint64
		for j := range c.radices[i] {
			if mask&(1<<j) != 0 {
				next |= word << (j * stride)
			}
		}
		stride *= c.radices[i]
		word = next
	}

	conflict := false
	var visit func(int, int)
	visit = func(i, index int) {
		if i == len(fields) {
			for j := range c.words[index] {
				if output == 1<<j {
					c.words[index][j] |= word
				} else if c.words[index][j]&word != 0 {
					conflict = true
				}
			}
			return
		}
		for j := range c.radices[i] {
			if fields[i]&(1<<j) != 0 {
				visit(i+1, index*c.radices[i]+j)
			}
		}
	}
	visit(low, 0)
	return conflict
}

type udpOverlapCheck struct {
	remaining int
	groups    map[udpOverlapKey]*udpOverlapGroup
	dense     bool
	coverage  map[udpOverlapKey]*udpCoverage
}

// intersects examines only compatible prefixes and skips subtrees whose
// outputs all agree. A shared work budget bounds searches through wildcards.
func (c *udpOverlapCheck) intersects(root *udpOverlapNode, fields []byte, possible uint8) bool {
	type visit struct {
		node  *udpOverlapNode
		depth int
	}
	if root.outputs&possible == 0 {
		return false
	}
	pending := []visit{{root, 0}}
	for len(pending) != 0 {
		last := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if last.depth == len(fields) {
			return true
		}
		c.remaining -= len(last.node.children)
		if c.remaining <= 0 {
			return false
		}
		for _, branch := range last.node.children {
			if branch.mask&fields[last.depth] != 0 && branch.node.outputs&possible != 0 {
				pending = append(pending, visit{branch.node, last.depth + 1})
			}
		}
	}
	return false
}

func (n *udpOverlapNode) insert(fields []byte, output uint8) {
	n.outputs |= output
	for _, mask := range fields {
		var child *udpOverlapNode
		for _, branch := range n.children {
			if branch.mask == mask {
				child = branch.node
				break
			}
		}
		if child == nil {
			child = &udpOverlapNode{}
			n.children = append(n.children, udpOverlapBranch{mask, child})
		}
		child.outputs |= output
		n = child
	}
}

// add compares rows for the same changed input and current state. Different
// changed inputs are separate events (LRM 29.6). Level-sensitive rows also
// form a separate group since they take precedence over edges (LRM 29.9).
func (c *udpOverlapCheck) add(r *ast.UDPRow) bool {
	key := udpOverlapKey{edge: -1, sequential: r.Current != ""}
	fields := make([]byte, len(r.Inputs))
	for i, symbol := range r.Inputs {
		if fields[i] = udpLevel(symbol); fields[i] != 0 {
			continue
		}
		if key.edge >= 0 {
			return false
		}
		key.edge, fields[i] = i, udpTransition(symbol)
		if fields[i] == 0 {
			return false
		}
	}
	states := udpLevel(r.Current)
	if !key.sequential {
		states = 1
	}
	conflict := false
	for state := range 3 {
		if states&(1<<state) == 0 {
			continue
		}
		key.state = state
		output := udpLevel(r.Next)
		if r.Next == "-" && key.sequential {
			output = 1 << state
		}
		switch output {
		case 1, 2, 4:
		default:
			continue
		}
		if c.dense {
			if c.coverage == nil {
				c.coverage = make(map[udpOverlapKey]*udpCoverage)
			}
			coverage := c.coverage[key]
			if coverage == nil {
				coverage = newUDPCoverage(len(fields), key.edge)
				c.coverage[key] = coverage
			}
			conflict = coverage.add(fields, key.edge, output) || conflict
			continue
		}
		group := c.groups[key]
		if group == nil {
			group = &udpOverlapGroup{}
			c.groups[key] = group
		}
		if !conflict {
			conflict = c.intersects(&group.root, fields, group.possibleOutputs(fields, output))
			if c.remaining <= 0 {
				return conflict
			}
		}
		group.insert(fields, output)
	}
	return conflict
}

func validUDPInitial(t string) bool {
	switch strings.ToLower(t) {
	case "0", "1", "x", "1'b0", "1'b1", "1'bx", "1'b x":
		return true
	}
	return false
}
