// lrm: 6.18
// expect: pass
interface ifx #(parameter type T = logic);
endinterface
module sub (ifx p);
  typedef p.T my_t;
  my_t x;
  if ($bits(my_t) != 7) $error("wrong width");
endmodule
module m;
  ifx #(.T(logic [6:0])) a ();
  sub u (.p(a));
endmodule
