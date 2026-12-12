// lrm: 11.4
// expect: pass
module m;
  int a = 5, b = 3, c;
  initial begin
    c = a + b * 2 - (a / b) % 2;
    c = a << 1 | b >> 1;
    c = (a > b) ? a : b;
    c += 1;
    c = a ** 2;
  end
endmodule
