// lrm: 14.7 23.9
// expect: pass
// A clocking block is local to the module that declares it: another module's
// variable of the same name is a variable there.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  initial $display(cb.a);
endmodule
module n;
  typedef struct { logic x; } s_t;
  s_t cb;
  initial cb.x = 1'b1;
endmodule
