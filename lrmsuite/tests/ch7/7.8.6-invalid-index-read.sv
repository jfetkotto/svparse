// lrm: 7.8.6
// expect: pass
// Reading an element that does not exist is legal (it gives the default
// value, and a warning at run time).
module m;
  int a [string];
  int n;
  initial n = a["missing"];
endmodule
