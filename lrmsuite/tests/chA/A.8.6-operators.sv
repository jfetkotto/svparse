// lrm: A.8.6
// expect: pass
// Unary, binary, increment and stream operators.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = b + c - d * a / b % c ** 2;
    a = ~b & c | d ^ a ~^ b ^~ c;
    a = b << 1 >> 1 <<< 1 >>> 1;
    a = (b < c) <= (d > a) >= b;
    a = (b == c) != (d === a) !== (b ==? c) !=? d;
    a = b && c || d; a = b -> c; a = b <-> c;
    a = !b; a = &v; a = ~&v; a = |v; a = ~|v; a = ^v; a = ~^v; a = -b; a = +b;
  end
endmodule
