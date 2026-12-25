// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
//
// C#() is the only specialization named, and the default of n gives the clash.
class C #(int n = 1);
  typedef enum {P1 = n, R1 = 1} e;
  localparam int q = 3;
  class I; int z; endclass
endclass
module m;
  int i;
  initial i = C#()::q;
endmodule
