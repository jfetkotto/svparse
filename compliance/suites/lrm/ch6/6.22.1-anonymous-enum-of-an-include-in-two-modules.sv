// lrm: 6.19.3, 6.22.1
// expect: error
// kind: semantic
// error-line: 16
// Two inclusions of one file are two declaration statements.
module a;
`include "6.22.1-anonymous-l.svh"
endmodule
module b;
`include "6.22.1-anonymous-l.svh"
endmodule
module m;
  a u ();
  b v ();
  initial u.st = u.st2;
  initial u.st = v.st;
endmodule
