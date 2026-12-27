// lrm: 28.3.6
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 4) (output wire [3:0] y, input wire [3:0] a, input wire b);
  and g [N-1:0] (y[0], a, b);
endmodule
module m;
  wire [3:0] y, z, a;
  wire b;
  s u (y, a, b);
  s #(3) v (z, a, b);
endmodule
