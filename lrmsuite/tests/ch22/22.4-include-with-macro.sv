// lrm: 22.4
// expect: error
// kind: syntax
`define F "no_such_file_anywhere.svh"
`include `F
module m; endmodule
