// lrm: A.4.1.4
// expect: pass
// A checker instance connects its formals by order or name.
checker chk (logic a, b = 1'b1); endchecker
module top;
  logic a;
  chk c1 (a);
  chk c2 (.a(a), .b(1'b0));
endmodule
