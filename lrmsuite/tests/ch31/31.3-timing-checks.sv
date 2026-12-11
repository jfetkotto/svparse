// lrm: 31.3 31.3.1 31.3.2 31.3.3 31.3.4 31.3.5 31.3.6
// expect: pass
module m (input d, clk, rst, output q);
  reg ntf;
  wire dclk, ddat, dr, dc;
  specify
    $setup(d, posedge clk, 1);
    $setup(d, posedge clk, 1, ntf);
    $hold(posedge clk, d, 1);
    $hold(posedge clk, d, 1, ntf);
    $setuphold(posedge clk, d, 1, 2);
    $setuphold(posedge clk, d, 1, 2, ntf);
    $setuphold(posedge clk, d, 1, 2, ntf, , , dclk, ddat);
    $removal(posedge rst, posedge clk, 1);
    $recovery(posedge rst, posedge clk, 1);
    $recovery(posedge rst, posedge clk, 1, ntf);
    $recrem(posedge rst, posedge clk, 1, 2);
    $recrem(posedge rst, posedge clk, 1, 2, ntf, , , dr, dc);
  endspecify
endmodule
