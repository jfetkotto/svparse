// lrm: 23.3.2.4
// expect: pass
module sub (input a, output b); endmodule
module top; logic a, c; sub u (.*, .b(c)); endmodule
