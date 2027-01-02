// lrm: 13.4.3 10.9.1
// expect: error
// kind: semantic
// error-line: 12
module top;
  class A;
    static int v;
    extern static function int f(int x);
  endclass
  function int A::f(int x);
    if (x == 0) begin
      int a[2] = '{v:1, default:2};
      return a[0];
    end
    return x;
  endfunction
  localparam int R = A::f(5);
endmodule
