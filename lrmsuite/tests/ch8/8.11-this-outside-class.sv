// lrm: 8.11
// expect: error
// kind: semantic
module m;
  int x;
  initial x = this.x;
endmodule
