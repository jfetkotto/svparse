// lrm: 10.11
// expect: error
// kind: semantic
// error-line: 6
module s #(parameter int N = 8) (inout wire [7:0] a, inout wire [N-1:0] b);
  alias a = b;
endmodule
module m;
  wire [7:0] x;
  wire [3:0] y;
  s #(4) u (x, y);
endmodule
