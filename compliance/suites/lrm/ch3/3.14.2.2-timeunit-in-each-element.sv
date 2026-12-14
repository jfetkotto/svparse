// lrm: 3.14.2.2 3.14
// expect: pass
// timeunit and timeprecision may open a module, interface, program or package,
// and timeunit may give both as unit / precision.
module a;
  timeunit 1ns;
  timeprecision 1ps;
  initial #1.234 $display("x");
endmodule
module b; timeunit 100ps / 10ps; endmodule
interface i; timeunit 1ns; timeprecision 1ps; endinterface
package p; timeunit 1us; endpackage
program q; timeprecision 1ps; endprogram
