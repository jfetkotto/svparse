// lrm: 23.8
// expect: pass
// The k of mid has no y, so the search goes on to the k of top (steps b and c).
module r1;
  int y;
endmodule
module r2;
  int z;
endmodule
module s;
  int q;
  initial q = k.y;
endmodule
module mid;
  r2 k();
  s u();
endmodule
module top;
  r1 k();
  mid u();
endmodule
