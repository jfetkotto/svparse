// lrm: 14.7
// expect: error
// kind: semantic
// error-line: 12
// item names the candidate value only in the with clause of a bin (LRM
// 19.5.1.1) or an array method (LRM 7.12): elsewhere in a covergroup it is the
// clocking block item, which declares no signal nosuch.
module m (input logic clk, input logic [7:0] a);
  clocking item @(posedge clk); input a; endclocking
  covergroup cg @(posedge clk);
    coverpoint a { bins b[] = {[0:255]} with (item % 3 == 0); }
    coverpoint item.nosuch;
  endgroup
  cg g = new;
endmodule
