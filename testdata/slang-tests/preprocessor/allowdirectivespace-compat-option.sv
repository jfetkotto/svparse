
`define SET_VALUE(VALUE) value = VALUE;
`define ID(x) ` x
`define ONE 1
` ifdef ONE
	` SET_VALUE(`ID(ONE))
`	else
	` SET_VALUE(2)
`  endif
