// lrm: 11.4.1 10.4
// expect: pass
module m;
  int a;
  initial begin
    a += 1; a -= 1; a *= 2; a /= 2; a %= 3;
    a &= 1; a |= 1; a ^= 1;
    a <<= 1; a >>= 1; a <<<= 1; a >>>= 1;
  end
endmodule
