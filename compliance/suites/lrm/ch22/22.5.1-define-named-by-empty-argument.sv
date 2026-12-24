// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7 10
// The name of the nested definition is the formal, replaced by nothing: a
// definition needs a name (Syntax 22-2).
`define DEF(NAME) `define NAME \
  localparam int a = 1;
module top;
  `DEF()
  if (a != 1) $error("a is %0d", a);
endmodule
