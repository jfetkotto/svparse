// lrm: 27.4
// expect: pass
module leaf #(parameter int ID = 0) (input logic a, output logic y); assign y = a; endmodule
module top;
  logic [3:0] a, y;
  for (genvar i = 0; i < 4; i++) begin : g
    leaf #(.ID(i)) u (.a(a[i]), .y(y[i]));
  end
endmodule
