// lrm: 18.17.7
// expect: error
// kind: semantic
module m;
  initial randsequence (s)
    s : a(1, 2);
    a(int x) : { };
  endsequence
endmodule
