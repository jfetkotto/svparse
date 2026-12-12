// lrm: A.2.2.1
// expect: pass
// Net types, integer, real and string types, structs, unions and enums with
// signing and dimensions.
module m;
  wire signed [3:0] w2;
  tri0 t0; tri1 t1; supply0 s0; supply1 s1;
  wand wa; wor wo; triand ta; trior to; uwire uw; interconnect ic;
  wire vectored [3:0] wv;
  wire scalared [3:0] ws;
  var logic v1;
  logic [3:0][2:0] pk;
  bit signed [7:0] bs;
  byte b; shortint si; int i; longint li; integer in; time t;
  real r; shortreal sr; realtime rt;
  string s; chandle ch; event e;
  struct packed signed { logic a; } sps;
  enum logic [2:0] { A, B = 2, C[2:3], D[2] } en;
endmodule
