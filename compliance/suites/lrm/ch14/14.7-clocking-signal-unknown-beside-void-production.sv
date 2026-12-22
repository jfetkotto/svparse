// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 14
// Only a production that returns a value declares a variable in the rules that
// generate it (LRM 18.17.7): cb here is void, so cb in the code block is the
// module's clocking block, which declares no signal nope.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  initial begin
    randsequence (main)
      main : cb
        { r = cb.nope; } ;
      void cb : { r = 1'b0; } ;
    endsequence
  end
endmodule
