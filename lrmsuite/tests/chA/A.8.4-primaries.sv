// lrm: A.8.4
// expect: pass
// Primaries: selects, part-selects, casts, literals, times and this.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = arr[1]; v = v[3:0]; v = v[3 +: 2]; v = v[3 -: 2];
    a = int'(r); a = 8'(a); a = signed'(a); a = unsigned'(a); a = const'(a);
    a = type(a)'(r);
    a = '0; a = '1; a = 'x; a = 'z;
    r = 1ns;
  end
endmodule
