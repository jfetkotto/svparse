// lrm: 18.6.3
// expect: error
// kind: semantic
// randomize is built in and cannot be redefined by the user.
module m;
  class C; function int randomize(); return 0; endfunction endclass
endmodule
