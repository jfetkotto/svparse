// lrm: A.1.3
// expect: pass
// A module header takes a package import, a parameter port list and ANSI
// ports; a module may carry attributes or be declared extern.
package pk; typedef int t_t; endpackage
module m import pk::*; #(parameter int P = 1, parameter type T = t_t) (input logic a, output T b);
  assign b = a;
endmodule
(* attribute_on_module *) module n; endmodule
extern module e (input a);
