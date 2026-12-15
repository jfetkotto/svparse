// lrm: 7.4.3 7.6
// expect: error
// kind: semantic
// error-line: 9
// A memory is not a vector; selecting no word is an error.
module m;
  logic [7:0] mem [4];
  logic [31:0] v;
  initial v = mem;
endmodule
