// lrm: A.7.5.1
// expect: pass
// Every timing check command with its arguments.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    $setup(a, posedge clk, 1, n);
    $hold(posedge clk, a, 1);
    $setuphold(posedge clk, a, 1, 2);
    $recovery(a, posedge clk, 1);
    $removal(a, posedge clk, 1);
    $recrem(a, posedge clk, 1, 2);
    $skew(a, clk, 1);
    $timeskew(a, clk, 1);
    $fullskew(a, clk, 1, 2);
    $period(posedge clk, 1);
    $width(posedge clk, 1);
    $nochange(posedge clk, a, 1, 2);
  endspecify
endmodule
