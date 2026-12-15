// lrm: 6.21
// expect: error
// kind: semantic
// error-line: 7
// automatic variables belong to procedural scopes, not to a module.
module m;
  automatic int x;
endmodule
