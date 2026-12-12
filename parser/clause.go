package parser

// endClause is the LRM clause describing the construct that end closes, for a
// diagnostic from code shared by several constructs.
func endClause(end string) string {
	switch end {
	case "endmodule":
		return "23.2"
	case "endinterface":
		return "25.3"
	case "endprogram":
		return "24.3"
	case "endpackage":
		return "26.2"
	case "endclass":
		return "8.3"
	case "endchecker":
		return "17.2"
	case "endfunction":
		return "13.4"
	case "endtask":
		return "13.3"
	case "endproperty":
		return "16.12"
	case "endsequence":
		return "16.8"
	case "endgroup":
		return "19.3"
	case "endclocking":
		return "14.3"
	case "endconfig":
		return "33.4"
	case "endprimitive":
		return "29.3"
	case "endtable":
		return "29.3"
	case "endspecify":
		return "30.3"
	case "endgenerate":
		return "27.3"
	case "endcase":
		return "12.5"
	case "join", "join_any", "join_none":
		return "9.3.2"
	case "end":
		return "9.3.1"
	}
	return "A.1"
}
