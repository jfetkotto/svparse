// lrm: A.2.6
// expect: pass
// A function has a lifetime, a return type, ANSI or old-style arguments, and
// an optional end label.
module m;
  function int f1; return 1; endfunction
  function automatic int f3(input int a, int d = 1); return a; endfunction
  function static void f4; endfunction
  function logic [3:0] f5(logic [3:0] a); return a; endfunction
  function void f6(output int a, inout int b); endfunction
  function f7; f7 = 1'b0; endfunction
  function int f8;
    input int a;
    return a;
  endfunction : f8
endmodule
