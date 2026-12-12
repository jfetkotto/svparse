// lrm: 35.5.2
// expect: error
// kind: semantic
// error-line: 6
// A pure function has no output or inout arguments, and returns a value.
module m; import "DPI-C" pure function void f(output int a); endmodule
