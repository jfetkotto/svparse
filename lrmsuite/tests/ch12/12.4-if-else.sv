// lrm: 12.4 12.4.1
// expect: pass
module m;
  int a, b;
  initial begin
    if (a) b = 1;
    if (a) b = 1; else b = 2;
    if (a == 1) b = 1; else if (a == 2) b = 2; else b = 3;
    if (a) begin b = 1; end else begin b = 2; end
    if (a) if (b) a = 1; else a = 2;
    if (a) ; else b = 1;
  end
endmodule
