// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 9
//
// C#(1) is named only for a parameter that has nothing to do with the enum: it is
// a concrete specialization all the same (LRM 8.25).
class C #(int n = 5);
  typedef enum {P1 = n, R1 = 1} e;
  localparam int q = 3;
  class I; int z; endclass
endclass
module m;
  localparam int a = C#(1)::q;
  int i;
  initial i = a;
endmodule
