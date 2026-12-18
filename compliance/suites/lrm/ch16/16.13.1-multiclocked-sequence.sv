// lrm: 16.13.1 16.13
// expect: pass
// ##1 between differently clocked subsequences moves to the next tick of the
// second clock.
module m (input logic c1, c2, a, b);
  sequence s; @(posedge c1) a ##1 @(posedge c2) b; endsequence
  cover property (s);
endmodule
