package preprocessor

// Nettype is the setting of `default_nettype (LRM 22.8).
type Nettype uint8

// nettypes are the words the directive takes, by Nettype.
var nettypes = [...]string{"", "none", "wire", "tri", "tri0", "tri1", "wand", "triand", "wor", "trior", "trireg", "uwire"}

// String is the word the directive was given, or "" if there was none.
func (n Nettype) String() string {
	if int(n) < len(nettypes) {
		return nettypes[n]
	}
	return ""
}

// trackNettype follows `default_nettype and `resetall, which undoes it.
func (p *preprocessor) trackNettype(tok Token, args []Token) {
	switch tok.Text {
	case "resetall":
		p.nettype = 0
	case "default_nettype":
		if len(args) != 1 {
			return
		}
		for i := 1; i < len(nettypes); i++ {
			if args[0].Text == nettypes[i] {
				p.nettype = Nettype(i)
			}
		}
	}
}
