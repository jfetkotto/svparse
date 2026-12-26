// lrm: 25.9
// expect: pass
//
// What a class or module does with "v.d" depends on the parameter value of the
// virtual interface it is given, however deep in a type that is.
interface bus #(int W = 8);
  logic [W-1:0] d;
endinterface
class A #(type V = int);
  V v;
  localparam int B = $bits(v.d);
endclass
class P #(int k = 1);
  localparam int S = A#(virtual bus#(4))::B * 100 + A#(virtual bus#(5))::B;
endclass
class O #(type T = int);
  class I;
    T v;
    localparam int B = $bits(v.d);
  endclass
  localparam int X = I::B * 100 + O#(virtual bus#(5))::I::B;
endclass
module s #(type V = int, int W = 0);
  V v;
  if ($bits(v.d) != W) $error("the width of v.d");
endmodule
module m;
  if (P#(2)::S != 405) $error("P");
  if (O#(virtual bus#(4))::X != 405) $error("O of 4");
  if (O#(virtual bus#(6))::X != 605) $error("O of 6");
  s #(virtual bus#(4), 4) s4();
  s #(virtual bus#(5), 5) s5();
endmodule
