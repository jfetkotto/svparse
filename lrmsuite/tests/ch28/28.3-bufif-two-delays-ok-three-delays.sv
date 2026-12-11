// lrm: 28.3.3
// expect: pass
module m; wire a, b, y; bufif1 #(1, 2, 3) (y, a, b); endmodule
