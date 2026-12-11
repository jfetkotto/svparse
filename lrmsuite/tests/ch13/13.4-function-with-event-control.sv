// lrm: 13.4
// expect: error
// kind: semantic
module m;
  logic clk;
  function void f(); @(posedge clk); endfunction
endmodule
