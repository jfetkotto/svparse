// lrm: 7.6 13.4.3
// expect: error
// kind: semantic
// error-line: 12
class H #(int W=1);
  static function int p(int a[W]); return 1; endfunction
endclass
class R #(int N=1);
  static function int f();
    int z[N];
    // The array has two elements in the recursive specialization.
    if (0) return H#(1)::p(z);
    if (0) return R#(2)::f();
    return 3;
  endfunction
endclass
module top;
  localparam int Y=R#(1)::f();
endmodule
