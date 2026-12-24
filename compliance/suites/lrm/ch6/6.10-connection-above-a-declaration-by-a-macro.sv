// lrm: 6.10 23.3.3.4 22.5.1
// expect: pass
// A name declared below the connection does not hide the interface, though the
// text of the macro that declares it is above.
`define FN function automatic int l (); return 1; endfunction
interface leaf; logic v; modport lm (input v); endinterface
module sub (leaf p); endmodule
module top;
  leaf l ();
  if (1) begin : g
    sub u (l);
    `FN
    initial $display(l());
  end
endmodule
