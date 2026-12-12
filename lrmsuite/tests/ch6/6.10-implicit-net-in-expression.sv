// lrm: 6.10
// expect: error
// kind: semantic
// error-line: 8
// A name that is only read is not declared implicitly.
module m;
  wire y;
  assign y = undeclared_net;
endmodule
