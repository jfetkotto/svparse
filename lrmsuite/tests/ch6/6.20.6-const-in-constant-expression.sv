// lrm: 6.20.6 11.2.1
// expect: error
// kind: semantic
// error-line: 9
// A const variable is not a constant expression: it is set when elaborated
// or executed, so it cannot size a vector.
module m;
  const int C = 4;
  logic [C-1:0] v;
endmodule
