// lrm: 31.4
// expect: pass
// Timing checks of clocks and controls take a reference and a data event.
module m (input d, clk, rst, output q);
  reg ntf;
  specify
    $width(negedge rst, 3);
    $period(posedge clk, 10);
  endspecify
endmodule
