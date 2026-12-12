// lrm: 13.4 13.4.1
// expect: pass
module m;
  int n;
  function int f1; return 1; endfunction
  function int f2(); f2 = 2; endfunction
  function int f3(input int a, int b = 3); return a + b; endfunction
  function logic [3:0] f4(logic [3:0] x); return ~x; endfunction
  function void f5(output int o); o = 1; endfunction
  function automatic int f6(int a); return a; endfunction
  function static int f7(int a); return a; endfunction
  function integer f8; f8 = 1; endfunction
  function f9; f9 = 1'b1; endfunction
  function [3:0] f10; f10 = 4'hF; endfunction
  function signed [3:0] f11; f11 = -1; endfunction
  function automatic int f12(int a, ref int b); return a; endfunction
  function f13(); return 1'b0; endfunction
  function struct { int a; } f14(); endfunction
  initial begin
    n = f1(); n = f3(1); n = f3(1, 2); n = f3(.a(1)); n = f3(1, .b(2));
    f5(n);
    void'(f1());
    n = f12(1, n);
  end
endmodule
