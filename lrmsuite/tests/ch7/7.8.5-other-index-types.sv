// lrm: 7.8.5
// expect: error
// kind: semantic
// The index of an associative array is not a real, a handle, or an
// unpacked aggregate.
module m;
  int a [real];
endmodule
