// lrm: 30.4.5
// expect: pass
module s #(parameter int N = 1) (input wire [3:0] a, output wire [N-1:0] y);
  assign y = a;
  specify
    (a => y) = 1;
  endspecify
endmodule
module m;
  wire [3:0] a, y;
  s #(4) u (a, y);
endmodule
