// lrm: 11.4.11 12.6
// expect: pass
module m(input int x, input int y, output int z, output int w);
  assign z = x matches 5 ? 0 : 2;
  assign w = x matches 5 &&& (x > 0) ? 1 : 3;
  int u, r;
  always_comb begin
    u = x matches 5 &&& r matches 6 ? 1 : 0;
    if (x matches 5 ? 1 : 0) r = 1; else r = 0;
    if (x matches 5 ? 1 : 0 &&& y matches 6) r = 2;
    if (x matches 5 ? 1 : 0 &&& (x > 1)) r = 3;
    if ((x > 1) &&& (x < 9)) r = 4;
    if ((x > 1) &&& x matches 5) r = 5;
    u = (x > 1) &&& x matches 5 ? 1 : 0;
    u = (x > 1) &&& (x < 9) ? 1 : 0;
    u = x > 0 ? (x > 1) &&& (x < 9) ? 1 : 2 : 3;
    u = x > 0 ? 3 : (x > 1) &&& (x < 9) ? 1 : 2;
    if ((x > 1) &&& (x < 9) &&& x matches 5 &&& (r > 0)) r = 6;
    u = x > 0 -> (x > 1) &&& (x < 9) ? 1 : 2;
  end
endmodule
