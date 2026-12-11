// lrm: 3.14 3.14.2.2 3.14.2.3
// expect: pass
`timescale 1ns/1ps
module a;
  timeunit 1ns;
  timeprecision 1ps;
endmodule
module b;
  timeunit 100ps / 10ps;
endmodule
module c;
  timeunit 1ns;
  timeprecision 10ps;
  initial #1.234 $display("x");
endmodule
interface i; timeunit 1ns; timeprecision 1ps; endinterface
package p; timeunit 1us; endpackage
program q; timeprecision 1ps; endprogram
