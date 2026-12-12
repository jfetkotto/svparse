// lrm: 23.2.3 23.10
// expect: pass
module m #(parameter int W = 8, parameter type T = logic, parameter bit [3:0] M = 4'hF,
           int X = 1, localparam int L = W * 2) (input T [W-1:0] a);
  parameter int Q = 3;
  localparam int Z = Q + 1;
endmodule
