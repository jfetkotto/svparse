// lrm: 31.4.3 31.4
// expect: pass
// $fullskew checks skew in both directions with two limits.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $fullskew(posedge clk, posedge rst, 1, 2, ntf);
  endspecify
endmodule
