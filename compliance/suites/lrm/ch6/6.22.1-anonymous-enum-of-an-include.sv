// lrm: 6.22.1
// expect: pass
module a;
`include "6.22.1-anonymous-l.svh"
  initial st = st2;
endmodule
module m;
  a u ();
  initial u.st = u.st2;
endmodule
