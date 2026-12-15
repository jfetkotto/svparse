// lrm: 3.14.2.2
// expect: error
// kind: semantic
// error-line: 9
// A repeated timeunit shall match the previous declaration.
module m;
  timeunit 1ns;
  logic f;
  timeunit 1ps;
endmodule
