// lrm: 3.14.2
// expect: pass
module m;
  timeunit 1ns;
  timeprecision 100ps;
  logic a;
  initial #2.5 a = 1;
endmodule
