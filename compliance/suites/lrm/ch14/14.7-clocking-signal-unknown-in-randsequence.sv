// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 15
// A production's value is a variable only in the rules that generate it (LRM
// 18.17.7): in the code block of a rule that does not, cb is the module's
// clocking block, which declares no signal nope.
typedef struct packed { logic x; logic y; } s_t;
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  initial begin
    randsequence (main)
      main : one cb ;
      one : { r = cb.nope; } ;
      s_t cb : { return '0; } ;
    endsequence
  end
endmodule
