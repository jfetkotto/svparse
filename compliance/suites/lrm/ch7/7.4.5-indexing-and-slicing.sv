// lrm: 7.4.5
// expect: pass
module m;
  int a [8];
  int b [8];
  logic [15:0] v;
  bit [7:0] n;
  initial begin
    a[2:5] = b[0:3];
    v[7:0] = v[15:8];
    v[3 +: 4] = 4'hF;
    v[7 -: 4] = 4'h0;
    n = v[n];
    a[a[0]] = 1;
  end
endmodule
