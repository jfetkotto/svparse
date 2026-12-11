// lrm: 18.17
// expect: error
// kind: semantic
module m;
  initial randsequence (s)
    s : a;
    a : { };
    a : { };
  endsequence
endmodule
