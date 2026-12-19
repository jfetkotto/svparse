// lrm: 14.16
// expect: error
// kind: semantic
// error-line: 15
// Task t1's variable cb hides the clocking block, so its blocking assignment
// is to a struct member; t2's is a blocking drive of the clockvar.
module m (input logic clk);
  typedef struct { logic a; } s_t;
  logic a;
  clocking cb @(posedge clk); output a; endclocking
  task automatic t1;
    s_t cb;
    cb.a = 1'b0;
  endtask
  task automatic t2; cb.a = 1'b1; endtask
endmodule
