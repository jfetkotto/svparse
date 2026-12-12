// lrm: 35.4
// expect: error
// kind: semantic
// error-line: 8
module m;
  import "DPI-C" function void f();
  import "DPI-C" function void g();
  import "DPI-C" f2 = function void f();
endmodule
