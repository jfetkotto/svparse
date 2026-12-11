// lrm: 6.14 6.22.5
// expect: error
// kind: semantic
// A chandle is type incompatible with every other type.
module m;
  chandle h;
  initial h = 0;
endmodule
