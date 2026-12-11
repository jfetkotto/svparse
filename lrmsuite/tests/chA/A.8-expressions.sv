// lrm: A.8.1 A.8.2 A.8.3 A.8.4 A.8.5 A.8.6 A.8.7 A.8.8
// expect: pass
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = b ? c : d;
    a = b + c - d * a / b % c ** 2;
    a = ~b & c | d ^ a ~^ b ^~ c;
    a = b << 1 >> 1 <<< 1 >>> 1;
    a = (b < c) <= (d > a) >= b;
    a = (b == c) != (d === a) !== (b ==? c) !=? d;
    a = b && c || d;
    a = b -> c;
    a = b <-> c;
    a = !b; a = ~b; a = &v; a = ~&v; a = |v; a = ~|v; a = ^v; a = ~^v; a = ^~v; a = -b; a = +b;
    a = b inside {1, [2:3]};
    a = {b, c}; a = {2{b}}; a = {>> {b}}; a = {<< 8 {b}};
    a = arr[1]; v = v[3:0]; v = v[3 +: 2]; v = v[3 -: 2];
    a = $bits(a); a = $clog2(a); s = $sformatf("x");
    a = a++ + 1; a = (a = 2);
    a = 8'hFF; a = 'b1010; a = 4'sd3; a = 1_000; a = 'o17; a = 'hx; a = 'dz;
    r = 1.5; r = 1e3; r = 1.2e-3; r = 1_0.5;
    a = '0; a = '1; a = 'x; a = 'z;
    s = "string"; s = "esc\n\t\\\"";
    a = 1ns; a = 1.5ps;
    a = int'(r); a = 8'(a); a = signed'(a); a = unsigned'(a); a = const'(a);
    a = type(a)'(r);
    a = a ? b : c ? d : a;
    a = s.len(); a = arr.sum();
  end
endmodule
