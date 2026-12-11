// lrm: A.7.1 A.7.2 A.7.3 A.7.4 A.7.5 A.7.5.1 A.7.5.2 A.7.5.3
// expect: pass
module m (input a, b, clk, output y, z);
  reg n;
  specify
    specparam t = 1;
    (a => y) = 1;
    (a *> y, z) = (1, 2);
    (posedge a => (y +: b)) = 1;
    if (b) (a => y) = 1;
    ifnone (a => y) = 2;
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
    pulsestyle_onevent y;
    pulsestyle_ondetect y;
    showcancelled y;
    noshowcancelled y;
  endspecify
endmodule
