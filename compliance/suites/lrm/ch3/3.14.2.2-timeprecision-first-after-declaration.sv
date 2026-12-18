// lrm: 3.14.2.2
// expect: error
// kind: semantic
// error-line: 10
// The first timeprecision of an element comes before the other items, even when
// a timeunit already did.
module m;
  timeunit 1ns;
  logic f;
  timeprecision 1ps;
endmodule
