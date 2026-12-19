// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 15
// The variable cb of task t1 hides the clocking block only in t1: in t2,
// "cb.x" names the clocking block, which has no signal x.
module m (input logic clk, input logic a);
  typedef struct { logic x; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  task automatic t1;
    s_t cb;
    cb.x = 1'b0;
  endtask
  task automatic t2; r = cb.x; endtask
endmodule
