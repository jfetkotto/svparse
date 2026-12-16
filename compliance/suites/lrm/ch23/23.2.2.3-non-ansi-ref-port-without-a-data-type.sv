// lrm: 23.2.2.3
// expect: error
// kind: syntax
// error-line: 7
// A ref declaration takes a data type or var: ref_declaration has no implicit type.
module m(a);
  ref a;
  logic [3:0] a;
endmodule

module top;
  logic [3:0] x;
  m u(x);
endmodule
