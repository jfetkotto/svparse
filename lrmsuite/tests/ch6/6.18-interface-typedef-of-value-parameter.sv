// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 9
interface ifx #(parameter int N = 1);
endinterface

module sub (ifx p);
  typedef p.N my_t;
  my_t x;
endmodule
module m;
  ifx a ();
  sub u (.p(a));
endmodule
