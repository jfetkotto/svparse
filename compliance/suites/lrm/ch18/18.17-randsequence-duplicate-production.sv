// lrm: 18.17
// expect: error
// kind: semantic
// error-line: 9
module m;
  initial randsequence (s)
    s : a;
    a : { };
    a : { };
  endsequence
endmodule
