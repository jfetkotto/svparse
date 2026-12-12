// lrm: 8.19
// expect: error
// kind: semantic
// error-line: 7
// A const with an initializer cannot be assigned again in the constructor.
module m;
  class C; const int a = 1; function new(); a = 2; endfunction endclass
endmodule
