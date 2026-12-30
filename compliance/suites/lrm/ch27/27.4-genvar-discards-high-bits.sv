// lrm: 27.4 6.11.2
// expect: pass
module m;
  for (genvar i = {1'bx, 32'd0}; i < 2; i = {1'bz, 32'd2}) begin : g
    if (i !== 0) $error("unexpected genvar value");
  end
endmodule
