// lrm: 6.19
// expect: pass
//
// C#(1), whose values clash, is named only in a block that is not generated.
class C #(int n = 5);
  typedef enum {P1 = n, R1 = 1} e;
  localparam int q = 3;
  class I; int z; endclass
endclass
module m;
  int i;
  if (0) begin : g
    initial i = C#(1)::q;
  end
  initial i = C#(2)::P1;
endmodule
