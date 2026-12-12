// lrm: 7.9.9 7.9.10
// expect: pass
module m;
  int a [string], b [string];
  function void f(int x [string]); endfunction
  initial begin
    a = b;
    f(a);
  end
endmodule
