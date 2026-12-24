// lrm: 26.3 23.3.3.4 22.5.1
// expect: pass
// An import supplies nothing above it, wherever the text of its macro is.
`define IMPORT import pk::*;
package pk; int l; endpackage
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    sub u (l);
    `IMPORT
  end
endmodule
