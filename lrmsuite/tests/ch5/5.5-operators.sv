// lrm: 5.5 11.3
// expect: pass
// Unary, binary and conditional operators, all in one expression context.
module m;
  logic [7:0] a = 8'd5, b = 8'd3, y;
  logic c;
  initial begin
    y = +a; y = -a; y = ~a; c = !a; c = &a; c = |a; c = ^a; c = ~&a; c = ~|a; c = ~^a; c = ^~a;
    y = a + b; y = a - b; y = a * b; y = a / b; y = a % b; y = a ** b;
    c = a == b; c = a != b; c = a === b; c = a !== b; c = a ==? b; c = a !=? b;
    c = a && b; c = a || b; c = a -> b; c = a <-> b;
    c = a < b; c = a <= b; c = a > b; c = a >= b;
    y = a & b; y = a | b; y = a ^ b; y = a ~^ b; y = a ^~ b;
    y = a << 1; y = a >> 1; y = a <<< 1; y = a >>> 1;
    y = c ? a : b;
  end
endmodule
