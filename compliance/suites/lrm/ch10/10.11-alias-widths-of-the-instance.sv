// lrm: 10.11
// expect: pass
module s #(parameter int N = 1) (inout wire [7:0] a, inout wire [N-1:0] b);
  alias a = b;
endmodule
module m;
  wire [7:0] x, y;
  s #(8) u (x, y);
endmodule
