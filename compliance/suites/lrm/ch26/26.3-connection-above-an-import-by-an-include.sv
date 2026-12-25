// lrm: 26.3 23.3.3.4 22.4
// expect: pass
// An import in an included file supplies nothing above the include.
package pk; int l; endpackage
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    sub u (l);
`include "26.3-imports-l.svh"
  end
endmodule
