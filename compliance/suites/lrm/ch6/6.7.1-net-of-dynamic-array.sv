// lrm: 6.7.1
// expect: error
// kind: semantic
// error-line: 7
// A net is not a dynamic array, whether or not its data type is written.
module m;
  wire logic w [];
endmodule
