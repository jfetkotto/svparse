// lrm: 3.14.2.2
// expect: pass
// timeunit and timeprecision can be repeated as later items in an element, as
// long as they match the previous declaration.
module m;
  timeunit 10ns / 10ps;
  logic f;
  timeprecision 10ps;
  timeunit 10ns;
  timeunit 10ns / 10ps;
endmodule
interface i;
  timeprecision 1ps;
  wire w;
  timeprecision 1ps;
endinterface
