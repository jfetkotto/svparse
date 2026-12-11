// lrm: 9.2.2.2 9.2.2.2.1
// expect: pass
module m;
  logic a, y;
  function logic inv(logic x); return ~x; endfunction
  always_comb y = inv(a);
endmodule
