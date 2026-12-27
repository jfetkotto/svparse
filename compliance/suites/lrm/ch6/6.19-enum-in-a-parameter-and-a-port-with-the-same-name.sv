// lrm: 6.19 3.13
// expect: error
// kind: semantic
// error-line: 7 8
// The parameters and the ports of a module are in one scope, so the enums
// written in them may not share a name.
module m #(parameter type T = enum {A, B})
          (input enum {C, A} p);
  T t;
  assign t = B;
endmodule
