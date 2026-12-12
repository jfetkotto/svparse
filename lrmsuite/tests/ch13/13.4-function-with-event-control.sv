// lrm: 13.4
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic clk;
  function void f(); @(posedge clk); endfunction
endmodule
