// lrm: 28.3.6
// expect: pass
module s #(parameter int N = 2) (output wire [N-1:0] o, input wire [N-1:0] i);
  buf b [N] (o, i);
  bufif0 g [N] (o, i, 1'b0);
endmodule
module m;
  wire [3:0] o, i;
  s #(4) u (o, i);
endmodule
