// lrm: 6.21
// expect: pass
// A static variable keeps its value between calls; an automatic one is new
// each call. Procedural blocks and subroutines may declare either.
module m;
  function automatic int f(); int x = 0; x++; return x; endfunction
  function static int g(); static int x = 0; x++; return x; endfunction
  function int h(); automatic int x = 5; return x; endfunction
  task automatic t(); automatic int y = 1; endtask
  initial begin
    automatic int a = 1;
    static int b = 2;
    int c = 3;
  end
endmodule
