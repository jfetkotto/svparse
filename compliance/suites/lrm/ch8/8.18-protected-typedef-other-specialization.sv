// lrm: 8.18 8.25
// expect: error
// kind: semantic
// error-line: 8
class A #(int N=3); protected typedef logic [N-1:0] word; endclass
class B extends A#(9); endclass
class C #(type P=B) extends A#(4);
  typedef P::word V;
endclass
module top; C#()::V x; endmodule
