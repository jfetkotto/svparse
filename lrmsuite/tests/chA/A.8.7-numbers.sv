// lrm: A.8.7
// expect: pass
// Sized and unsized integers in each base, x and z digits, reals and
// underscores.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = 8'hFF; a = 'b1010; a = 4'sd3; a = 1_000; a = 'o17; a = 'hx; a = 'dz;
    r = 1.5; r = 1e3; r = 1.2e-3; r = 1_0.5;
  end
endmodule
