// lrm: 23.3.3.4 25.3
// expect: pass
// An interface port is connected to an interface instance, which can have
// interface ports of its own, and one instance can be reached in several ways.
interface leaf #(parameter int W = 1) (); logic [W-1:0] v; endinterface
interface hop (interface p); logic v; modport mp (input v); endinterface
interface two (interface p, interface q); logic v; endinterface
module sink (interface q);
  wire w = q.v;
endmodule
module down (interface q);
  hop r (q);
  hop s (r);
  sink u (s);
endmodule
module top;
  leaf #(4) a ();
  hop b (a);
  hop c (b.mp);
  hop d [2] (c);
  two e (a, a);
  two f (e, e);
  two g (d[0], f);
  sink u (g);
  down v (g);
  down w (.q(d[1]));
endmodule
