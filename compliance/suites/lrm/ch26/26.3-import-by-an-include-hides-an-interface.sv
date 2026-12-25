// lrm: 26.3 23.7 23.3.3.4 22.4
// expect: error
// kind: semantic
// error-line: 13
// An import in an included file supplies the name from there on.
package pk; int l; endpackage
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
`include "26.3-imports-l.svh"
    sub u (l);
  end
endmodule
