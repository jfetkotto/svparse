// lrm: 27.5
// expect: pass
module m;
  wire w;
  if (1) begin : g
    wire w;
    assign w = 1'b0;
  end
endmodule
