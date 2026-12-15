// lrm: 16.7 16.9
// expect: pass
module m (input logic clk, a, b, c, d);
  sequence s1; a ##1 b; endsequence
  sequence s2; a ##[1:3] b; endsequence
  sequence s3; a ##[0:$] b; endsequence
  sequence s4; a ##[*] b; endsequence
  sequence s5; a ##[+] b; endsequence
  sequence s6; ##1 a; endsequence
  sequence s7; a[*3] ##1 b; endsequence
  sequence s8; a[*1:3] ##1 b; endsequence
  sequence s9; a[*] ##1 b; endsequence
  sequence s10; a[+] ##1 b; endsequence
  sequence s11; a[=2] ##1 b; endsequence
  sequence s12; a[->2] ##1 b; endsequence
  sequence s13; a[=1:3] ##1 b; endsequence
  sequence s14; a[->1:$] ##1 b; endsequence
  sequence s15; (a ##1 b)[*2]; endsequence
  sequence s16; s1 and s2; endsequence
  sequence s17; s1 or s2; endsequence
  sequence s18; s1 intersect s2; endsequence
  sequence s19; first_match(s1 or s2); endsequence
  sequence s20; a throughout (b ##1 c); endsequence
  sequence s21; s1 within s2; endsequence
  sequence s22; (a, $display("x")) ##1 b; endsequence
  sequence s23; s1.triggered ##1 a; endsequence
  sequence s24; s1.matched ##1 a; endsequence
  sequence s25; (a ##1 b) ##0 c; endsequence
endmodule
