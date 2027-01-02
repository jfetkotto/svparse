// lrm: 10.9.2 8.25.1 20.6.2
// expect: pass
typedef struct packed {int z;} rec;
class A #(int N=3);
  static int z=5;
  class C #(rec M='{z:5});
    typedef bit [M.z:1] V;
  endclass
endclass
module top;
  A#(9)::C#(.M())::V x;
  localparam int SIZE=$bits(x);
  if (SIZE!=5) $error("expected 5 bits");
endmodule
