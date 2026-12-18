// lrm: 31.4.2 31.4
// expect: pass
// $timeskew is a skew check that reports at once.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $timeskew(posedge clk, posedge rst, 1, ntf);
  endspecify
endmodule
