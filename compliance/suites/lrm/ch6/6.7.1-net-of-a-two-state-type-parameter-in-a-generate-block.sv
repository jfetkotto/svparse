// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 9
// All param_assignments in a generate block become localparam declarations (6.20.1).
module m;
  if (1) begin : g
    parameter type G = bit;
    wire G [1:0] w;
  end
endmodule
