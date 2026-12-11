// lrm: 13.4.3
// expect: error
// kind: semantic
module m;
  function int f(); #1; return 1; endfunction
  localparam int P = f();
endmodule
