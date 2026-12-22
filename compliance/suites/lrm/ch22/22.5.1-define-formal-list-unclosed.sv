// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 8
// A formal argument list needs its closing parenthesis (Syntax 22-2). What
// follows the directive is still read.
`define TWICE(x) (2 * (x))
`define ADD(a, b
module m;
  localparam int N = `TWICE(3);
  if (N != 6) $error("N is %0d", N);
endmodule
