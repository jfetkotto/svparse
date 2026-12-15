// lrm: 13.4 13.5
// expect: pass
module m;
  function int f(input int a, output int b, inout int c);
    b = a; c++; return a;
  endfunction
  int o, io, r;
  initial r = f(1, o, io);
endmodule
