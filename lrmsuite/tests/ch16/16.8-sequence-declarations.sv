// lrm: 16.8 16.8.1 16.8.2
// expect: pass
module m (input logic clk, a, b);
  sequence s0; a; endsequence
  sequence s1(x, y); x ##1 y; endsequence
  sequence s2(logic x, y = 1'b1); x ##1 y; endsequence
  sequence s3(untyped x, sequence s); x ##1 s; endsequence
  sequence s4(event e, x); @(e) x; endsequence
  sequence s5(int n); a[*n]; endsequence
  sequence s6(local input logic x); x ##1 a; endsequence
  sequence s7; logic v; (a, v = b) ##1 (v == a); endsequence
  sequence s8; @(posedge clk) a ##1 b; endsequence
  sequence s9; int cnt = 0; (a, cnt++) [*3]; endsequence
  sequence s10; s1(a, b) ##1 s2(b); endsequence
  sequence s11; s1(.x(a), .y(b)); endsequence
  sequence s12; s2(a); endsequence : s12
endmodule
