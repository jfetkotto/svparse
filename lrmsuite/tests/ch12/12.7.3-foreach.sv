// lrm: 12.7.3
// expect: pass
module m;
  int a [4];
  int m2 [3][2];
  int aa [string];
  int q [$];
  int d [];
  logic [3:0][7:0] pk;
  int n;
  initial begin
    foreach (a[i]) n += a[i];
    foreach (m2[i, j]) n += m2[i][j];
    foreach (m2[i]) n += i;
    foreach (m2[, j]) n += j;
    foreach (aa[k]) n += aa[k];
    foreach (q[i]) n += q[i];
    foreach (d[i]) d[i] = i;
    foreach (pk[i]) n += i;
    foreach (pk[i, j]) n += j;
  end
endmodule
