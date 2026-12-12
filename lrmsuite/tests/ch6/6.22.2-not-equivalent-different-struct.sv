// lrm: 6.22.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  struct {int A; int B;} AB1;
  struct {int A; int B;} AB3;
  initial AB1 = AB3;
endmodule
