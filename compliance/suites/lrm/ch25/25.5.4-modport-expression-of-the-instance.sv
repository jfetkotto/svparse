// lrm: 25.5.4
// expect: pass
interface bus #(parameter int N = 4) ();
  logic [N-1:0] q;
  logic v;
  modport mp (input .d(q), .all({v, q}));
endinterface
module s (bus.mp p);
  logic [31:0] w;
  logic [32:0] x;
  initial begin
    {>>{w}} = p.d;
    {>>{x}} = p.all;
  end
  if ($bits(p.d) != 32) $error("the size of the default");
endmodule
module m;
  bus #(32) b ();
  s u (b);
endmodule
