// lrm: 27.4
// expect: pass
module m;
  genvar a;
  genvar b, c;
  for (a = 0; a < 2; a++) begin : g end
  for (a = 0; a < 3; a++) begin : h end
endmodule
