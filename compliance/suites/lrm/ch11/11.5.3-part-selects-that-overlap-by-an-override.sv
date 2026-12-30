// lrm: 11.5.3 6.5 23.10
// expect: error
// kind: semantic
// error-line: 8
// e[4:0] and e[7:4] have e[4] in common.
module m #(parameter int W = 4) (output logic [7:0] e);
  assign e[W-1:0] = '0;
  assign e[7:4] = '1;
endmodule
module top (output logic [7:0] a, b);
  m t (.e(a));
  m #(.W(5)) u (.e(b));
endmodule
