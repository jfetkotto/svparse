// lrm: 6.5 23.3.3.2
// expect: error
// kind: semantic
// error-line: 11
module top;
  logic v;
  module n(output logic o);
    assign o = 1;
  endmodule
  n u(v);
  assign v = 1;
endmodule
