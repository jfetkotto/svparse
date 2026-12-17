// lrm: 13.5.2
// expect: pass
module m;
  function automatic void f(ref static bit a, r);
    static bit l = r;
    r <= a;
  endfunction
  task automatic t(const ref static int a, b);
    static int l = b;
  endtask
endmodule
