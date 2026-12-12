// lrm: 5.6.4 22.5.1
// expect: error
// kind: syntax
// error-line: 6
module m;
  logic [`NO_SUCH_MACRO:0] v;
endmodule
