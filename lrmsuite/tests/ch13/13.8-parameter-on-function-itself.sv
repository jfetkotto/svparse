// lrm: 13.8
// expect: error
// kind: syntax
// A function declares no parameter list of its own; use a class.
module m;
  function #(int W = 8) int f(); return W; endfunction
endmodule
