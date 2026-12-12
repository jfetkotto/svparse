// lrm: 30.4.3
// expect: pass
module m (input clk, d, output reg q);
  specify
    (posedge clk => (q +: d)) = 2;
    (negedge clk *> (q : d)) = (1, 2);
  endspecify
endmodule
