// lrm: 14.7 23.9
// expect: error
// kind: semantic
// error-line: 17
// The variable cb of a generate block in a checker hides the module's clocking
// block only inside that block: beside it, "cb.nosuch" names the clocking
// block, which has no such signal.
typedef struct packed { logic x; } s_t;
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  checker c1 (logic e);
    logic r1, r2;
    if (1) begin : g
      s_t cb;
      always_ff @(posedge e) r1 <= cb.x;
    end
    always_ff @(posedge e) r2 <= cb.nosuch;
  endchecker
  c1 u (clk);
endmodule
