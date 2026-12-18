// lrm: 25.3.3 6.18
// expect: error
// kind: semantic
// error-line: 8
interface ifx;
endinterface
module sub (interface p);
  typedef p.nope x_t;
endmodule
module m;
  ifx a ();
  sub u (.p(a));
endmodule
