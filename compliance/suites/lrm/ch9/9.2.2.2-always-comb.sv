// lrm: 9.2.2.2 9.2.2.2.1
// expect: pass
module m;
  logic a, b, y;
  logic [3:0] v;
  always_comb y = a & b;
  always_comb begin
    v = 4'h0;
    if (a) v[0] = 1'b1;
  end
endmodule
