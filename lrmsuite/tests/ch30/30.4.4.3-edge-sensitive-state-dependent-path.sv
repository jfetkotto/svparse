// lrm: 30.4.4.3
// expect: pass
module m (input clk, en, d, output reg q);
  specify
    if (en) (posedge clk => (q : d)) = 3;
  endspecify
endmodule
