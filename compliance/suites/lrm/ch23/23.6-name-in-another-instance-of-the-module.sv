// lrm: 23.6
// expect: pass
module tree #(parameter int N = 1) ();
  logic [N-1:0] sum;
  if (N > 2) begin : g
    tree #(N * 2 > 20 ? 2 : N * 2) sub ();
    logic [N*2-1:0] w;
    if (N == 8) initial {>>{w}} = sub.sum;
  end
endmodule
module m;
  tree #(8) t ();
endmodule
