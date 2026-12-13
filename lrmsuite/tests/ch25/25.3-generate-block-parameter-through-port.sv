// lrm: 25.3 23.6
// expect: pass
interface ifx #(parameter int N = 1);
  if (N > 4) begin : g
    localparam int G = N * 2;
  end else begin : g
    localparam int G = 99;
  end
  for (genvar k = 0; k < 2; k++) begin : f
    localparam int F = N + k;
  end
endinterface
module sub (ifx p);
  if (p.g.G != 14) $error("g");
  if (p.f[1].F != 8) $error("f");
endmodule
module m;
  ifx #(.N(7)) a ();
  sub u (.p(a));
endmodule
