package parser

import (
	"fmt"
	"strings"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// parseGateInstantiation parses a built-in gate or switch instantiation (LRM
// 28.3), the cursor on the gate keyword:
//
//	gate [(strength)] [#delay] [name] [range] (terminals) {, ...} ;
//
// LRM 28.3 writes the strength before the delay; the two are accepted in
// either order. The strength is told apart from an unnamed instance's
// terminal list by its first token, which must be a strength keyword.
func (p *parser) parseGateInstantiation() ([]ast.Decl, bool) {
	start := p.pos
	n := &ast.GateInstantiation{Gate: p.advance().Text}
	for i := 0; i < 2; i++ {
		switch tok := p.peek(); {
		case tok.Kind == token.KindLParen && n.DriveStrength == nil && p.atStrength():
			kind := driveStrength
			if n.Gate == "pullup" || n.Gate == "pulldown" {
				kind = pullStrength
			}
			n.DriveStrength = p.parseStrength(kind)
		case tok.Kind == token.KindHash && n.Delay == nil:
			n.Delay = p.parseDelay3()
		}
	}
	for {
		inst, ok := p.parseGateInstance()
		if !ok {
			p.skipHeaderToSemiStrict("28.3")
			n.Position = p.spanFrom(start)
			return []ast.Decl{n}, true
		}
		n.Instances = append(n.Instances, inst)
		if p.peek().Kind != token.KindComma {
			break
		}
		p.advance()
	}
	p.expectHeaderSemi("28.3")
	n.Position = p.spanFrom(start)
	return []ast.Decl{n}, true
}

// atStrength reports whether the "(" under the cursor opens a drive or charge
// strength rather than a terminal list.
func (p *parser) atStrength() bool {
	next := p.peekAt(1)
	return next.Kind == token.KindKeyword && strengthKeywords[next.Text]
}

// parseGateInstance parses "[name [range]] ( terminals )".
func (p *parser) parseGateInstance() (ast.GateInstance, bool) {
	var inst ast.GateInstance
	tok := p.peek()
	if tok.Kind == token.KindIdent {
		p.advance()
		inst.Name = tok.Text
		inst.UnpackedDims = p.parseDims()
	}
	open := p.peek()
	inst.Position = p.namePosition(tok)
	if inst.Name == "" {
		inst.Position = p.namePosition(open)
	}
	if open.Kind != token.KindLParen {
		p.errorf(open, "28.3", "expected '(' to start the gate terminals, found %s", describeTok(open))
		return inst, false
	}
	inst.Terminals = p.splitExprs(p.parenGroup())
	return inst, true
}

// udpBoundaryKeywords start a new top-level unit, so an unterminated UDP ends
// before them rather than swallowing the unit.
var udpBoundaryKeywords = map[string]bool{
	"module": true, "macromodule": true, "interface": true, "program": true,
	"package": true, "class": true, "primitive": true,
}

// parseUDP parses a user-defined primitive (LRM 29.3), the cursor on
// "primitive":
//
//	primitive name (ports); {port and reg declarations} [initial ...] table ... endtable endprimitive
func (p *parser) parseUDP() (ast.Decl, bool) {
	p.advance() // "primitive"
	nameTok, ok := p.expectIdent("29.3")
	if !ok {
		return nil, false
	}
	u := &ast.UDP{Name: nameTok.Text}
	u.Position = p.namePosition(nameTok)
	if p.peek().Kind != token.KindLParen {
		p.errorf(p.peek(), "29.3", "expected '(' to start the primitive's ports, found %s", describeTok(p.peek()))
	}
	open := p.pos
	if p.peekAt(1).Kind == token.KindDotStar && p.peekAt(2).Kind == token.KindRParen {
		// "primitive p(.*);" takes its ports from the declarations in its body
		// (LRM A.5.1, udp_declaration).
		p.advance()
		p.advance()
		p.advance()
		u.WildcardPorts = true
	} else {
		u.Ports = p.parsePortList()
	}
	if p.pos >= 2 && p.pos > open && p.toks[p.pos-2].Kind == token.KindComma {
		p.errorf(p.toks[p.pos-2], "29.3", "empty entry in the primitive's ports")
	}
	p.expectHeaderSemi("29.3")
	// A port of a primitive has no type to name (LRM 29.3).
	for _, port := range u.Ports {
		if port.Type.Name != "" && port.Type.Name != "reg" {
			var at preprocessor.Token
			at.File, at.Line, at.Character = port.File, port.Line, port.Character
			p.errorf(at, "29.3", "expected ',' or ')' in the primitive's ports")
			break
		}
	}

	var body []ast.Decl
	tables := 0
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "29.3", "unexpected end of file, expected endprimitive")
			break
		}
		if tok.Kind == token.KindKeyword {
			if tok.Text == "endprimitive" {
				if tables == 0 {
					p.errorf(tok, "29.3", "expected a table before endprimitive")
				}
				u.EndLine, u.EndCharacter = tok.Line, tok.Character
				p.advance()
				p.skipEndLabel(u.Name)
				break
			}
			if tok.Text == "table" {
				if tables++; tables > 1 {
					p.errorf(tok, "29.3", "a primitive has one table")
				}
				p.parseUDPTable(u)
				continue
			}
			if isEndKeyword(tok.Text) || udpBoundaryKeywords[tok.Text] || outsideBrackets[tok.Text] && tok.Text != "endconfig" && tok.Text != "endprimitive" {
				p.errorf(tok, "29.3", "expected endprimitive, found %s", tok.Text)
				break
			}
		}
		if tok.Kind == token.KindSemi {
			p.errorf(tok, "29.3", "expected a port declaration, initial or table, found ';'")
			p.advance()
			continue
		}
		before := p.pos
		decls, ok := p.parseDecl()
		if ok {
			for _, d := range decls {
				if pd, isPort := d.(*ast.PortDecl); isPort && pd.Type.Name != "" && pd.Type.Name != "reg" {
					p.errorf(tok, "29.3", "expected ',' or ';' in the primitive's port declaration")
					break
				}
			}
			body = append(body, decls...)
			continue
		}
		p.errorf(tok, "29.3", "unexpected token %q, skipping to the next declaration", tok.Text)
		if p.pos == before {
			p.recover()
		}
	}
	if u.WildcardPorts {
		u.Body = p.portsFromBody(u, body)
	} else {
		u.Body = p.mergeNonANSIPortDecls(u.Ports, body)
	}
	return u, true
}

