// lrm: 25.3.3 6.18
// expect: pass
interface ifx #(parameter int N = 1, parameter type T = logic [N-1:0]);
endinterface
module sub (interface p);
  typedef p.T x_t;
  x_t x;
  if (p.N != 7) $error("parameter");
  if ($bits(x_t) != 7) $error("type");
endmodule
module m;
  ifx #(.N(7)) a ();
  sub u (.p(a));
endmodule
