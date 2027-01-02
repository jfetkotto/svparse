// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 7
class J; localparam int h=3; endclass
class C #(type T=J);
  static function int f(); return T::h; endfunction
  static function int g(); return f(); endfunction
endclass
class D;
  localparam int early=C#(D)::g();
  localparam int h=7;
endclass
module top;
  localparam int A=D::early;
endmodule
