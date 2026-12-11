// lrm: A.1.1 A.1.2 A.1.3 A.1.4
// expect: pass
timeunit 1ns;
timeprecision 1ps;
import pk::*;
package pk; typedef int t_t; endpackage
module m #(parameter int P = 1) (input logic a, output logic b);
  timeunit 1ns / 1ps;
  parameter int Q = 2;
  (* attr *) wire w;
  assign b = a;
  initial ;
  generate endgenerate
  specify endspecify
endmodule
(* attribute_on_module *) module n; endmodule
extern module e (input a);
