// lrm: 22.5.1
// expect: pass
// An actual argument to a macro may contain a use of that macro; only an
// expansion that contains itself is recursive.
`define TWICE(x) ((x) * 2)
module m;
  localparam int A = `TWICE(`TWICE(3));
  if (A != 12) $error("A is %0d", A);
endmodule
