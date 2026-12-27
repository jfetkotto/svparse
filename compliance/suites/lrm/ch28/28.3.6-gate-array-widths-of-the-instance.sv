// lrm: 28.3.6
// expect: pass
module s #(parameter int N = 1) (output wire [3:0] y, input wire [N-1:0] a, input wire b);
  and g [N-1:0] (y, a, b);
endmodule
module m;
  wire [3:0] y, a;
  wire b;
  s #(4) u (y, a, b);
endmodule
