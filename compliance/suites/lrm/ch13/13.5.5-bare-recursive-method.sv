// lrm: 13.5.5
// expect: error
// kind: semantic
// error-line: 7
class J;
  static function int h();
    if (0) return J::h;
    return 4;
  endfunction
endclass
module top;
  localparam int Y=J::h();
endmodule
