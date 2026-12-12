// lrm: 13.4.3
// expect: pass
module m;
  localparam int P = f(3);
  function int f(int a); return a * 2; endfunction
  if (P != 6) $error("P = %0d", P);
endmodule
