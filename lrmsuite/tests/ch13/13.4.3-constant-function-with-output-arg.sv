// lrm: 13.4.3
// expect: error
// kind: semantic
// error-line: 9
// A constant function takes no output, inout or ref argument.
module m;
  function int f(output int o); o = 1; return 1; endfunction
  int x;
  localparam int P = f(x);
endmodule
