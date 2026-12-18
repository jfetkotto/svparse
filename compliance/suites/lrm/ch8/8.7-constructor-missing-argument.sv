// lrm: 8.7 13.5
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C; function new(int v); endfunction endclass
  C c;
  initial c = new;
endmodule
