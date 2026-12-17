// lrm: 6.7.1 A.2.4
// expect: error
// kind: syntax
// error-line: 7
// A net is not a dynamic array, whether or not its data type is written.
module m;
  wire logic w [];
endmodule
