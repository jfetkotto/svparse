// lrm: A.4.1.1
// expect: pass
// A module instance takes parameter values by order or name and ports by
// order, name, .name or .*.
module sub #(parameter int P = 1) (input a, output b); endmodule
module top;
  logic a;
  wire b;
  sub u1 (a, b);
  sub #(2) u2 (a, b);
  sub #(.P(3)) u3 (.a, .b);
  sub u4 (.*);
  sub u5 [1:0] (a, b), u6 (a, b);
  (* attr *) sub u9 (.a(a), .b());
endmodule
