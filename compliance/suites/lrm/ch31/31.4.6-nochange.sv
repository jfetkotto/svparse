// lrm: 31.4.6 31.4
// expect: pass
// $nochange checks that data stays stable while a control is high.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $nochange(posedge clk, d, 1, 2, ntf);
  endspecify
endmodule
