// lrm: 23.5 6.20.1 6.20.4
// expect: error
// kind: semantic
// error-line: 10
extern module d #(parameter int A = 1)();
module d(.*);
  parameter int B = 2;
endmodule
module top;
  d #(.B(3)) u();
endmodule