// parseUDPTable parses "table row; ... endtable" into u.Rows, the cursor on
// "table". A row that is not "inputs : [current :] next" is reported and
// dropped.
func (p *parser) parseUDPTable(u *ast.UDP) {
	p.advance() // "table"
	for {
		tok := p.peek()
		if tok.Kind == token.KindEOF {
			p.errorf(tok, "29.3", "unexpected end of file, expected endtable")
			return
		}
		if tok.Kind == token.KindKeyword {
			if tok.Text == "endtable" {
				p.advance()
				return
			}
			if isEndKeyword(tok.Text) || outsideBrackets[tok.Text] {
				p.errorf(tok, "29.3", "expected endtable, found %s", tok.Text)
				return
			}
		}
		start := p.pos
		for k := p.peek().Kind; k != token.KindSemi && k != token.KindEOF; k = p.peek().Kind {
			if t := p.peek(); t.Kind == token.KindKeyword && (t.Text == "endtable" || isEndKeyword(t.Text) || outsideBrackets[t.Text]) {
				break
			}
			p.advance()
		}
		row, ok := p.udpRow(p.toks[start:p.pos])
		if ok {
			if why := badUDPRow(row, len(u.Rows) > 0, u.Sequential); why != "" {
				clause := "29.3"
				if strings.Contains(why, "edge") {
					clause = "29.6"
				}
				p.errorf(tok, clause, "%s", why)
			}
			u.Rows = append(u.Rows, row)
			if row.Current != "" {
				u.Sequential = true
			}
		} else {
			p.errorf(tok, "29.3", "expected a table row \"inputs : [current :] next\"")
		}
		if p.peek().Kind == token.KindSemi {
			p.advance()
		} else if ok {
			p.errorf(p.peek(), "29.3", "expected ';' after a table row")
		}
		if p.pos == start {
			p.advance() // never stand still
		}
	}
}

