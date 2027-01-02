// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 8
class C;
  static int n = 0;
  static function int next();
    n++;
    return n;
  endfunction
endclass
module top;
  function automatic int two();
    int a = C::next();
    int b = C::next();
    return a * 10 + b;
  endfunction
  localparam int A = two();
endmodule
