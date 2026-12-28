// lrm: 6.5 23.3.3.2 27.4 27.5
// expect: pass
module top #(int P = 0);
  logic v, w;
  logic [3:0] e;
  module n(output logic o);
    assign o = 1;
  endmodule
  for (genvar g = 0; g < P - 1; g++) begin
    n u(v);
  end
  assign v = 1;
  if (P == 0) begin
    n u(w);
    assign w = 1;
  end
  n u(e[P]);
  assign e[0] = 1;
endmodule
module tb;
  top #(1) t();
endmodule
