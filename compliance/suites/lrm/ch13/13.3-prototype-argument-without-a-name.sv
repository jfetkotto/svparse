// lrm: 13.3
// expect: pass
// The port identifier of a tf_port_item may be omitted in a function or task
// prototype (Annex A.2.7 footnote 28); the declaration that follows names it.
virtual class C;
  extern function void f(logic, logic [3:0], ref byte);
  extern task t(input int, output logic [7:0]);
  pure virtual function int g(int, string);
endclass
function void C::f(logic a, logic [3:0] b, ref byte c); endfunction
task C::t(input int x, output logic [7:0] y); endtask
import "DPI-C" function int dpi(int, input logic [3:0], output byte);
module m; endmodule
