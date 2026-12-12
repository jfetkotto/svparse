// lrm: 18.17
// expect: error
// kind: semantic
// error-line: 6
module m;
  initial randsequence (nosuch) s : { }; endsequence
endmodule
