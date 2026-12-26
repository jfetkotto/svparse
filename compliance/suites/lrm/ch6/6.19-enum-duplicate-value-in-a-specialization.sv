// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
//
// The values are apart by the default of n, and in C#(2), but not in C#(1).
class C #(int n = 5);
  typedef enum {P1 = n, R1 = 1} e;
  e x;
endclass
module m;
  C#(2) a;
  C#(1) b;
  initial begin a = new; b = new; end
endmodule
