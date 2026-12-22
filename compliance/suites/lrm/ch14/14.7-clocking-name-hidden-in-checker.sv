// lrm: 14.7 23.9
// expect: pass
// A checker's variable or formal argument named like the clocking block of the
// module around it hides that block inside the checker.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  checker c1 (logic e);
    s_t cb;
    always_ff @(posedge clk) cb.x <= e;
  endchecker
  checker c2 (s_t cb);
    logic r;
    always_ff @(posedge clk) r <= cb.x;
  endchecker
  s_t v;
  c1 u1 (a);
  c2 u2 (v);
  initial $display(cb.a);
endmodule
