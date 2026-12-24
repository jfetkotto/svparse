// lrm: 23.9 23.3.3.4
// expect: error
// kind: semantic
// error-line: 12
// The search for a name stops at the first item found going outward.
interface leaf; endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    logic l;
    sub u (l);
  end
endmodule
