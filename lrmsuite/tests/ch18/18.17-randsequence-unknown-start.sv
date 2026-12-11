// lrm: 18.17
// expect: error
// kind: semantic
module m;
  initial randsequence (nosuch) s : { }; endsequence
endmodule
