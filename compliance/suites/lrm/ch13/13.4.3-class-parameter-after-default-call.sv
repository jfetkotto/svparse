// lrm: 13.4.3 13.5.3
// expect: error
// kind: semantic
// error-line: 7
class J; localparam int h=3; endclass
class C #(type T=J);
  static function int f(int v=T::h); return v; endfunction
endclass
class D;
  localparam int early=C#(D)::f();
  localparam int h=7;
endclass
module top;
  localparam int A=D::early;
endmodule
