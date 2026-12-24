// lrm: 23.9 23.3.3.4
// expect: pass
// In the blocks, s is not declared before the connection, which is to the port
// around them.
interface leaf; endinterface
interface hop (interface p); endinterface
module sub (interface s, leaf r [2]);
  if (1) begin : g
    hop s (s);
    hop r [2] (r);
  end
  for (genvar i = 0; i < 2; i++) begin : h
    hop s (s);
  end
endmodule
module top;
  leaf l ();
  leaf m [2] ();
  sub u (l, m);
endmodule
