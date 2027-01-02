// lrm: 13.4.3 11.2.1
// expect: error
// kind: semantic
// error-line: 7
class J;
  static function int p();
    return $fopen("test.txt");
  endfunction
endclass
class C;
  static function int f();
    if (0) return J::p;
    return 3;
  endfunction
endclass
module top;
  localparam int Y=C::f();
endmodule
