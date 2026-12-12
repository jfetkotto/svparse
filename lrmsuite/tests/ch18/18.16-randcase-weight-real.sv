// lrm: 18.16
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a;
  initial randcase 1.5: a = 1; endcase
endmodule
