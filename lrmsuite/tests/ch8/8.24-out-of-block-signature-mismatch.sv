// lrm: 8.24
// expect: error
// kind: semantic
module m;
  class C; extern function int f(int a); endclass
  function int C::f(real a); return 0; endfunction
endmodule
