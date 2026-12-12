// lrm: A.7.5.2
// expect: pass
// Arguments may be omitted, and the delayed signal arguments named.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    $setuphold(posedge clk, a, 1, 2, n, , , dclk, da);
    $recrem(posedge b, posedge clk, 1, 2, n, , , db, dc);
  endspecify
endmodule
