// lrm: 13.5.4
// expect: pass
module m;
  function int f(int a, int b = 2, int c = 3); return a + b + c; endfunction
  int n;
  initial begin
    n = f(.a(1));
    n = f(.c(1), .a(2));
    n = f(1, .c(9));
    n = f(.a(1), .b());
  end
endmodule