// udpRow reads one table row from its tokens (without the ';'). Symbols are
// single characters or a parenthesised edge, and the lexer may have joined
// adjacent ones ("01", "?0"), so the fields are read from the token text.
func (p *parser) udpRow(toks []preprocessor.Token) (ast.UDPRow, bool) {
	var row ast.UDPRow
	if len(toks) == 0 {
		return row, false
	}
	row.Position = p.tokensSpan(toks)
	var fields []string
	var cur strings.Builder
	for _, t := range toks {
		if t.Kind == token.KindColon {
			fields = append(fields, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteString(t.Text)
	}
	fields = append(fields, cur.String())
	if len(fields) < 2 || len(fields) > 3 || fields[0] == "" || len(fields) == 3 && fields[1] == "" {
		return row, false
	}
	row.Inputs = udpSymbols(fields[0])
	row.Next = fields[len(fields)-1]
	if len(fields) == 3 {
		row.Current = fields[1]
	}
	return row, row.Next != ""
}

// The symbols of a table (LRM 29.3.4): a level an input or the current state
// may have, the shorthands for an edge, and what the output may become.
const (
	udpLevels  = "01xX?bB"
	udpEdges   = "rRfFpPnN*"
	udpOutputs = "01xX"
)

// badUDPRow says what is wrong with a row's symbols, or "". Rows after the
// first must be of the same kind as it (LRM 29.5, 29.6).
func badUDPRow(row ast.UDPRow, after, sequential bool) string {
	is := func(s, set string) bool { return len(s) == 1 && strings.Contains(set, s) }
	seq := row.Current != ""
	if after && seq != sequential {
		return "every row of a table has the same number of fields"
	}
	edges := 0
	for _, in := range row.Inputs {
		switch {
		case is(in, udpLevels):
		case is(in, udpEdges):
			edges++
		case len(in) == 4 && in[0] == '(' && in[3] == ')' && is(in[1:2], udpLevels) && is(in[2:3], udpLevels):
			edges++
		default:
			return fmt.Sprintf("%q is not a table symbol", in)
		}
	}
	switch {
	case edges > 1:
		return "a row has at most one edge"
	case edges == 1 && !seq:
		return "only a sequential table has edges"
	case seq && !is(row.Current, udpLevels):
		return fmt.Sprintf("%q is not a current state", row.Current)
	case !is(row.Next, udpOutputs) && !(seq && row.Next == "-"):
		return fmt.Sprintf("%q is not an output symbol", row.Next)
	}
	return ""
}

// udpSymbols splits "01?(01)" into ["0" "1" "?" "(01)"].
func udpSymbols(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		if s[i] == '(' {
			j := strings.IndexByte(s[i:], ')')
			if j < 0 {
				j = len(s) - i - 1
			}
			out = append(out, s[i:i+j+1])
			i += j + 1
			continue
		}
		out = append(out, s[i:i+1])
		i++
	}
	return out
}

// portsFromBody makes the ports of "primitive p(.*);" out of the port
// declarations of its body, in the order written, and returns the rest of the
// body (LRM A.5.1). When an extern declaration names the primitive, its list
// is the one that counts, which sema.Compilation.UDPPorts applies.
func (p *parser) portsFromBody(u *ast.UDP, body []ast.Decl) []ast.Decl {
	var rest []ast.Decl
	for _, d := range body {
		pd, ok := d.(*ast.PortDecl)
		if !ok {
			rest = append(rest, d)
			continue
		}
		port := ast.Port{NetType: pd.NetType, Direction: pd.Direction, Var: pd.Var, Type: pd.Type, Name: pd.Name,
			UnpackedDims: pd.UnpackedDims, DefaultExpr: pd.DefaultExpr, FromBody: true}
		port.Position = pd.Position
		u.Ports = append(u.Ports, port)
	}
	return rest
}
