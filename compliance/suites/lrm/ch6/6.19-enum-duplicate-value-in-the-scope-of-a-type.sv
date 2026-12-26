// lrm: 6.19
// expect: error
// kind: semantic
// error-line: 8
//
// C#(1) is named only as the scope of its enum.
class C #(int n = 5);
  typedef enum {P1 = n, R1 = 1} e;
  localparam int q = 3;
  class I; int z; endclass
endclass
module m;
  C#(1)::e v;
  initial v = v.first();
endmodule
