// lrm: 8.24
// expect: error
// kind: semantic
module m;
  class C; endclass
  function int C::f(); return 0; endfunction
endmodule
