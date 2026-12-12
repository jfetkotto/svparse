// lrm: 13.5.3
// expect: pass
module m;
  int g = 3;
  function int f(int a = 1, int b = a + g, int c = 5);
    return a + b + c;
  endfunction
  int n;
  initial begin
    n = f();
    n = f(2);
    n = f(2, 3);
    n = f(, 4);
    n = f(.c(1));
  end
endmodule
