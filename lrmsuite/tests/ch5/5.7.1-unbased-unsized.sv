// lrm: 5.7.1
// expect: pass
// '0, '1, 'x and 'z fill every bit of the context.
module m;
  localparam logic [7:0] a = '0, b = '1, c = 'x, d = 'z;
  if (a !== 8'h00) $error("'0");
  if (b !== 8'hFF) $error("'1");
  if (c !== 8'hxx) $error("'x");
  if (d !== 8'hzz) $error("'z");
  localparam logic [69:0] w = '1;
  if (w !== {70{1'b1}}) $error("wide '1");
endmodule
