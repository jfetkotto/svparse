// lrm: 18.17
// expect: pass
module m;
  int n;
  initial randsequence (s)
    s : a s | { };
    a : { n++; };
  endsequence
endmodule
