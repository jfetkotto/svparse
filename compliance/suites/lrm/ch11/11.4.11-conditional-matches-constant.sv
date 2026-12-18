// lrm: 11.4.11 12.6
// expect: pass
module m(input int x, output int z, output int w);
  assign z = x matches 5 ? 0 : 2;
  assign w = x matches 5 &&& (x > 0) ? 1 : 3;
endmodule
