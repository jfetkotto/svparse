// lrm: 8.6
// expect: pass
module m;
  class C;
    int x;
    function int add(int a, int b = 1); return a + b + x; endfunction
    task t(output int o); o = x; endtask
    extern function int later();
  endclass
  function int C::later(); return x; endfunction
  C c;
  int n;
  initial begin
    c = new;
    n = c.add(1);
    n = c.add(1, 2);
    c.t(n);
  end
endmodule
