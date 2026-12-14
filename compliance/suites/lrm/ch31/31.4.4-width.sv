// lrm: 31.4.4 31.4
// expect: pass
// $width checks a pulse is at least a minimum width.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $width(posedge clk, 5, 1, ntf);
  endspecify
endmodule
