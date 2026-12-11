// lrm: 6.21
// expect: error
// kind: semantic
// automatic variables belong to procedural scopes, not to a module.
module m;
  automatic int x;
endmodule
