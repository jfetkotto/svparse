// lrm: 14.7
// expect: pass
// The connections of a bound instance are resolved in the target scope (LRM
// 23.11): there cb is the target's struct variable, not the clocking block of
// the module that holds the bind.
typedef struct packed { logic x; logic y; } s_t;
module tgt;
  s_t cb;
  initial cb = '0;
endmodule
module chk (input logic x);
endmodule
module top (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  tgt t ();
  bind tgt chk u (.x(cb.x));
  initial $display(cb.a);
endmodule
