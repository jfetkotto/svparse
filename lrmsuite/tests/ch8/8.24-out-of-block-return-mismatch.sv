// lrm: 8.24
// expect: error
// kind: semantic
// error-line: 6 7
module m;
  class C; extern function int f(); endclass
  function string C::f(); return ""; endfunction
endmodule
