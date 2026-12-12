// lrm: 8.3
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; int a; function int a(); return 0; endfunction endclass
endmodule
