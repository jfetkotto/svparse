// lrm: 23.2.2.3
// expect: error
// kind: semantic
// error-line: 6
// A ref port is a variable; it cannot have a net type.
module m (ref wire a);
endmodule
module top;
  logic x;
  m u (.a(x));
endmodule
