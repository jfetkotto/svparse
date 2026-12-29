// lrm: 10.4
// expect: error
// kind: semantic
// error-line: 10
interface t;
  int x;
endinterface
module top;
  t u();
  assign top.u = 1;
endmodule
