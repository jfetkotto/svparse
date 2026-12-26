// lrm: 8.25 6.19
// expect: error
// kind: semantic
// error-line: 6
// The specialization has the members whatever it gives T.
class C #(int n = 5, type T = enum {A = n, B = 1});
  T x;
endclass
class D extends C #(1, int);
endclass
module top;
  D d;
endmodule
