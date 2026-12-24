// lrm: 6.10 23.3.3.4 22.4
// expect: pass
// A name declared below the connection, in an included file, does not hide the
// interface.
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    sub u (l);
`include "6.10-declares-l.svh"
    initial $display(l());
  end
endmodule
