// lrm: 6.20.4 11.2.1 8.10 8.25
// expect: error
// kind: semantic
// error-line: 7
class C #(int W = 0);
  static function int f(int a);
    localparam int N = a + W;
    return 1;
  endfunction
endclass
module m;
  initial $display("%d", C#(4)::f(3));
endmodule
