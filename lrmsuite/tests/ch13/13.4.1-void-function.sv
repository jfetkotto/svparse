// lrm: 13.4.1
// expect: pass
module m;
  function void f(int a); endfunction
  function void g(); return; endfunction
  initial begin f(1); g(); end
endmodule
