// lrm: 11.4.14.3
// expect: pass
module s #(parameter int N = 32) (input logic [N-1:0] a, output logic [31:0] w);
  int u [N/32];
  always_comb
    case (N)
      8, 16: w = {<<{a[7:0]}};
      64: w = {<<32{a[31:0]}};
      default: w = {<<{a}};
    endcase
  initial
    case (N) inside
      [$:32]: {>>{u}} = 32'd1;
      [33:$]: {>>{u}} = 64'd1;
    endcase
endmodule
module m;
  logic [31:0] a, w, x;
  logic [63:0] b;
  s #(32) y (.a(a), .w(w));
  s #(64) z (.a(b), .w(x));
endmodule
