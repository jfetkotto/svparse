// lrm: 8.19
// expect: error
// kind: semantic
module m;
  class C; const int b; function void f(); b = 1; endfunction endclass
endmodule
