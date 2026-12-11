// lrm: 13.4.3
// expect: error
// kind: semantic
module m;
  int sig;
  function int f(); return m.sig; endfunction
  localparam int P = f();
endmodule
