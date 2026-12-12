// lrm: 6.22.5
// expect: error
// kind: semantic
// error-line: 10
// A class handle is incompatible with every type but a handle.
module m;
  class C; endclass
  C h;
  int i;
  initial i = h;
endmodule
