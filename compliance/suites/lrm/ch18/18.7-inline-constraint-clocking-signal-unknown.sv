// lrm: 14.7 18.7
// expect: error
// kind: semantic
// error-line: 14
// A name the object's class does not declare is looked up where randomize()
// is called: cb is then the module's clocking block, which has no signal
// nosuch.
module m (input logic clk, input logic a);
  clocking cb @(posedge clk); input a; endclocking
  class C; rand logic y; endclass
  C c;
  logic ok;
  initial begin
    c = new; ok = c.randomize() with { y == cb.nosuch; };
  end
endmodule
