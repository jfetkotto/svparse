// lrm: 10.4 10.4.1 10.4.2
// expect: pass
module m;
  logic a, b, clk;
  int i;
  logic [3:0] v;
  initial begin
    a = 1;
    a <= 0;
    v[2] = 1;
    v[3:2] <= 2'b11;
    {a, b} = 2'b10;
    i += 1; i -= 1; i *= 2; i /= 2; i %= 3;
    i <<= 1; i >>= 1; i <<<= 1; i >>>= 1;
    i &= 1; i |= 1; i ^= 1;
    i++; i--; ++i; --i;
  end
endmodule
