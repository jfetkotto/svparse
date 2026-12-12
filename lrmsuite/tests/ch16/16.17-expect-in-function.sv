// lrm: 16.17
// expect: error
// kind: semantic
// error-line: 7
// expect blocks, so a function cannot contain it.
module m (input logic clk, a);
  function void f(); expect (@(posedge clk) a); endfunction
endmodule
