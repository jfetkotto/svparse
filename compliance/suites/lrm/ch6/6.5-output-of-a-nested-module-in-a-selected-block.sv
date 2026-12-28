// lrm: 6.5 23.3.3.2 27.5
// expect: error
// kind: semantic
// error-line: 12
module top #(int P = 0);
  logic v;
  module n(output logic o);
    assign o = 1;
  endmodule
  if (P) begin
    n u(v);
    assign v = 1;
  end
endmodule
module tb;
  top #(1) t();
endmodule
