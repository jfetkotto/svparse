// lrm: 18.17.7
// expect: pass
// Within a rule, a variable is implicitly declared for each production of the
// rule that returns a value: in the code blocks of rules that generate cb, cb
// is that value, a struct, not the module's clocking block. A production that
// appears twice in a rule is an array of its values.
typedef struct packed { logic x; logic y; } s_t;
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  initial begin
    randsequence (main)
      main : one two ;
      one : cb { r = cb.x; } ;
      two : cb cb { r = cb[1].y ^ cb[2].x; } ;
      s_t cb : { return '0; } ;
    endsequence
  end
endmodule
