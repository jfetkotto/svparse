// lrm: 11.5
// expect: pass
module m;
  logic [7:0] v;
  int i;
  logic [3:0] s;
  real r;
  initial begin
    s = v[5:2];
    i = v[i % 8];
    r = 2.0 * 3;
  end
endmodule
