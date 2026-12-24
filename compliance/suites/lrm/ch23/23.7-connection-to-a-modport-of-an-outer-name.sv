// lrm: 23.7 23.3.3.4 25.5
// expect: pass
// The first name is resolved like a simple identifier where it is written: the
// instance being declared is not visible yet, and the one around the block is.
interface leaf; logic v; modport lm (input v); endinterface
interface hop (interface p); endinterface
module sub (interface p); endmodule
module top;
  leaf s ();
  if (1) begin : g
    hop s (s.lm);
  end
  for (genvar i = 0; i < 2; i++) begin : l
    sub s (.p(s.lm));
  end
endmodule
