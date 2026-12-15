// lrm: 22.4
// expect: error
// kind: syntax
// error-line: 6
`define F "no_such_file_anywhere.svh"
`include `F
module m; endmodule
