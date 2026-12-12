// lrm: 9.2.2.2.2
// expect: pass
module m;
  logic a, b, y, z;
  function logic f(logic p); return ~p; endfunction
  always_comb y = f(a) & b;
  always @* z = f(a) & b;
endmodule
