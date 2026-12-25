// lrm: 26.3 23.7 23.3.3.4
// expect: error
// kind: semantic
// error-line: 14
// An import in the block supplies the name before the scopes around it do.
package pk; int l; endpackage
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    import pk::l;
    if (1) begin : h
      sub u (l);
    end
  end
endmodule
