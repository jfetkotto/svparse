// lrm: 23.5 6.5
// expect: error
// kind: semantic
// error-line: 12
extern module d(output logic a);
module d(.*);
  assign a = 1;
endmodule
module top;
  logic p;
  d u(p);
  assign p = 1;
endmodule
