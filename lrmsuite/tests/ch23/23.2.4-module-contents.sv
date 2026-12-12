// lrm: 23.2.4
// expect: pass
module m (input logic clk);
  parameter P = 1;
  localparam L = 2;
  wire w;
  logic v;
  assign w = v;
  initial v = 0;
  always @(posedge clk) v <= ~v;
  genvar g;
  for (g = 0; g < 2; g++) begin : gen end
  task t; endtask
  function void f; endfunction
  typedef int myint;
  class C; endclass
  covergroup cg; endgroup
  sequence s; v; endsequence
  property p; v; endproperty
  specify endspecify
  generate endgenerate
  import "DPI-C" function void c();
  clocking cb @(posedge clk); endclocking
  default disable iff 1'b0;
  let l = 1;
  bind m m2 u2 ();
endmodule
module m2; endmodule
