// lrm: 8.7
// expect: error
// kind: semantic
// error-line: 7
// A constructor has no return type.
module m;
  class C; function int new(); return 0; endfunction endclass
endmodule
