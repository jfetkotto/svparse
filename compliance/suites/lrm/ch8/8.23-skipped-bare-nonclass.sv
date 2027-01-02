// lrm: 8.23
// expect: error
// kind: semantic
// error-line: 7
class C #(type T);
  static function int f();
    if (0) return T::h;
    return 3;
  endfunction
endclass
module top;
  localparam int Y=C#(int)::f();
endmodule
