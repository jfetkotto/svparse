// lrm: 27.6
// expect: pass
module m;
  for (genvar i = 0; i < 2; i++) begin
    wire w;
  end
  if (1) begin
    wire x;
  end
endmodule
