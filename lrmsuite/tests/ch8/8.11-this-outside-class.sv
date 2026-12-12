// lrm: 8.11
// expect: error
// kind: semantic
// error-line: 7
module m;
  int x;
  initial x = this.x;
endmodule
