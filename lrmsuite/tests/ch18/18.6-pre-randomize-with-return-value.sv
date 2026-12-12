// lrm: 18.6.2
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; function int pre_randomize(); return 0; endfunction endclass
endmodule
