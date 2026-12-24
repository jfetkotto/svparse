// lrm: 10.9
// expect: error
// kind: syntax
// error-line: 8
// An assignment pattern may have a type before it, and a number is none.
module top;
  int a[1];
  initial a = 8'{1};
endmodule
