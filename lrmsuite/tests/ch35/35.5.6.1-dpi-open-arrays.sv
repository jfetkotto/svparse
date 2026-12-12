// lrm: 35.5.6.1
// expect: pass
module m;
  import "DPI-C" function int f(input int a []);
  import "DPI-C" function void g(output bit [7:0] b []);
endmodule
