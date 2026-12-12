// lrm: 11.3.1
// expect: pass
module m;
  real a, b, r;
  bit c;
  initial begin
    r = a + b; r = a - b; r = a * b; r = a / b; r = a ** b;
    c = a < b; c = a == b; c = a != b; c = a && b; c = !a;
    r = c ? a : b;
    r = -a; r = +a;
  end
endmodule
