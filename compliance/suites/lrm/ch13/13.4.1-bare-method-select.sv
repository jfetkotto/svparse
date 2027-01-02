// lrm: 13.4.1
// expect: error
// kind: semantic
// error-line: 9
class J;
  static function int h(); return 3; endfunction
endclass
class C #(type T=J);
  static function int f(); return T::h[1:0]; endfunction
endclass
module top;
  localparam int Y=C#(J)::f();
endmodule
