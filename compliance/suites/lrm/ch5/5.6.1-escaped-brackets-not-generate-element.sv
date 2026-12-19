// lrm: 5.6.1 23.8
// expect: error
// kind: semantic
// error-line: 12
// "\g[1] " is one identifier whose characters are g[1]; it does not name
// iteration 1 of the generate loop g.
module top;
  for (genvar i = 0; i < 2; i++) begin : g
    logic x;
  end
  logic y;
  assign y = \g[1] .x;
endmodule
