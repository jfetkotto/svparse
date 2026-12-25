// lrm: 6.10 23.9 23.3.3.4 22.5.1
// expect: error
// kind: semantic
// error-line: 6 13
// The variable is declared before the macro is used, though not before its text.
`define CONNECT sub u (l);
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    int l;
    `CONNECT
  end
endmodule
