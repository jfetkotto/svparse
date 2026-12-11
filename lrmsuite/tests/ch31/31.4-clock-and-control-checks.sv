// lrm: 31.4 31.4.1 31.4.2 31.4.3 31.4.4 31.4.5 31.4.6 31.5 31.6
// expect: pass
module m (input a, b, clk);
  reg ntf;
  specify
    $skew(posedge a, posedge b, 1);
    $skew(posedge a, posedge b, 1, ntf);
    $timeskew(posedge a, posedge b, 1);
    $timeskew(posedge a, posedge b, 1, ntf, 1, 1);
    $fullskew(posedge a, posedge b, 1, 2);
    $fullskew(posedge a, posedge b, 1, 2, ntf, 1, 1);
    $width(posedge clk, 5);
    $width(posedge clk, 5, 1);
    $width(posedge clk, 5, 1, ntf);
    $period(posedge clk, 10);
    $period(posedge clk, 10, ntf);
    $nochange(posedge clk, a, 1, 2);
    $nochange(posedge clk, a, 1, 2, ntf);
    $setup(a, edge [01, 10] clk, 1);
    $setup(a, edge [0x, x1] clk, 1);
    $setup(a, posedge clk &&& b, 1);
    $setup(a &&& b, posedge clk, 1);
  endspecify
endmodule
