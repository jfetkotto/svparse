// lrm: 11.5.1
// expect: pass
module m;
  logic [15:0] v;
  logic [0:7] up;
  int i, w;
  initial begin
    v[0] = 1;
    v[15:8] = 8'h12;
    v[i +: 4] = 4'h1;
    v[i -: 4] = 4'h2;
    up[0:3] = 4'h1;
    up[i +: 2] = 2'h1;
  end
endmodule
